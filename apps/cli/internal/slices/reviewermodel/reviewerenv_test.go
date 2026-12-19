package reviewermodel

import "testing"

func TestValueOfReadsTheFirstNonEmptyLine(t *testing.T) {
	t.Parallel()
	content := []byte("# comment\nOPENCODE_API_KEY=\nREVIEWER_OPENCODE_MODEL=acme/alpha\nREVIEWER_OPENCODE_MODEL=acme/beta\n")
	if got := ValueOf(content, "REVIEWER_OPENCODE_MODEL"); got != "acme/alpha" {
		t.Fatalf("ValueOf(model) = %q", got)
	}
	if got := ValueOf(content, "OPENCODE_API_KEY"); got != "" {
		t.Fatalf("ValueOf(empty key) = %q, want empty", got)
	}
	if got := ValueOf(content, "MISSING"); got != "" {
		t.Fatalf("ValueOf(missing) = %q", got)
	}
}

func TestWithLineReplacesOnlyTheModelLine(t *testing.T) {
	t.Parallel()
	in := "# keep me\r\nOPENCODE_API_KEY=KEY_FAKE\nREVIEWER_OPENCODE_MODEL=acme/alpha\n\nOTHER=1 \n"
	want := "# keep me\r\nOPENCODE_API_KEY=KEY_FAKE\nREVIEWER_OPENCODE_MODEL=acme/beta\n\nOTHER=1 \n"
	if got := string(WithLine([]byte(in), "REVIEWER_OPENCODE_MODEL", "acme/beta")); got != want {
		t.Fatalf("WithLine() =\n%q\nwant\n%q", got, want)
	}
}

func TestWithLineAppendsWhenAbsent(t *testing.T) {
	t.Parallel()
	got := string(WithLine([]byte("OPENCODE_API_KEY=KEY_FAKE"), "REVIEWER_OPENCODE_MODEL", "acme/beta"))
	if want := "OPENCODE_API_KEY=KEY_FAKE\nREVIEWER_OPENCODE_MODEL=acme/beta\n"; got != want {
		t.Fatalf("WithLine() = %q, want %q", got, want)
	}
	if got := string(WithLine(nil, "REVIEWER_OPENCODE_MODEL", "acme/beta")); got != "REVIEWER_OPENCODE_MODEL=acme/beta\n" {
		t.Fatalf("WithLine(nil) = %q", got)
	}
}

func TestWithLineFillsTheLineTheReviewerReads(t *testing.T) {
	t.Parallel()
	in := "REVIEWER_OPENCODE_MODEL=\nREVIEWER_OPENCODE_MODEL=acme/alpha\n"
	want := "REVIEWER_OPENCODE_MODEL=\nREVIEWER_OPENCODE_MODEL=acme/beta\n"
	if got := string(WithLine([]byte(in), "REVIEWER_OPENCODE_MODEL", "acme/beta")); got != want {
		t.Fatalf("WithLine() = %q, want %q", got, want)
	}
}

func TestValueOfStripsACarriageReturn(t *testing.T) {
	t.Parallel()
	content := []byte("REVIEWER_OPENCODE_MODEL=acme/beta\r\nOPENCODE_API_KEY=x\r\n")
	if got := ValueOf(content, "REVIEWER_OPENCODE_MODEL"); got != "acme/beta" {
		t.Fatalf("ValueOf(CRLF) = %q, want acme/beta", got)
	}
}
