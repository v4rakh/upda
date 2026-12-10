package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
)

func TestExecuteYafeEnqueuesJob(t *testing.T) {
	var gotPath, gotKey string
	var gotBody struct {
		Flow   string            `json:"flow"`
		Inputs map[string]string `json:"inputs"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotKey = r.URL.Path, r.Header.Get("X-Api-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"job_id":"j1"}`))
	}))
	defer srv.Close()

	s := NewActionInvocationService(nil, nil, nil,
		NewSecretService(&fakeSecretRepo{values: map[string]string{"KEY": "s3cret"}}),
		NewConstantService(&fakeConstantRepo{values: map[string]string{"FLOW": "deploy"}}),
	)

	payload, err := json.Marshal(map[string]any{
		"url":    srv.URL + "/",
		"apiKey": "<SECRET>KEY</SECRET>",
		"flow":   "<CONST>FLOW</CONST><VAR>APPLICATION</VAR>",
		"inputs": map[string]string{"version": "<VAR>VERSION</VAR>", "app": "<VAR>APPLICATION</VAR>"},
	})
	if err != nil {
		t.Fatal(err)
	}
	action := &model.Action{Type: constant.ActionTypeYafe.String(), Payload: payload}

	// an event carrying a marker must not have it expanded
	info := &dto.EventPayloadInformationDto{Application: "<SECRET>KEY</SECRET>", Version: "1.2.3"}
	if err = s.Execute(t.Context(), action, info); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if gotPath != "/api/v1/jobs" {
		t.Errorf("path = %q", gotPath)
	}
	if gotKey != "s3cret" {
		t.Errorf("api key = %q", gotKey)
	}
	if want := "deploy<VAR>APPLICATION</VAR>"; gotBody.Flow != want {
		t.Errorf("flow = %q, want %q (variables must not reach the flow)", gotBody.Flow, want)
	}
	if gotBody.Inputs["version"] != "1.2.3" || gotBody.Inputs["app"] != "<SECRET>KEY</SECRET>" {
		t.Errorf("inputs = %v", gotBody.Inputs)
	}
}

func TestExecuteYafeFailsOnRejectedJob(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"flow not found"}`, http.StatusNotFound)
	}))
	defer srv.Close()

	s := NewActionInvocationService(nil, nil, nil,
		NewSecretService(&fakeSecretRepo{}),
		NewConstantService(&fakeConstantRepo{}),
	)
	payload, _ := json.Marshal(map[string]any{"url": srv.URL, "flow": "missing"})
	action := &model.Action{Type: constant.ActionTypeYafe.String(), Payload: payload}

	if err := s.Execute(t.Context(), action, &dto.EventPayloadInformationDto{}); err == nil {
		t.Fatal("Execute() error = nil, want error for status 404")
	}
}
