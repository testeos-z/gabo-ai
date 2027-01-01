package check

import (
	"errors"
	"io/fs"
	"path"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/proofdoc"
)

// ProofFile is the proof document of an intent folder (intent 0048 D1).
const ProofFile = "proof.md"

// checkProofDoc checks the proof.md of an intent folder against the folder's
// spec.md (intent 0048 S2). A folder without proof.md is not checked (D4).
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
	var out []string
	for _, l := range proofdoc.Check(spec, proof) {
		out = append(out, "✗ "+name+": "+l)
	}
	return out, nil
}
