// Package web embeds the built TryPost frontend so the binary is the only
// artifact that has to ship. Assets live under public/ and are served by the
// Go HTTP server; there is no Node runtime in production.
package web

import "embed"

//go:embed all:public
var FS embed.FS
