# CCPilot

GitHub Issue を自動的に処理する CLI ツール。GitHub の Issue を監視し、Claude Code を使って自動的に実装・PR 作成まで行う。

## プロジェクト構成

- **言語:** Go 1.26.1
- **モジュール:** `github.com/kironono/ccpilot`
- **主要な依存:** bubbletea (TUI), bubbles (UIコンポーネント), lipgloss (スタイリング)
- **外部CLI依存:** `gh` (GitHub CLI), `claude` (Claude Code CLI)

## ディレクトリ構成

```
main.go                        # エントリーポイント (前提条件チェック、設定読み込み、TUI起動)
internal/
  config/config.go             # CLI フラグと設定の読み込み
  claude/                      # Claude Code CLI の実行とストリーム処理
    claude.go                  # Runner: claude CLI をプロンプト付きで実行
    stream.go                  # JSON ストリームイベントの抽出・整形
    types.go                   # データ構造定義
  github/                      # GitHub API (gh CLI 経由)
    github.go                  # Issue 取得、PR 作成
    types.go                   # Issue/PR のデータ構造
  git/git.go                   # Git 操作 (worktree 作成/削除、commit、push)
  task/types.go                # タスクの状態管理 (Pending → Running → Completed/Failed)
  ui/                          # BubbleTea ベースのターミナル UI
    app.go                     # メインの Model (Init/Update/View)
    keys.go                    # キーバインド定義
    messages.go                # BubbleTea メッセージ型
    styles.go                  # lipgloss スタイル定義
    components/
      issuelist.go             # Issue 一覧サイドバー
      taskdetail.go            # タスク詳細・ログパネル
```

## ビルドと実行

```bash
# ビルド
go build -o ccpilot .

# 実行 (GitHub リポジトリ内で)
./ccpilot
./ccpilot -interval 30s -label "ai-ready" -concurrency 2
```

## 前提条件

- `gh` CLI がインストール・認証済みであること
- `claude` CLI (Claude Code) がインストールされていること

## 動作フロー

1. `gh` と `claude` の存在確認
2. Git リポジトリのルートと GitHub リポジトリ名を自動検出
3. 指定ラベル (デフォルト: `ai-ready`) の Issue を定期ポーリング
4. 新しい Issue ごとに git worktree を作成 (ブランチ: `ai/issue-{番号}`)
5. Claude Code CLI でIssueの実装を実行
6. 変更をコミット・プッシュし、PR を作成
7. TUI でリアルタイム進捗を表示

## コーディング規約

- エラーは `fmt.Errorf` でラップして返す
- 外部コマンドの実行は `os/exec` を使用
- UI のメッセージングは BubbleTea の Cmd パターンに従う
