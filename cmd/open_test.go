package cmd

import (
	"os"
	"testing"

	"github.com/potsbo/tsuimux/tmux"
)

func TestDefaultName(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		dir  string
		want string
	}{
		{
			name: "home directory replaced with tilde",
			dir:  home + "/src/project",
			want: "~/src/project",
		},
		{
			name: "dots sanitized",
			dir:  home + "/src/github.com/foo/bar",
			want: "~/src/github_com/foo/bar",
		},
		{
			name: "colons sanitized",
			dir:  "/tmp/my:project",
			want: "/tmp/my_project",
		},
		{
			name: "dots and colons sanitized",
			dir:  home + "/my.project:v2",
			want: "~/my_project_v2",
		},
		{
			name: "path outside home unchanged except sanitize",
			dir:  "/var/log/app.log",
			want: "/var/log/app_log",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defaultName(tt.dir)
			if got != tt.want {
				t.Errorf("defaultName(%q) = %q, want %q", tt.dir, got, tt.want)
			}
		})
	}
}

func TestSanitizeSessionName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"simple", "simple"},
		{"with.dot", "with_dot"},
		{"with:colon", "with_colon"},
		{"both.and:here", "both_and_here"},
		{"no-change", "no-change"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeSessionName(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeSessionName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestUniqueName(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "project", Path: "/a"},
		{Name: "project-2", Path: "/b"},
	}

	tests := []struct {
		name     string
		input    string
		sessions []tmux.Session
		want     string
	}{
		{"no conflict", "other", sessions, "other"},
		{"conflict", "project", sessions, "project-3"},
		{"no sessions", "project", nil, "project"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := uniqueName(tt.input, tt.sessions)
			if got != tt.want {
				t.Errorf("uniqueName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
