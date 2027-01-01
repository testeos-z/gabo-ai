package adapters

import (
	"fmt"
	"os/exec"
	"time"
)

// Browser opens a link in the person's browser with the system opener (intent 0049 S19).
// It starts no tool: a tool's place only gives the link.
type Browser struct {
	// GOOS is the operating system, runtime.GOOS in the composition root.
	GOOS string
}

// openerCommand is the system opener of an operating system and its leading arguments.
func openerCommand(goos string) (string, []string, error) {
	switch goos {
	case "darwin":
		return "open", nil, nil
	case "linux":
		return "xdg-open", nil, nil
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler"}, nil
	}
	return "", nil, fmt.Errorf("no browser opener for %s", goos)
}

// openWait is how long the opener may take to report a failure before the page counts as open.
const openWait = 3 * time.Second

// Open starts the system opener with url. It reports the opener's failure when the opener
// exits with an error within openWait; a browser that stays open is not waited for.
func (b Browser) Open(url string) error {
	name, args, err := openerCommand(b.GOOS)
	if err != nil {
		return err
	}
	bin, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s is not on PATH", name)
	}
	cmd := exec.Command(bin, append(args, url)...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s failed: %w", name, err)
		}
		return nil
	case <-time.After(openWait):
		// Still running after the wait: the opener is handing the link to the browser.
		return nil
	}
}
