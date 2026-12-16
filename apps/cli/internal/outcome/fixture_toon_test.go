package outcome

import (
	"encoding/json"
	"os"
)

// fixtureTOON reads one JSON outcome fixture (the data of a case) and returns it as
// the TOON object the command reads (0041/S1).
func fixtureTOON(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return EncodeTOON(m)
}
