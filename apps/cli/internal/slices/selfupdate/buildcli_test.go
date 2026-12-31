package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// buildScript is the release build (I0037 T6a, S12, S13, D7, D8), relative to
// this package directory: apps/cli/internal/slices/selfupdate.
const buildScript = "../../../../../scripts/release/build-cli.sh"

var buildTargets = []string{"linux_amd64", "linux_arm64", "darwin_amd64", "darwin_arm64"}

// runBuild runs the release script with the given extra environment.
func runBuild(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	script, err := filepath.Abs(buildScript)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestBuildCLILayout builds the release and checks the layout the selfupdate
// slice reads: one archive per platform, a checksums file that lists them, a
// signature when a key is given, and a host binary that reports the version.
func TestBuildCLILayout(t *testing.T) {
	const version = "0.32.2"
	out := t.TempDir()
	env := []string{"MINISIGN_SECRET_KEY=", "MINISIGN_PASSWORD="}
	var pub string
	if _, err := exec.LookPath("minisign"); err == nil {
		dir := t.TempDir()
		pub = filepath.Join(dir, "minisign.pub")
		sec := filepath.Join(dir, "minisign.key")
		if b, err := generateKeyPair(pub, sec); err != nil {
			t.Fatalf("minisign -G: %v\n%s", err, b)
		}
		env = []string{"MINISIGN_SECRET_KEY=" + sec, "MINISIGN_PASSWORD="}
	}
	if b, err := runBuild(t, env, version, out); err != nil {
		t.Fatalf("build-cli.sh %s: %v\n%s", version, err, b)
	}

	sums, err := os.ReadFile(filepath.Join(out, "checksums.txt"))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(sums)), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			t.Fatalf("checksums.txt line %q is not sha256sum form", line)
		}
		listed[f[1]] = f[0]
	}
	if len(listed) != len(buildTargets) {
		t.Errorf("checksums.txt lists %d archives, want %d", len(listed), len(buildTargets))
	}

	host := runtime.GOOS + "_" + runtime.GOARCH
	for _, target := range buildTargets {
		name := "gabo_" + version + "_" + target + ".tar.gz"
		archive, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Errorf("missing archive %s: %v", name, err)
			continue
		}
		sum := sha256.Sum256(archive)
		if listed[name] != hex.EncodeToString(sum[:]) {
			t.Errorf("checksums.txt does not match %s", name)
		}
		bin, err := extractBinary(archive, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if target != host {
			continue
		}
		exe := filepath.Join(t.TempDir(), "gabo")
		if err := os.WriteFile(exe, bin, 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := exec.Command(exe, "version").CombinedOutput()
		if err != nil || !strings.Contains(string(got), version) {
			t.Errorf("host binary version = %q (%v), want %s", got, err, version)
		}
	}

	sig := filepath.Join(out, "checksums.txt.minisig")
	if pub == "" {
		if _, err := os.Stat(sig); err == nil {
			t.Errorf("checksums.txt.minisig written without MINISIGN_SECRET_KEY")
		}
		t.Log("signature not tested: minisign absent")
		return
	}
	signature, err := os.ReadFile(sig)
	if err != nil {
		t.Fatalf("missing signature: %v", err)
	}
	pubText, err := os.ReadFile(pub)
	if err != nil {
		t.Fatal(err)
	}
	key, err := parsePublicKey(string(pubText))
	if err != nil {
		t.Fatal(err)
	}
	if err := key.verify(sums, signature); err != nil {
		t.Errorf("checksums.txt.minisig does not verify: %v", err)
	}
}

// TestBuildCLIRejectsBadVersion refuses a tag-style version and writes nothing.
func TestBuildCLIRejectsBadVersion(t *testing.T) {
	out := t.TempDir()
	msg, err := runBuild(t, nil, "v0.10.0", out)
	if err == nil {
		t.Fatal("build-cli.sh accepted v0.10.0")
	}
	if !strings.Contains(msg, "version") {
		t.Errorf("error does not name the version: %q", msg)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("a refused build wrote %d entries", len(entries))
	}
}

// generateKeyPair makes a password-less minisign Ed25519 key pair. minisign 2
// makes another kind of key unless -E asks for Ed25519, and older versions
// reject -E, so the -E form runs first and the plain form only when it fails.
func generateKeyPair(pub, sec string) ([]byte, error) {
	b, err := exec.Command("minisign", "-G", "-E", "-W", "-p", pub, "-s", sec).CombinedOutput()
	if err == nil {
		return b, nil
	}
	_ = os.Remove(pub)
	_ = os.Remove(sec)
	return exec.Command("minisign", "-G", "-W", "-p", pub, "-s", sec).CombinedOutput()
}
