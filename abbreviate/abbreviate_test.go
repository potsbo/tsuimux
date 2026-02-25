package abbreviate

import (
	"testing"

	"github.com/potsbo/tsuimux/config"
)

func TestAbbreviate(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		rules  []config.Rule
		want   string
	}{
		{
			name:  "no rules",
			path:  "/home/user/src/project",
			rules: nil,
			want:  "/home/user/src/project",
		},
		{
			name: "single string rule",
			path: "/home/user/src/project",
			rules: []config.Rule{
				{FromShell: "/home/user", To: "~"},
			},
			want: "~/src/project",
		},
		{
			name: "chained string rules",
			path: "/home/user/src/github.com/foo/bar",
			rules: []config.Rule{
				{FromShell: "/home/user/src/", To: "/s/"},
				{FromShell: "/s/github.com/", To: "GH:"},
			},
			want: "GH:foo/bar",
		},
		{
			name: "regex rule",
			path: "/home/user/src/github.com/foo/bar",
			rules: []config.Rule{
				{FromRegex: `/home/[^/]+`, To: "~"},
			},
			want: "~/src/github.com/foo/bar",
		},
		{
			name: "regex with capture groups",
			path: "/home/user/src/github.com/foo/bar",
			rules: []config.Rule{
				{FromRegex: `^/home/([^/]+)/src/github\.com/`, To: "GH($1):"},
			},
			want: "GH(user):foo/bar",
		},
		{
			name:  "dots and colons preserved",
			path:  "/tmp/my.project:v2",
			rules: nil,
			want:  "/tmp/my.project:v2",
		},
		{
			name: "shorten path components to first char",
			path: "/abc/def/ghi/jkl",
			rules: []config.Rule{
				{FromRegex: `([^/])[^/]+/`, To: "$1/"},
			},
			want: "/a/d/g/jkl",
		},
		{
			name: "string replaces first occurrence only",
			path: "/a/b/a/b",
			rules: []config.Rule{
				{FromShell: "/a", To: "/x"},
			},
			want: "/x/b/a/b",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Abbreviate(tt.path, tt.rules, false)
			if err != nil {
				t.Fatalf("Abbreviate() error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Abbreviate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAbbreviateIgnoreErrors(t *testing.T) {
	rules := []config.Rule{
		// syntax error in shell causes sh to exit non-zero
		{FromShell: "$(", To: "X"},
		{FromShell: "/home", To: "~"},
	}
	got, err := Abbreviate("/home/user", rules, true)
	if err != nil {
		t.Fatalf("Abbreviate() with ignoreErrors should not error, got: %v", err)
	}
	if got != "~/user" {
		t.Errorf("Abbreviate() = %q, want %q", got, "~/user")
	}
}

func TestAbbreviateValidationError(t *testing.T) {
	rules := []config.Rule{
		{To: "bad"},
	}
	_, err := Abbreviate("/home/user", rules, false)
	if err == nil {
		t.Error("expected error for rule with neither string nor regex")
	}
}

func TestAbbreviateValidationErrorIgnored(t *testing.T) {
	rules := []config.Rule{
		{To: "bad"},
		{FromShell: "/home", To: "~"},
	}
	got, err := Abbreviate("/home/user", rules, true)
	if err != nil {
		t.Fatalf("Abbreviate() with ignoreErrors should not error, got: %v", err)
	}
	if got != "~/user" {
		t.Errorf("Abbreviate() = %q, want %q", got, "~/user")
	}
}
