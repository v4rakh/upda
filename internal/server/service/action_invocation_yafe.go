package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const yafeHeaderAPIKey = "X-Api-Key" //nolint:gosec

var yafeClient = &http.Client{Timeout: 10 * time.Second, Transport: otelhttp.NewTransport(http.DefaultTransport)}

// enqueueYafeJob enqueues a job through yafe's REST API and returns its ID
func enqueueYafeJob(ctx context.Context, baseURL string, apiKey string, flow string, inputs map[string]string) (string, error) {
	body, err := json.Marshal(map[string]any{"flow": flow, "inputs": inputs})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(baseURL, "/")+"/api/v1/jobs", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set(yafeHeaderAPIKey, apiKey)
	}

	res, err := yafeClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusAccepted {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return "", fmt.Errorf("yafe responded with status %d: %s", res.StatusCode, strings.TrimSpace(string(msg)))
	}

	var result struct {
		JobID string `json:"job_id"`
	}
	if err = json.NewDecoder(res.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding yafe response: %w", err)
	}

	return result.JobID, nil
}
