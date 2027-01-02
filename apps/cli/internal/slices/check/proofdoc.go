package check

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/proofdoc"
)

// ProofFile is the proof document of an intent folder (intent 0048 D1).
const ProofFile = "proof.md"

// checkProofDoc checks the proof.md of an intent folder against the folder's
// spec.md (intent 0048 S2). A folder without proof.md is not checked (D4). A
// proven line that names rows of another intent is judged against that
// intent's proof.md (intent 0049 S5).
func (u *UseCase) checkProofDoc(f *intentFolder) ([]string, error) {
	name := path.Join(f.dir(), ProofFile)
	proof, err := u.readOptional(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	spec, err := u.readOptional(path.Join(f.dir(), "spec.md"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return []string{"✗ " + name + ": no spec.md to check it against"}, nil
	case err != nil:
		return nil, err
	}
	var readErr error
	rowsOf := func(num string) ([]map[string]string, bool) {
		rows, ok, err := u.proofRowsOf(num)
		if err != nil && readErr == nil {
			readErr = err
		}
		return rows, ok
	}
	var out []string
	for _, l := range proofdoc.CheckWith(spec, proof, f.num, rowsOf) {
		out = append(out, "✗ "+name+": "+l)
	}
	if readErr != nil {
		return nil, readErr
	}
	return out, nil
}

// proofRowsOf reads the rows of the proof.md of the intent numbered num. It
// reports false when no intent folder with that number has a proof.md.
func (u *UseCase) proofRowsOf(num string) ([]map[string]string, bool, error) {
	entries, err := fs.ReadDir(u.project, IntentsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", IntentsDir, err)
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), num+"-") {
			continue
		}
		b, err := u.readOptional(path.Join(IntentsDir, e.Name(), ProofFile))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, err
		}
		rows, _ := proofdoc.ReadProof(b)
		return rows, true, nil
	}
	return nil, false, nil
}
