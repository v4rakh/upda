package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"git.myservermanager.com/varakh/yafe/client"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const yafeTimeout = 10 * time.Second

var yafeTransport = otelhttp.NewTransport(http.DefaultTransport)

// enqueueYafeJob enqueues a job through yafe's REST API and returns its ID
func enqueueYafeJob(ctx context.Context, baseURL string, apiKey string, flow string, inputs map[string]string) (string, error) {
	c := client.NewHTTPClient(strings.TrimSuffix(baseURL, "/"), apiKey,
		client.WithTimeout(yafeTimeout), client.WithTransport(yafeTransport))
	jobID, err := c.EnqueueJob(ctx, flow, inputs)
	if err != nil {
		return "", fmt.Errorf("yafe: %w", err)
	}
	return jobID, nil
}
