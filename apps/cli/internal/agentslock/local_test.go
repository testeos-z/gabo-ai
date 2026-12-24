package agentslock

import "testing"

// Intent 0047 S9, owner answer L8: only a top-level frontmatter line of a Pi
// agent file with the key model or thinking is local; the rest of the file is
// what the lock hashes.
func TestCanonicalRemovesOnlyTopLevelLocalLines(t *testing.T) {
	t.Parallel()
	const rendered = "---\nname: gabo-pm\ndescription: pm\n---\nbody\nmodel: in the body\n"
	for name, tc := range map[string]struct {
		engine, data, canon, locals string
	}{
		"no local line": {"pi", rendered, rendered, ""},
		"model and thinking": {"pi",
			"---\nname: gabo-pm\nmodel: opencode-go/x\ndescription: pm\nthinking: high\n---\nbody\nmodel: in the body\n",
			rendered, "model: opencode-go/x\nthinking: high\n"},
		"model text in the body is body": {"pi",
			"---\nname: gabo-pm\ndescription: pm\n---\nbody\nmodel: in the body\n",
			"---\nname: gabo-pm\ndescription: pm\n---\nbody\nmodel: in the body\n", ""},
		"indented key is not top level": {"pi",
			"---\nname: gabo-pm\n  model: nested\ndescription: pm\n---\nbody\n",
			"---\nname: gabo-pm\n  model: nested\ndescription: pm\n---\nbody\n", ""},
		"models is another key": {"pi",
			"---\nname: gabo-pm\nmodels: x\ndescription: pm\n---\nbody\n",
			"---\nname: gabo-pm\nmodels: x\ndescription: pm\n---\nbody\n", ""},
		"CRLF local line in a LF file": {"pi",
			"---\nname: gabo-pm\nmodel: x\r\ndescription: pm\n---\nbody\n",
			"---\nname: gabo-pm\ndescription: pm\n---\nbody\n", "model: x\r\n"},
		"a file with CRLF throughout keeps its CRLF": {"pi",
			"---\r\nname: gabo-pm\r\nmodel: x\r\ndescription: pm\r\n---\r\nbody\r\n",
			"---\r\nname: gabo-pm\r\ndescription: pm\r\n---\r\nbody\r\n", "model: x\r\n"},
		"no closed frontmatter": {"pi", "model: x\nbody\n", "model: x\nbody\n", ""},
		"not a frontmatter":     {"pi", "body\nmodel: x\n", "body\nmodel: x\n", ""},
		"another engine keeps every byte": {"claude",
			"---\nname: gabo-pm\nmodel: inherit\n---\nbody\n",
			"---\nname: gabo-pm\nmodel: inherit\n---\nbody\n", ""},
	} {
		canon, locals := Canonical(tc.engine, []byte(tc.data))
		if string(canon) != tc.canon || string(locals) != tc.locals {
			t.Errorf("%s: Canonical = %q, %q; want %q, %q", name, canon, locals, tc.canon, tc.locals)
		}
	}
}

// RestoreLocal puts the local lines back before the closing line, so a rewrite
// keeps them, and without local lines it changes nothing.
func TestRestoreLocalRoundTrips(t *testing.T) {
	t.Parallel()
	// The local lines of a file gabo rewrote sit before the closing line, where
	// RestoreLocal puts them back.
	const local = "---\nname: gabo-pm\ndescription: pm\nmodel: x\nthinking: high\n---\nbody\n"
	canon, locals := Canonical("pi", []byte(local))
	if got := string(RestoreLocal(canon, locals)); got != local {
		t.Fatalf("RestoreLocal = %q, want %q", got, local)
	}
	const plain = "---\nname: gabo-pm\n---\nbody\n"
	if got := string(RestoreLocal([]byte(plain), nil)); got != plain {
		t.Fatalf("RestoreLocal without locals = %q", got)
	}
	if got := string(RestoreLocal([]byte("body\n"), []byte("model: x\n"))); got != "body\n" {
		t.Fatalf("RestoreLocal without a frontmatter = %q", got)
	}
}

// The local keys are a Pi rule only: no other engine has one.
func TestLocalKeysArePiOnly(t *testing.T) {
	t.Parallel()
	if got := LocalKeys("pi"); len(got) != 2 || got[0] != "model" || got[1] != "thinking" {
		t.Fatalf("LocalKeys(pi) = %v", got)
	}
	for _, e := range []string{"claude", "codex", "opencode", ""} {
		if got := LocalKeys(e); got != nil {
			t.Errorf("LocalKeys(%q) = %v, want none", e, got)
		}
	}
}
