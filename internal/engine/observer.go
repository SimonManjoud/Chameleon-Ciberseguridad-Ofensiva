package engine

import (
	"context"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

// Observer receives scan telemetry. Its request and attempt callbacks can run concurrently.
type Observer interface {
	Endpoints([]core.Endpoint)
	Plan(pending, resumed int)
	Check(failed bool)
	Response(core.Endpoint, core.Role, int)
	Finding(core.Finding)
	Attempt(time.Duration, bool)
	TransportReady(breakerState func() string)
	Finalizing(reason string)
}

type observedClient struct {
	core.TargetClient
	endpoint core.Endpoint
	observer Observer
}

func (c observedClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	resp, err := c.TargetClient.Do(ctx, req)
	if role, ok := core.RequestRole(ctx); ok {
		status := 0
		if err == nil && resp != nil {
			status = resp.StatusCode
		}
		c.observer.Response(c.endpoint, role, status)
	}
	return resp, err
}
