package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
)

// a failing first URL used to stop the loop, so later targets never got the message
func TestExecuteShoutrrrSendsToEveryUrl(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := NewActionInvocationService(nil, nil, nil,
		NewSecretService(&fakeSecretRepo{}),
		NewConstantService(&fakeConstantRepo{}),
	)

	payload, err := json.Marshal(map[string]any{
		"urls": []string{"unknown://nowhere", "generic+" + srv.URL + "/hook"},
		"body": "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	action := &model.Action{Type: constant.ActionTypeShoutrrr.String(), Payload: payload}

	err = s.Execute(t.Context(), action, &dto.EventPayloadInformationDto{})
	if err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("Execute() error = %v, want the failure of the first URL", err)
	}
	if hits != 1 {
		t.Errorf("second URL received %d requests, want 1", hits)
	}
}
