package wrappers

import (
	"encoding/json"
	"testing"
)

func TestBaseResultSuccess(t *testing.T) {
	result := NewSuccessBaseResult("payload")

	if !result.Success {
		t.Error("expected Success = true")
	}
	if result.ErrorMessage != nil {
		t.Errorf("expected nil ErrorMessage, got %v", *result.ErrorMessage)
	}
	if result.Data != "payload" {
		t.Errorf("expected Data = payload, got %v", result.Data)
	}
}

func TestBaseResultErrorHasNullData(t *testing.T) {
	// Project convention: error responses must expose Data as null, never a
	// zero-valued object. Pointer type params guarantee it.
	result := NewErrorBaseResult[*int]("something went wrong")

	if result.Success {
		t.Error("expected Success = false")
	}
	if result.ErrorMessage == nil || *result.ErrorMessage != "something went wrong" {
		t.Error("expected error message to be set")
	}
	if result.Data != nil {
		t.Error("expected Data to be nil on error results")
	}

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	if string(raw) != `{"Data":null,"Success":false,"ErrorMessage":"something went wrong"}` {
		t.Errorf("unexpected JSON shape: %s", string(raw))
	}
}

func TestPagedResultHelpers(t *testing.T) {
	success := NewPagedResult([]int{1, 2, 3}, 3, 2, 10, true, nil)
	if !success.Success || success.TotalCount != 3 || success.PageNumber != 2 || success.PageSize != 10 {
		t.Errorf("unexpected success paged result: %+v", success)
	}

	failure := NewErrorPagedResult[int](4, 20, "db down")
	if failure.Success || failure.TotalCount != 0 || failure.Data != nil {
		t.Errorf("unexpected error paged result: %+v", failure)
	}
	if failure.ErrorMessage == nil || *failure.ErrorMessage != "db down" {
		t.Error("expected error message to be set")
	}
}

func TestSearchQueryNormalize(t *testing.T) {
	query := NewSearchQuery("rio", -5, 0)
	query.Normalize()
	if query.PageNumber != 1 || query.PageSize != 10 || query.SearchTerm != "rio" {
		t.Errorf("expected defaults applied (page=1, size=10, term kept), got %+v", query)
	}

	query = NewSearchQuery("", 7, 50)
	query.Normalize()
	if query.PageNumber != 7 || query.PageSize != 50 {
		t.Errorf("expected valid values kept (page=7, size=50), got %+v", query)
	}
}
