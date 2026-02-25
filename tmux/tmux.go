package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Session struct {
	Name string
	Path string
}

func IsInsideTmux() bool {
	return os.Getenv("TMUX") != ""
}

func ListSessions() ([]Session, error) {
	out, err := exec.Command("tmux", "list-sessions", "-F", "#{session_name}\t#{session_path}").Output()
	if err != nil {
		// no server running means no sessions
		if strings.Contains(err.Error(), "exit status") {
			return nil, nil
		}
		return nil, fmt.Errorf("listing sessions: %w", err)
	}
	var sessions []Session
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		sessions = append(sessions, Session{Name: parts[0], Path: parts[1]})
	}
	return sessions, nil
}


func NewSession(name, dir string) error {
	cmd := exec.Command("tmux", "new-session", "-d", "-s", name, "-c", dir)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("creating session %q: %w", name, err)
	}
	return nil
}

// exactTarget returns a tmux target string with "=" prefix for exact name matching.
// Without "=", tmux interprets special characters like "~" (marked pane), "." and ":" in target names.
func exactTarget(name string) string {
	return "=" + name
}

func AttachSession(name string) error {
	cmd := exec.Command("tmux", "attach-session", "-t", exactTarget(name))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("attaching to session %q: %w", name, err)
	}
	return nil
}

func SwitchClient(name string) error {
	cmd := exec.Command("tmux", "switch-client", "-t", exactTarget(name))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("switching to session %q: %w", name, err)
	}
	return nil
}
