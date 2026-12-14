package api

import (
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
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

// an unbounded page size let one request load a whole table, and a negative skip echoed a wrong window
func TestPaginationBounds(t *testing.T) {
	page := PaginateUpdateRequest{Page: 1, Order: "desc", OrderBy: "updated_at", SearchIn: "application"}
	window := EventWindowRequest{Size: 10, Order: "desc", OrderBy: "created_at"}

	page.PageSize = 512 // the largest page size the web interface offers
	if err := binding.Validator.ValidateStruct(page); err != nil {
		t.Errorf("pageSize 512 rejected: %v", err)
	}
	page.PageSize = 10_000_000
	if err := binding.Validator.ValidateStruct(page); err == nil {
		t.Error("pageSize 10000000 accepted")
	}

	window.Skip = -10
	if err := binding.Validator.ValidateStruct(window); err == nil {
		t.Error("negative skip accepted")
	}
}

// a misspelt event was stored and the action then never fired, without any error
func TestMatchEventMustBeAnEventName(t *testing.T) {
	valid, typo := "update_created", "update_create"

	if err := binding.Validator.ValidateStruct(ModifyActionMatchEventRequest{}); err != nil {
		t.Errorf("no matchEvent, matching every event, rejected: %v", err)
	}
	if err := binding.Validator.ValidateStruct(ModifyActionMatchEventRequest{MatchEvent: &valid}); err != nil {
		t.Errorf("matchEvent %q rejected: %v", valid, err)
	}
	if err := binding.Validator.ValidateStruct(ModifyActionMatchEventRequest{MatchEvent: &typo}); err == nil {
		t.Errorf("matchEvent %q accepted", typo)
	}
}

// the oneof lists copy the EventName enum by hand, so a new event would be rejected until someone updates them
func TestMatchEventAcceptsEveryEventName(t *testing.T) {
	for _, name := range constant.EventNameNames() {
		if err := binding.Validator.ValidateStruct(ModifyActionMatchEventRequest{MatchEvent: &name}); err != nil {
			t.Errorf("ModifyActionMatchEventRequest rejects event %q: %v", name, err)
		}
		create := CreateActionRequest{Label: "label", Type: "shoutrrr", MatchEvent: &name}
		if err := binding.Validator.ValidateStruct(create); err != nil {
			t.Errorf("CreateActionRequest rejects event %q: %v", name, err)
		}
	}
}
