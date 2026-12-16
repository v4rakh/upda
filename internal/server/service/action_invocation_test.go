package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

type fakeSecretRepo struct {
	repository.SecretRepository
	values map[string]string
}

func (r *fakeSecretRepo) FindByKey(_ context.Context, key string) (*model.Secret, error) {
	if v, ok := r.values[key]; ok {
		return &model.Secret{Key: key, Value: v}, nil
	}
	return nil, service_error.ErrResourceNotFound
}

type fakeConstantRepo struct {
	repository.ConstantRepository
	values map[string]string
}

func (r *fakeConstantRepo) FindByKey(_ context.Context, key string) (*model.Constant, error) {
	if v, ok := r.values[key]; ok {
		return &model.Constant{Key: key, Value: v}, nil
	}
	return nil, service_error.ErrResourceNotFound
}

// TestExecuteExpandsMarkers sends through shoutrrr's generic service, so it asserts on what actually leaves the process.
func TestExecuteExpandsMarkers(t *testing.T) {
	const storedSecret = "stored-secret-value"

	tests := []struct {
		name        string
		application string
		want        string
	}{
		{"benign value", "nginx", "nginx"},
		{"secret marker stays literal", "<SECRET>TOKEN</SECRET>", "<SECRET>TOKEN</SECRET>"},
		{"constant marker stays literal", "<CONST>TEAM</CONST>", "<CONST>TEAM</CONST>"},
		{"variable marker stays literal", "<VAR>HOST</VAR>", "<VAR>HOST</VAR>"},
		{"url characters stay in the path instead of starting a query or fragment", "x?y=z#f", "x?y=z#f"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				gotPath, gotBody = r.URL.Path, string(b)
			}))
			defer srv.Close()

			s := NewActionInvocationService(nil, nil, nil,
				NewSecretService(&fakeSecretRepo{values: map[string]string{"TOKEN": storedSecret, "PATH": "hook"}}),
				NewConstantService(&fakeConstantRepo{values: map[string]string{"TEAM": "ops", "NESTED": "<SECRET>PATH</SECRET>"}}),
			)

			payload, err := json.Marshal(map[string]any{
				"body": "<CONST>TEAM</CONST> <CONST>NESTED</CONST> <VAR>APPLICATION</VAR> on <VAR>HOST</VAR>",
				"urls": []string{"generic://" + strings.TrimPrefix(srv.URL, "http://") + "/<SECRET>PATH</SECRET>/<VAR>APPLICATION</VAR>?disabletls=yes"},
			})
			if err != nil {
				t.Fatal(err)
			}
			action := &model.Action{Type: constant.ActionTypeShoutrrr.String(), Payload: payload}

			if err = s.Execute(t.Context(), action, &dto.EventPayloadInformationDto{Application: tt.application, Host: "web01"}); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			if want := "ops hook " + tt.want + " on web01"; gotBody != want {
				t.Errorf("body = %q, want %q", gotBody, want)
			}
			if want := "/hook/" + tt.want; gotPath != want {
				t.Errorf("path = %q, want %q", gotPath, want)
			}
		})
	}
}
