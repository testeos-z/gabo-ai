package adapters

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// runInfoName is the file of a run folder that names its document and the page's address.
const runInfoName = "run.json"

// Pages is the driven adapter of read.Pages: it serves reading pages under one scratch folder.
type Pages struct {
	// ScratchRoot holds the run folders; it must be outside every repository.
	ScratchRoot string
	// Clock gives the lifetime timers; nil is the system clock.
	Clock Clock
	// Now gives the time of the chat records; nil is the system clock.
	Now func() time.Time
}

// Serve starts a page of document. A zero lifetime is the default of 12 hours.
func (p Pages) Serve(page read.Page, document string, lifetime time.Duration) (read.Server, error) {
	srv, err := Serve(page, Options{ScratchRoot: p.ScratchRoot, Clock: p.Clock, Lifetime: lifetime, Document: document})
	if err != nil {
		return nil, err
	}
	return srv, nil
}

// CloseDocument asks every live page of document to close and waits until each has removed
// its run folder. A run whose page no longer answers is left to CleanStaleRuns.
func (p Pages) CloseDocument(document string) (int, error) {
	if err := p.forgetChat(document); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(p.ScratchRoot)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	closed := 0
	for _, e := range entries {
		if _, ok := runPID(e.Name()); !ok || !e.IsDir() {
			continue
		}
		dir := filepath.Join(p.ScratchRoot, e.Name())
		info, err := readRunInfo(dir)
		if err != nil || info.Document != document {
			continue
		}
		if err := postClose(info.URL); err != nil {
			continue
		}
		waitGone(dir)
		closed++
	}
	return closed, nil
}

// requestClose asks the monitor to close the page; a request already waiting is enough.
func (s *Server) requestClose() {
	select {
	case s.closeReq <- struct{}{}:
	default:
	}
}

type runInfo struct {
	Document string       `json:"document"`
	URL      string       `json:"url"`
	Version  read.Version `json:"version"`
}

func writeRunInfo(dir string, info runInfo) error {
	b, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, runInfoName), b, 0o600)
}

func readRunInfo(dir string) (runInfo, error) {
	var info runInfo
	b, err := os.ReadFile(filepath.Join(dir, runInfoName))
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(b, &info)
	return info, err
}

// postClose sends the close request to the page's close address on this machine.
func postClose(pageURL string) error {
	req, err := http.NewRequest(http.MethodPost, pageURL+"close", nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("the page refused the close: %s", resp.Status)
	}
	return nil
}

// waitGone waits up to five seconds for a run folder to be removed.
func waitGone(dir string) {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
