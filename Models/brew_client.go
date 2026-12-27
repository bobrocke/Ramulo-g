package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ErrBrewNotFound is returned when Homebrew is not installed in either
// of the standard locations.
var ErrBrewNotFound = errors.New("Homebrew was not found at /opt/homebrew/bin/brew or /usr/local/bin/brew.")

// FetchInstalled returns the installed formulae and casks reported by
// `brew info --json=v2 --installed`.
func FetchInstalled() (*BrewInstalled, error) {
	out, err := runBrew("info", "--json=v2", "--installed")
	if err != nil {
		return nil, err
	}
	return ParseInstalled(out)
}

// UninstallPackages removes the named packages without touching their
// dependencies.
func UninstallPackages(names []string) error {
	args := append([]string{"uninstall", "--ignore-dependencies"}, names...)
	_, err := runBrew(args...)
	return err
}

// ParseInstalled decodes the JSON emitted by `brew info --json=v2 --installed`.
func ParseInstalled(data []byte) (*BrewInstalled, error) {
	var installed BrewInstalled
	if err := json.Unmarshal(data, &installed); err != nil {
		return nil, err
	}
	return &installed, nil
}

// resolveBrew returns the path to the Homebrew executable.
func resolveBrew() (string, error) {
	for _, path := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return path, nil
		}
	}
	return "", ErrBrewNotFound
}

// runBrew runs brew with arguments and returns its standard output.
func runBrew(arguments ...string) ([]byte, error) {
	brewPath, err := resolveBrew()
	if err != nil {
		return nil, err
	}

	home := os.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}

	cmd := exec.Command(brewPath, arguments...)
	// Mirror the Swift client: a minimal, predictable environment.
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin",
		"HOMEBREW_NO_AUTO_UPDATE=1",
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message != "" {
			return nil, errors.New(message)
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("brew exited with status %d", exitErr.ExitCode())
		}
		return nil, err
	}

	return stdout.Bytes(), nil
}
