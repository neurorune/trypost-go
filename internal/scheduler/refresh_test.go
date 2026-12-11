package scheduler

import (
	"context"
	"errors"
	"testing"

	"github.com/neurorune/trypost-go/internal/domain"
)

type fakeRefresher struct {
	err     error
	updated string
	seen    *domain.Channel
}

func (f *fakeRefresher) EnsureFresh(_ context.Context, ch *domain.Channel) (*domain.Channel, error) {
	f.seen = ch
	if f.err != nil {
		return nil, f.err
	}
	copy := *ch
	copy.AccessToken = f.updated
	return &copy, nil
}

type tokenRecorder struct {
	token string
}

func (r *tokenRecorder) Publish(_ context.Context, _ *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	r.token = account.AccessToken
	return domain.PublishResult{PlatformPostID: "1"}, nil
}

func TestSchedulerRefreshesToken(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	recorder := &tokenRecorder{}
	e.sched.registry.Register(domain.PlatformX, recorder)
	refresher := &fakeRefresher{updated: "fresh-token"}
	e.sched.Tokens = refresher
	e.duePost(t)

	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if refresher.seen == nil || recorder.token != "fresh-token" {
		t.Fatalf("publisher used %q (refresher saw %+v)", recorder.token, refresher.seen)
	}
}

func TestSchedulerFailsWhenRefreshFails(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	e.sched.Tokens = &fakeRefresher{err: errors.New("provider down")}
	post := e.duePost(t)

	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	stored, err := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != domain.StatusFailed || stored.ErrorCategory != string(domain.CategoryAuth) {
		t.Fatalf("unexpected state: %s / %s", stored.Status, stored.ErrorCategory)
	}
	if e.fake.calls != 0 {
		t.Fatal("publisher was called despite a failed refresh")
	}
}
