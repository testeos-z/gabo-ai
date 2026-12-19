package reviewermodel

import "testing"

func TestDefaultModelOfReadsOnlyTheModelSetting(t *testing.T) {
	t.Parallel()
	got, err := DefaultModelOf([]byte(`{"model":"acme/owner","theme":"dark"}`))
	if err != nil || got != "acme/owner" {
		t.Fatalf("DefaultModelOf() = %q, %v", got, err)
	}
	if got, err := DefaultModelOf([]byte(`{}`)); err != nil || got != "" {
		t.Fatalf("DefaultModelOf(no model) = %q, %v", got, err)
	}
	if _, err := DefaultModelOf([]byte("{nope")); err == nil {
		t.Fatal("DefaultModelOf(invalid JSON) error = nil")
	}
}
