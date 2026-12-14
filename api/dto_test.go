package api

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

// updateId is pasted into a JSON containment query, so a quote used to make Postgres fail with a 500
func TestEventWindowRequestRejectsInvalidUpdateID(t *testing.T) {
	valid, invalid := "3f2b8c1e-9d4a-4e6b-8a7c-1b2c3d4e5f60", `x"`
	base := EventWindowRequest{Size: 10, Order: "desc", OrderBy: "created_at"}

	ok := base
	ok.UpdateID = &valid
	if err := binding.Validator.ValidateStruct(ok); err != nil {
		t.Errorf("valid updateId rejected: %v", err)
	}

	bad := base
	bad.UpdateID = &invalid
	if err := binding.Validator.ValidateStruct(bad); err == nil {
		t.Error("invalid updateId accepted")
	}

	if err := binding.Validator.ValidateStruct(base); err != nil {
		t.Errorf("missing updateId rejected: %v", err)
	}
}
