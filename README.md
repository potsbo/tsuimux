# tsuimux

tmux session-directory mapper. Each directory gets exactly one tmux session.

"tsui" (対) means "pair" in Japanese — pairing tmux sessions with directories.

## Requirements

- tmux 3.1+
- Go 1.25+

## Install

```sh
go install github.com/potsbo/tsuimux@latest
```

## Usage

```sh
# Open (or switch to) the session for a directory
tsuimux open ~/src/github.com/potsbo/tsuimux

# Open the session for the current directory
tsuimux open

# Preview the abbreviated name (debug)
tsuimux abbreviate ~/src/github.com/potsbo/tsuimux
```

If a session already exists for that directory, tsuimux switches to it.
If not, it creates a new session with an abbreviated name.

## Configuration

Config file: `~/.config/tsuimux/config.yaml` (XDG compliant)

Auto-generated on first run with a default rule:

```yaml
abbreviations:
  - from_shell: "$HOME"
    to: "~"
```

### Abbreviation rules

Rules are applied top-to-bottom to transform directory paths into session names.

- **`from_shell`** — literal string match. Value is evaluated as POSIX shell (`$VAR`, `$(command)`).
- **`from_regex`** — regex match. Uses Go `regexp` syntax. Supports capture groups (`$1`, `$2`).
- **`to`** — replacement string.

Each rule uses either `from_shell` or `from_regex` (not both).

### Example

```yaml
abbreviations:
  - from_shell: "$(ghq root)/github.com/"
    to: "GH:"
  - from_shell: "$HOME"
    to: "~"
```

`/home/user/src/github.com/foo/bar` → `GH:foo/bar`

### Composing with other tools

```sh
# Pick a ghq-managed repo and open it
tsuimux open "$(ghq list -p | fzf)"

# Pick a project root (monorepo/worktree-aware)
tsuimux open "$(ghq list --full-path | roots --depth 4 --root-file .git | fzf)"

# Pick from existing sessions
tsuimux open "$(tmux list-sessions -F '#{session_path}' | fzf)"
```

## License

MIT
