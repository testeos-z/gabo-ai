package adapters

import (
	"fmt"
	"os/exec"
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

// Open starts the system opener with url and does not wait for the browser.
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
	go func() { _ = cmd.Wait() }()
	return nil
}
