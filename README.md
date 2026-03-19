# ccpilot

GitHub Issue を自動的に解決する CLI ツールです。指定したラベルが付いた Issue を監視し、Claude Code を使って自動で実装・コミット・PR 作成までを行います。

## 必要なツール

- [Go](https://golang.org/) 1.26.1 以上
- [gh](https://cli.github.com/) (GitHub CLI) - 認証済みであること
- [claude](https://claude.ai/claude-code) (Claude Code CLI)

## インストール

```bash
go build -o ccpilot ./
```

## 使い方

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

1. 指定ラベルが付いた GitHub Issue を定期的に取得
2. Issue ごとに git worktree を `.ccpilot-workspaces/` 配下に作成
3. Issue の内容をプロンプトとして Claude Code を実行
4. 変更があればコミット・プッシュし、PR を自動作成

### タスクのステータス

| ステータス | 説明 |
|---|---|
| Pending | 処理待ち |
| Preparing | worktree を作成中 |
| Running | Claude Code を実行中 |
| Committing | 変更をコミット中 |
| CreatingPR | PR を作成中 |
| Completed | 完了 |
| Failed | 失敗 |

## TUI

実行中はターミナル UI が表示されます。

- **左ペイン**: Issue 一覧とステータス
- **右ペイン**: 選択中タスクの実行ログ

### キーバインド

| キー | 操作 |
|---|---|
| `↑` / `k` | カーソルを上に移動 |
| `↓` / `j` | カーソルを下に移動 |
| `q` / `Ctrl+C` | 終了 |

## ライセンス

MIT
