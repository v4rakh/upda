package handler

import (
	"net/http"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

// TestStateInUseIsNotAConflict pins the statuses the web interface keys its messages off. Renaming a state
// definition refuses for two reasons and the two must stay apart: a taken name is a conflict, a state still
// holding updates is not, so the operator is not told the name exists when it does not.
func TestStateInUseIsNotAConflict(t *testing.T) {
	if got := ToHttpStatus(service_error.ErrStateInUse); got != http.StatusUnprocessableEntity {
		t.Errorf("ToHttpStatus() for a state in use = %d, want %d", got, http.StatusUnprocessableEntity)
	}

	if got := ToHttpStatus(service_error.ErrResourceConflict); got != http.StatusConflict {
		t.Errorf("ToHttpStatus() for a taken name = %d, want %d", got, http.StatusConflict)
	}
}
