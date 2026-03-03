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

# Specify a custom session name
tsuimux open ~/src/github.com/potsbo/tsuimux --name "my-project"

# Use an external abbreviation tool
tsuimux open ~/src/project --name "$(abbr-tool ~/src/project)"
```

If a session already exists for that directory, tsuimux switches to it.
If not, it creates a new session with a generated name (or the name you specified).

### Default naming

The built-in default replaces `$HOME` with `~` and sanitizes tmux-invalid characters (`.` `:` → `_`).

`/home/user/src/github.com/foo/bar` → `~/src/github_com/foo/bar`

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
