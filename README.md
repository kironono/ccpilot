# ccpilot

GitHub Issue を自動的に解決する CLI ツールです。指定したラベルが付いた Issue を監視し、Claude Code を使って自動で実装・コミット・PR 作成までを行います。

## 必要なツール

- [Go](https://golang.org/) 1.26.1 以上
- [gh](https://cli.github.com/) (GitHub CLI) - 認証済みであること
- [claude](https://docs.anthropic.com/en/docs/claude-code) (Claude Code CLI)

## インストール

```bash
go build -o ccpilot ./
```

## 使い方

GitHub リポジトリのディレクトリ内で実行します。リポジトリ名やデフォルトブランチは `gh` CLI から自動検出されます。

```bash
./ccpilot [オプション]
```

### オプション

| フラグ | デフォルト値 | 説明 |
|---|---|---|
| `-label` | `ai-ready` | 監視対象の GitHub Issue ラベル |
| `-interval` | `60s` | Issue のポーリング間隔 |
| `-concurrency` | `1` | 同時実行タスク数の上限 |

### 実行例

```bash
# デフォルト設定で実行
./ccpilot

# カスタム設定で実行
./ccpilot -label "ai-ready" -interval 30s -concurrency 2
```

## 動作の流れ

1. `gh` と `claude` CLI の存在・認証確認
2. Git リポジトリのルートと GitHub リポジトリ名を自動検出
3. 指定ラベル (デフォルト: `ai-ready`) の Issue を定期ポーリング
4. 既にリンク済みの PR がある Issue はスキップ
5. Issue ごとに `.ccpilot-workspaces/` 配下に git worktree を作成 (ブランチ: `ccpilot/{issue番号}-{slug}-{hash}`)
6. Claude Code CLI で Issue の実装を実行
7. 変更があればコミット・プッシュし、PR を自動作成
8. TUI でリアルタイム進捗を表示

### タスクのステータス

| ステータス | 表示 | 説明 |
|---|---|---|
| Pending | `P` | 処理待ち |
| Preparing | `C` | worktree を作成中 |
| Running | `R` | Claude Code を実行中 |
| Committing | `M` | 変更をコミット中 |
| CreatingPR | `PR` | PR を作成中 |
| Completed | `OK` | 完了 |
| Failed | `!` | 失敗 |
| Skipped | `S` | PR が既に存在するためスキップ |

## TUI

実行中はターミナル UI が表示されます。

- **左ペイン**: Issue 一覧とステータス
- **右ペイン**: 選択中タスクの詳細情報と実行ログ

### キーバインド

| キー | 操作 |
|---|---|
| `↑` / `k` | カーソルを上に移動 |
| `↓` / `j` | カーソルを下に移動 |
| `Tab` | ペインの切り替え (Issue一覧 ↔ タスク詳細) |
| `Enter` | Issue を選択 |
| `r` | Issue を手動で再取得 |
| `PgUp` | ログを上にスクロール |
| `PgDn` | ログを下にスクロール |
| `?` | ヘルプの表示/非表示 |
| `q` / `Ctrl+C` | 終了 |

## ライセンス

MIT
