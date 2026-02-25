# tsuimux - tmux session-directory mapper

tmux のセッションとディレクトリを一対一対応させる CLI ツール。

## 設計思想

- tmux 以外の外部ツールにはできる限り依存しない
- 他のツール（fzf, ghq 等）との連携はユーザー側の組み合わせに委ねる
- tsuimux はシンプルな入力（`open`）を提供し、責務を「ディレクトリに対応するセッションを開く」一点に絞る

## 概要

- ディレクトリを指定すると、対応する tmux セッションを開く（なければ作成）
- セッション名はディレクトリパスの abbreviation（短縮表現）として生成される（片方向）
- Go で実装し、シングルバイナリで配布
- tmux 3.1 以上を要求（`session_path` フォーマットを使用するため）

## コマンド

### `tsuimux open [directory]`

指定されたディレクトリに対応する tmux セッションを開く。引数なしの場合はカレントディレクトリを対象とする。

#### 動作フロー

1. ディレクトリを絶対パスに正規化する（末尾スラッシュは除去）
2. abbreviation ルール（後述）に基づいてセッション名を決定する
3. 既存の tmux セッション一覧を `session_path` で検索し、同じディレクトリのセッションを探す
4. セッションが存在する場合:
   - tmux の外にいる → `tmux attach-session -t <session>`
   - tmux の中にいる → `tmux switch-client -t <session>`
5. セッションが存在しない場合:
   - セッション名が既存セッションと衝突する場合はサフィックス（`-2`, `-3`, ...）を付与して回避する
   - `tmux new-session -d -s <session_name> -c <directory>` で新規作成
   - その後、上記と同じ方法で attach/switch

### `tsuimux abbreviate <path>`

パスに abbreviation ルールを適用した結果を出力する。セッションの作成は行わない。ルールのデバッグ・確認用。ディレクトリの存在チェックは行わない。tmux セッション名の制約（`.` `:` の置換）は適用しない（abbreviation は純粋な文字列変換）。

```
$ tsuimux abbreviate ~/src/github.com/potsbo/tsuimux
~/src/github.com/potsbo/tsuimux
```

## Abbreviation（パスの短縮）

ディレクトリの絶対パスに対して、設定ファイルの `abbreviations` を上から順に適用し、セッション名を生成する。この変換は不可逆であり、セッション名は表示用途が主となる。正規の識別子はディレクトリパスとする。

### ルールの形式

各ルールは `from_shell` または `from_regex` のいずれかでマッチ対象を指定し、`to` で置換後の文字列を指定する。`from_shell` と `from_regex` は排他であり、両方指定した場合や両方省略した場合はバリデーションエラーとする。

- **`from_shell`**: POSIX shell として評価した結果でリテラル文字列マッチ。最初に見つかった箇所を置換する。環境変数 (`$HOME`) やコマンド置換 (`$(ghq root)`) が利用できる。
- **`from_regex`**: 正規表現マッチ。Go の `regexp` パッケージの構文に従う。`to` 内で `$1`, `$2` 等のキャプチャグループが使える。POSIX shell 評価しない。
- **`to`**: 置換後の文字列。POSIX shell 評価しない。

### ルールの適用ロジック

Abbreviation は純粋な文字列変換であり、tmux の制約を知らない。

1. パスを絶対パスに正規化
2. 各ルールの `from_shell` を POSIX shell で評価（展開）する
3. `abbreviations` を上から順に適用
4. マッチした箇所を `to` に置換する
5. 置換後の文字列に対して、残りのルールを引き続き適用する

`open` コマンドでは、abbreviation の結果に対してさらに以下を適用してセッション名を決定する:

6. tmux セッション名の制約文字を置換する（sanitization）
7. 既存セッション名との衝突を回避する（`-2`, `-3`, ... サフィックス）

### デフォルトルール

設定ファイルが存在しない場合、以下のデフォルトルールで設定ファイルを自動生成する:

| 順序 | from_shell | to |
|------|------------|---------|
| 1 | `$HOME` | `~` |

例: `/home/potsbo/src/github.com/potsbo/tsuimux` → `~/src/github.com/potsbo/tsuimux`

### tmux セッション名の制約

tmux のセッション名にはドット (`.`) とコロン (`:`) を含められない。`open` コマンドは abbreviation の結果に対してこれらの文字をアンダースコア (`_`) に置換する（sanitization）。この処理は abbreviation とは独立したレイヤーであり、名前衝突回避（`-2`, `-3` サフィックス）と同じ段階で行われる。

## ディレクトリとセッションの対応管理

セッション作成時に `-c <directory>` でディレクトリを設定するため、tsuimux 独自の状態管理ファイルは持たない。tmux 自体が情報源となる。

ディレクトリの特定には `tmux list-sessions -F '#{session_name}:#{session_path}'` を使用する。

## 設定ファイル

### パス

XDG Base Directory Specification に準拠:

- `$XDG_CONFIG_HOME/tsuimux/config.yaml`（`$XDG_CONFIG_HOME` 未設定時は `~/.config/tsuimux/config.yaml`）

### 形式 (YAML)

```yaml
# abbreviation ルール（上から順にチェーン適用）
# from_shell は POSIX shell として評価される（$VAR, $(command) が使える）
abbreviations:
  - from_shell: "$HOME"
    to: "~"
```

### 設定ファイルの解釈

| 状態 | 挙動 |
|------|------|
| ファイルが存在しない | デフォルトルールの内容で設定ファイルを自動生成する |
| ファイルはあるが `abbreviations` キーがない | 置換なし（絶対パスをそのままセッション名にする） |
| `abbreviations: []`（空配列） | 置換なし（同上） |
| `abbreviations` にルールがある | そのルールを使用する |

`open` は常に設定ファイルに基づいて動作する。

## tmux の中にいるかの判定

環境変数 `$TMUX` が設定されていれば tmux の中にいると判断する。

## エラーハンドリング

- tmux がインストールされていない → エラーメッセージを表示して終了
- 指定されたディレクトリが存在しない → エラーメッセージを表示して終了
- tmux サーバーが起動していない → 新規セッション作成時に自動で起動される（tmux のデフォルト動作）
- 設定ファイルのバリデーションエラー（`from_shell`/`from_regex` の両方指定・両方省略等） → エラーメッセージを表示して終了
- `from_shell` の POSIX shell 評価が失敗した場合 → エラーメッセージを表示して終了

`open` コマンドは `--ignore-config-errors` フラグを受け付ける。指定した場合、バリデーションエラーや shell 評価エラーが発生したルールをスキップし、残りのルールで abbreviation を続行する。

## 連携例（参考）

tsuimux 自体はセッション一覧やインタラクティブ選択の機能を持たない。tmux のコマンドと組み合わせて実現できる。

```sh
# fzf で既存セッションのディレクトリを選んで開く
tsuimux open "$(tmux list-sessions -F '#{session_path}' | fzf)"
```

## 将来の拡張候補（v1 スコープ外）

- `tsuimux kill <directory>` - セッションの終了
- セッション作成時のフック（特定のディレクトリで特定のコマンドを実行）
