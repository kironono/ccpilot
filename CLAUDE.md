# ccpilot

GitHub Issueを監視し、Claude Codeを使って自動的に実装・PRを作成するCLIツール。

## ビルド・実行

```bash
# ビルド
go build -o ccpilot .

# 実行（要: gh CLI, claude CLI）
./ccpilot
./ccpilot -label ai-ready -interval 60s -concurrency 1
```

## 前提条件

- Go 1.26.1
- `gh` CLI（認証済み）
- `claude` CLI

## プロジェクト構成

```
main.go                         # エントリポイント（前提条件チェック、設定読み込み、UI起動）
internal/
  config/config.go              # 設定管理（CLIフラグ、gitリポジトリ検出）
  claude/                       # Claude CLI連携（ストリーミングJSON実行・パース）
  github/                       # GitHub CLI連携（Issue取得、PR作成）
  git/                          # Git操作（worktree作成・削除、commit、push）
  task/types.go                 # タスク状態管理（Pending→Preparing→Running→Committing→CreatingPR→Completed）
  ui/                           # Bubble Tea TUI（イベント駆動型UI）
    app.go                      # メインUIモデル・イベントハンドリング
    components/                 # UIコンポーネント（Issue一覧、タスク詳細）
```

## アーキテクチャ

- **TUIフレームワーク**: Charmbracelet Bubble Tea（イベント駆動）
- **外部CLI依存**: `gh`（GitHub操作）、`claude`（コード生成）
- **並行処理**: MaxConcurrent設定による同時実行数制御
- **ワークフロー**: Issue取得 → worktree作成 → Claude実行 → commit → PR作成
