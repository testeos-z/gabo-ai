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

func TestDefaultModelOfReadsJSONCWithCommentsAndTrailingCommas(t *testing.T) {
	t.Parallel()
	src := "// owner config\n{\n  /* default model */\n  \"model\": \"acme/owner\", // why\n  \"url\": \"https://example.invalid//x /* not a comment */\",\n  \"list\": [1, 2,],\n}\n"
	got, err := DefaultModelOf([]byte(src))
	if err != nil || got != "acme/owner" {
		t.Fatalf("DefaultModelOf(jsonc) = %q, %v", got, err)
	}
}
