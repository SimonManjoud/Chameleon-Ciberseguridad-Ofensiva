package core

import (
	"context"
	"net/http"
	"time"
)

type TargetClient interface {
	Do(ctx context.Context, req *http.Request) (*http.Response, error)
	BaseURL() string
}

type Check interface {
	ID() string
	OWASP() string
	Intrusive() bool
	Run(ctx context.Context, api TargetClient, ep Endpoint, ids *IdentityStore) ([]Finding, error)
}

type Suite interface {
	Checks() []Check
}

type IdentityStore struct {
	UserA     *Identity
	UserB     *Identity
	Anon      *Identity
	Forged    *Identity
	Resources []Resource
}

func (s *IdentityStore) ResourceByOwner(owner Role) []Resource {
	var out []Resource
	for _, r := range s.Resources {
		if r.Owner == owner {
			out = append(out, r)
		}
	}
	return out
}

type FindingSink interface {
	Write(ctx context.Context, f Finding) error
	Flush() error
	Close() error
}

type RemediationGenerator interface {
	Generate(f *Finding) error
}

type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

type RealClock struct{}

func (RealClock) Now() time.Time                  { return time.Now() }
func (RealClock) Since(t time.Time) time.Duration { return time.Since(t) }
