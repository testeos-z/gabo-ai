package agentslock_test

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

var (
	recipe = agentslock.Hash([]byte("recipe"))
	bytes  = agentslock.Hash([]byte("written"))
)

func row(path, engine, agent string, mode agentslock.BodyMode) agentslock.Row {
	return agentslock.Row{
		Path: path, Engine: engine, Agent: agent, GaboVersion: "0.23.0",
		RecipeHash: recipe, SHA256: bytes, BodyMode: mode,
	}
}

func sample() []agentslock.Row {
	return []agentslock.Row{
		row(".pi/subagents.json", "pi", "gabo-pm", ""),
		row(".claude/agents/gabo-pm.md", "claude", "gabo-pm", agentslock.Pointer),
		row(".pi/subagents.json", "pi", "gabo-dev-lead", ""),
		row(".codex/agents/gabo-pm.toml", "codex", "gabo-pm", agentslock.Inline),
	}
}

func TestHashIsLowerHexSHA256(t *testing.T) {
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := agentslock.Hash([]byte("abc")); got != want {
		t.Fatalf("Hash = %s, want %s", got, want)
	}
}

func TestEncodeRecordsEveryField(t *testing.T) {
	got, err := agentslock.Encode([]agentslock.Row{row(".claude/agents/gabo-pm.md", "claude", "gabo-pm", agentslock.Pointer)})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"path":".claude/agents/gabo-pm.md","engine":"claude","agent":"gabo-pm","gabo_version":"0.23.0",` +
		`"recipe_hash":"` + recipe + `","sha256":"` + bytes + `","body_mode":"pointer"}` + "\n"
	if string(got) != want {
		t.Fatalf("Encode =\n%s\nwant\n%s", got, want)
	}
}

func TestEncodeIsIndependentOfRowOrder(t *testing.T) {
	rows := sample()
	first, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rows, sample()) {
		t.Fatal("Encode reordered the caller's rows")
	}
	reversed := []agentslock.Row{rows[3], rows[2], rows[1], rows[0]}
	second, err := agentslock.Encode(reversed)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("same rows, different bytes:\n%s\n%s", first, second)
	}
	got, err := agentslock.Parse(first)
	if err != nil {
		t.Fatal(err)
	}
	if want := []agentslock.Row{rows[1], rows[3], rows[2], rows[0]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse = %+v, want %+v", got, want)
	}
}

func TestEncodeRefusesInvalidRows(t *testing.T) {
	valid := row(".claude/agents/gabo-pm.md", "claude", "gabo-pm", agentslock.Pointer)
	cases := map[string]struct {
		change func(*agentslock.Row)
		want   string
	}{
		"no path":           {func(r *agentslock.Row) { r.Path = "" }, "path"},
		"absolute path":     {func(r *agentslock.Row) { r.Path = "/etc/passwd" }, "path"},
		"path outside":      {func(r *agentslock.Row) { r.Path = "../other/file" }, "path"},
		"project root":      {func(r *agentslock.Row) { r.Path = "." }, "path"},
		"no engine":         {func(r *agentslock.Row) { r.Engine = "" }, "engine"},
		"no agent":          {func(r *agentslock.Row) { r.Agent = "" }, "agent"},
		"no version":        {func(r *agentslock.Row) { r.GaboVersion = "" }, "gabo_version"},
		"short recipe hash": {func(r *agentslock.Row) { r.RecipeHash = "abc" }, "recipe_hash"},
		"upper case sha256": {func(r *agentslock.Row) { r.SHA256 = strings.ToUpper(bytes) }, "sha256"},
		"unknown body mode": {func(r *agentslock.Row) { r.BodyMode = "copy" }, "body_mode"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := valid
			tc.change(&r)
			_, err := agentslock.Encode([]agentslock.Row{r})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one naming %q", err, tc.want)
			}
		})
	}
	if _, err := agentslock.Encode([]agentslock.Row{valid, valid}); err == nil {
		t.Fatal("two rows for the same path and agent were accepted")
	}
}

func TestParseMalformedNamesTheLine(t *testing.T) {
	good, err := agentslock.Encode([]agentslock.Row{row(".claude/agents/gabo-pm.md", "claude", "gabo-pm", agentslock.Pointer)})
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSuffix(string(good), "\n")
	cases := map[string]string{
		"not JSON":         "<<<<<<< HEAD",
		"blank line":       "",
		"null":             "null",
		"unknown field":    strings.Replace(line, `{`, `{"model":"x",`, 1),
		"missing field":    strings.Replace(line, `"engine":"claude",`, "", 1),
		"path outside":     strings.Replace(line, ".claude/", "../", 1),
		"trailing content": line + " {}",
		"duplicate row":    line,
	}
	for name, second := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := agentslock.Parse([]byte(string(good) + second + "\n"))
			if err == nil || !strings.Contains(err.Error(), agentslock.Path+": line 2: ") {
				t.Fatalf("err = %v, want one naming line 2", err)
			}
		})
	}
}

func TestParseAcceptsCRLFAndNoFinalNewline(t *testing.T) {
	data, err := agentslock.Encode(sample())
	if err != nil {
		t.Fatal(err)
	}
	want, err := agentslock.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"CRLF":             strings.ReplaceAll(string(data), "\n", "\r\n"),
		"no final newline": strings.TrimSuffix(string(data), "\n"),
	} {
		got, err := agentslock.Parse([]byte(text))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Parse = %+v, %v", name, got, err)
		}
	}
}

func TestFileStoreAbsentLockIsEmpty(t *testing.T) {
	rows, err := agentslock.NewFileStore(&kerneltest.FS{}, "/p").Load()
	if err != nil || len(rows) != 0 {
		t.Fatalf("Load = %+v, %v; want no rows, no error", rows, err)
	}
}

func TestFileStoreRoundTrip(t *testing.T) {
	disk := &kerneltest.FS{}
	store := agentslock.NewFileStore(disk, "/p")
	if err := store.Save(sample()); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/p/.gabo/agents.lock"}; !reflect.DeepEqual(disk.Writes, want) {
		t.Fatalf("writes = %v, want %v", disk.Writes, want)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := sample()
	if want := []agentslock.Row{s[1], s[3], s[2], s[0]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %+v, want %+v", got, want)
	}
}

func TestFileStoreSaveInvalidWritesNothing(t *testing.T) {
	disk := &kerneltest.FS{}
	if err := agentslock.NewFileStore(disk, "/p").Save([]agentslock.Row{{}}); err == nil {
		t.Fatal("an invalid row was saved")
	}
	if len(disk.Writes) != 0 {
		t.Fatalf("writes = %v, want none", disk.Writes)
	}
}

type deniedFS struct{ kerneltest.FS }

func (*deniedFS) ReadFile(name string) ([]byte, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
}

func TestFileStoreReadErrorIsNotEmpty(t *testing.T) {
	if _, err := agentslock.NewFileStore(&deniedFS{}, "/p").Load(); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err = %v, want fs.ErrPermission", err)
	}
}

func TestFakeStoreBehavesLikeTheFileStore(t *testing.T) {
	fake := &kerneltest.AgentsLock{}
	if rows, err := fake.Load(); err != nil || len(rows) != 0 {
		t.Fatalf("Load = %+v, %v; want no rows, no error", rows, err)
	}
	if err := fake.Save(sample()); err != nil {
		t.Fatal(err)
	}
	file := agentslock.NewFileStore(&kerneltest.FS{}, "/p")
	if err := file.Save(sample()); err != nil {
		t.Fatal(err)
	}
	want, err := file.Load()
	if err != nil {
		t.Fatal(err)
	}
	got, err := fake.Load()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %+v, %v; want %+v", got, err, want)
	}
	if err := fake.Save([]agentslock.Row{{}}); err == nil {
		t.Fatal("the fake saved an invalid row")
	}
	if fake.Saves != 1 {
		t.Fatalf("Saves = %d, want 1", fake.Saves)
	}
}
