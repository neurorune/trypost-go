// Package publish contains one small adapter per network. Adapters only know
// how to turn a post into an API call; retries, scheduling and state live in
// the worker.
package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Client is the shared HTTP client. It enforces timeouts, limits response
// bodies and refuses to fetch media from private network addresses (SSRF).
type Client struct {
	HTTP         *http.Client
	AllowPrivate bool
	MaxMedia     int64
}

// NewClient builds the shared client used by every publisher.
func NewClient(timeout time.Duration) *Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	allowPrivate := envTrue("TRYPOST_ALLOW_PRIVATE_HOSTS") || envTrue("TRYPOST_ALLOW_PRIVATE_MEDIA")
	dial := safeDialer(dialer)
	if allowPrivate {
		dial = dialer.DialContext
	}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dial,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
	}
	return &Client{
		HTTP:         &http.Client{Timeout: timeout, Transport: transport},
		AllowPrivate: allowPrivate,
		MaxMedia:     64 << 20,
	}
}

func envTrue(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func safeDialer(d *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if !isPublicIP(ip.IP) {
				continue
			}
			conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
			if err == nil {
				return conn, nil
			}
		}
		return nil, fmt.Errorf("refusing to connect to private or unresolvable host %q", host)
	}
}

func isPublicIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	// Carrier-grade NAT and the IPv4 metadata endpoints are not covered by
	// net.IP.IsPrivate.
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return false
		}
		if v4[0] == 169 && v4[1] == 254 {
			return false
		}
	}
	return true
}

// HTTPError is a non-2xx response with a bounded body.
type HTTPError struct {
	Status     int
	Body       string
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Status, e.Body)
}

// Do sends a request with optional JSON body and decodes a JSON response into
// out. A 2xx with an empty body is not an error.
func (c *Client) Do(ctx context.Context, method, endpoint string, headers map[string]string, body any, out any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "trypost-go/0.1")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, &HTTPError{
			Status:     resp.StatusCode,
			Body:       strings.TrimSpace(string(data)),
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp, fmt.Errorf("decode %s response: %w", endpoint, err)
		}
	}
	return resp, nil
}

// Download fetches a media item with size and SSRF guards.
func (c *Client) Download(ctx context.Context, rawURL string) ([]byte, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, "", fmt.Errorf("invalid media URL")
	}
	if !c.AllowPrivate {
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, u.Hostname())
		if err != nil {
			return nil, "", fmt.Errorf("resolve media host: %w", err)
		}
		for _, ip := range ips {
			if !isPublicIP(ip.IP) {
				return nil, "", fmt.Errorf("media URL points to a private address")
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "trypost-go/0.1")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("media download failed: HTTP %d", resp.StatusCode)
	}
	limit := c.MaxMedia
	if limit <= 0 {
		limit = 64 << 20
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(data)) > limit {
		return nil, "", fmt.Errorf("media exceeds %d bytes", limit)
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func parseRetryAfter(value string) time.Duration {
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return time.Until(at)
	}
	return 0
}

// FailHTTP maps an HTTP failure to a domain.PublishError. Authentication and
// content errors are permanent; rate limits, 408 and 5xx are retryable.
func FailHTTP(platform string, err error) *domain.PublishError {
	httpErr, ok := err.(*HTTPError)
	if !ok {
		// Transport errors (DNS, TLS, reset) are usually transient.
		return &domain.PublishError{
			Category: domain.CategoryServer, Message: platform + ": " + err.Error(),
			Retryable: true, Cause: err,
		}
	}
	cat := domain.CategoryUnknown
	retry := false
	switch {
	case httpErr.Status == http.StatusTooManyRequests:
		cat, retry = domain.CategoryRateLimit, true
	case httpErr.Status == http.StatusUnauthorized:
		cat = domain.CategoryAuth
	case httpErr.Status == http.StatusForbidden:
		cat = domain.CategoryPermission
	case httpErr.Status >= 500 || httpErr.Status == http.StatusRequestTimeout:
		cat, retry = domain.CategoryServer, true
	case httpErr.Status == http.StatusUnprocessableEntity || httpErr.Status == http.StatusBadRequest:
		cat = domain.CategoryContent
	}
	msg := platform + ": " + httpErr.Body
	if httpErr.Status == http.StatusTooManyRequests && httpErr.RetryAfter > 0 {
		msg = fmt.Sprintf("%s: rate limited, retry in %s", platform, httpErr.RetryAfter.Round(time.Second))
	}
	if len(msg) > 500 {
		msg = msg[:500]
	}
	return &domain.PublishError{Category: cat, Message: msg, Retryable: retry, RetryAfter: httpErr.RetryAfter, Status: httpErr.Status, Cause: err}
}

// Fail builds a publisher error without an HTTP response.
func Fail(category domain.ErrorCategory, retryable bool, format string, args ...any) *domain.PublishError {
	return &domain.PublishError{Category: category, Message: fmt.Sprintf(format, args...), Retryable: retryable}
}
