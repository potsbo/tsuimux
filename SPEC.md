# tsuimux - tmux session-directory mapper

tmux のセッションとディレクトリを一対一対応させる CLI ツール。

## 設計思想

- tmux 以外の外部ツールにはできる限り依存しない
- 他のツール（fzf, ghq 等）との連携はユーザー側の組み合わせに委ねる
- tsuimux はシンプルな入力（`open`）を提供し、責務を「ディレクトリに対応するセッションを開く」一点に絞る
- セッション名の命名（naming）は表示ラベルであり、コアは directory → session の対応管理
- 凝った abbreviation は外部ツールに委ねる

## 概要

- ディレクトリを指定すると、対応する tmux セッションを開く（なければ作成）
- セッション名は組み込みデフォルト（`$HOME` → `~` + sanitize）または `--name` フラグで決定
- Go で実装し、シングルバイナリで配布
- tmux 3.1 以上を要求（`session_path` フォーマットを使用するため）
- 設定ファイル不要（config-less）

## コマンド

### `tsuimux open [directory]`

指定されたディレクトリに対応する tmux セッションを開く。引数なしの場合はカレントディレクトリを対象とする。

#### フラグ

- `--name <name>` — セッション名の候補を指定する。指定された場合、sanitize のみ適用して使用する。省略時は組み込みデフォルトで名前を生成する。

#### 動作フロー

1. ディレクトリを絶対パスに正規化する（末尾スラッシュは除去）
2. 既存の tmux セッション一覧を `session_path` で検索し、同じディレクトリのセッションを探す
3. セッションが存在する場合:
   - tmux の外にいる → `tmux attach-session -t <session>`
   - tmux の中にいる → `tmux switch-client -t <session>`
4. セッションが存在しない場合:
   - `--name` が指定されていればそれを sanitize して使用
   - 未指定なら組み込みデフォルト名を生成（`$HOME` → `~` + sanitize）
   - 既存セッション名との衝突を回避する（`-2`, `-3`, ... サフィックス）
   - `tmux new-session -d -s <session_name> -c <directory>` で新規作成
   - その後、上記と同じ方法で attach/switch

### 組み込みデフォルト名生成

絶対パス中の `$HOME` を `~` に置換し、tmux セッション名の制約文字（`.` `:`)をアンダースコア（`_`）に置換する。

例: `/home/potsbo/src/github.com/potsbo/tsuimux` → `~/src/github_com/potsbo/tsuimux`

### tmux セッション名の制約（sanitization）

tmux のセッション名にはドット (`.`) とコロン (`:`) を含められない。`open` コマンドはセッション名に対してこれらの文字をアンダースコア (`_`) に置換する。この処理は `--name` で指定された名前にも適用される。

## ディレクトリとセッションの対応管理

セッション作成時に `-c <directory>` でディレクトリを設定するため、tsuimux 独自の状態管理ファイルは持たない。tmux 自体が情報源となる。

ディレクトリの特定には `tmux list-sessions -F '#{session_name}\t#{session_path}'` を使用する。

## tmux の中にいるかの判定

環境変数 `$TMUX` が設定されていれば tmux の中にいると判断する。

## エラーハンドリング

- tmux がインストールされていない → エラーメッセージを表示して終了
- 指定されたディレクトリが存在しない → エラーメッセージを表示して終了
- tmux サーバーが起動していない → 新規セッション作成時に自動で起動される（tmux のデフォルト動作）

## 連携例（参考）

tsuimux 自体はセッション一覧やインタラクティブ選択の機能を持たない。tmux のコマンドや外部ツールと組み合わせて実現できる。

```sh
# fzf で既存セッションのディレクトリを選んで開く
tsuimux open "$(tmux list-sessions -F '#{session_path}' | fzf)"

# 外部 abbreviation ツールとの組み合わせ
tsuimux open ~/src/project --name "$(abbr-tool ~/src/project)"

# Pick a ghq-managed repo and open it
tsuimux open "$(ghq list -p | fzf)"
```

## 将来の拡張候補（v1 スコープ外）

- `tsuimux kill <directory>` - セッションの終了
- セッション作成時のフック（特定のディレクトリで特定のコマンドを実行）
- クエリ系機能（path → name 取得、dry-run）
- サブコマンド構造の見直し（open をルートにするか等）
