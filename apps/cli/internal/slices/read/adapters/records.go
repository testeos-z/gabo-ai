package adapters

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// chatLifetime is how long a document given to the chat stays open for an approval (intent 0049 S19).
const chatLifetime = 12 * time.Hour

// chatDirName is the folder of the chat records, under the scratch folder.
const chatDirName = "chat"

// chatRecord says that a document was given to the chat at a version, until Expires.
type chatRecord struct {
	Document string       `json:"document"`
	Version  read.Version `json:"version"`
	Expires  time.Time    `json:"expires"`
}

var errRelativeScratch = errors.New("read: the scratch folder of the page must be an absolute path")

func (p Pages) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p Pages) chatDir() (string, error) {
	if !filepath.IsAbs(p.ScratchRoot) {
		return "", errRelativeScratch
	}
	return filepath.Join(p.ScratchRoot, chatDirName), nil
}

// chatFile names the record of a document by a hash of its path, so one document has one record.
func chatFile(dir, document string) string {
	sum := sha256.Sum256([]byte(document))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".json")
}

// RecordChat keeps a document given to the chat open at this version for 12 hours, or until it is closed.
func (p Pages) RecordChat(document string, version read.Version) error {
	dir, err := p.chatDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(chatRecord{Document: document, Version: version, Expires: p.now().Add(chatLifetime)})
	if err != nil {
		return err
	}
	return os.WriteFile(chatFile(dir, document), b, 0o600)
}

// OpenVersions lists the versions of document that are open now: the live pages of it, and its chat
// record while that has not expired.
func (p Pages) OpenVersions(document string) ([]read.Version, error) {
	dir, err := p.chatDir()
	if err != nil {
		return nil, err
	}
	var open []read.Version
	if b, err := os.ReadFile(chatFile(dir, document)); err == nil {
		var rec chatRecord
		if json.Unmarshal(b, &rec) == nil && rec.Document == document && p.now().Before(rec.Expires) {
			open = append(open, rec.Version)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	entries, err := os.ReadDir(p.ScratchRoot)
	if os.IsNotExist(err) {
		return open, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		pid, ok := runPID(e.Name())
		if !ok || !e.IsDir() || !processAlive(pid) {
			continue
		}
		info, err := readRunInfo(filepath.Join(p.ScratchRoot, e.Name()))
		if err != nil || info.Document != document {
			continue
		}
		open = append(open, info.Version)
	}
	return open, nil
}

// forgetChat removes the chat record of a document, as --close does.
func (p Pages) forgetChat(document string) error {
	dir, err := p.chatDir()
	if err != nil {
		return err
	}
	if err := os.Remove(chatFile(dir, document)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
