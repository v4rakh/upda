package handler

import (
	"net/http"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

// the web interface keys its message off the status, so a taken name and a state in use must stay apart
func TestStateInUseIsNotAConflict(t *testing.T) {
	if got := ToHttpStatus(service_error.ErrStateInUse); got != http.StatusUnprocessableEntity {
		t.Errorf("ToHttpStatus() for a state in use = %d, want %d", got, http.StatusUnprocessableEntity)
	}

	if got := ToHttpStatus(service_error.ErrResourceConflict); got != http.StatusConflict {
		t.Errorf("ToHttpStatus() for a taken name = %d, want %d", got, http.StatusConflict)
	}
}
