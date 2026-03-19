# CCPilot

GitHub Issueの自動解決ツール。指定ラベル付きのIssueを監視し、Claude Code CLIを使って自動で実装・コミット・PR作成を行うTUIアプリケーション。

## 技術スタック

- 言語: Go 1.26.1
- TUIフレームワーク: Bubble Tea (bubbletea) + Bubbles + Lipgloss
- 外部CLI依存: `gh` (GitHub CLI), `claude` (Claude Code CLI)

## プロジェクト構成

```
main.go                      # エントリーポイント（前提条件チェック、設定読み込み、TUI起動）
internal/
  config/config.go           # CLI引数パース、Gitリポジトリ・GitHub情報の検出
  ui/
    app.go                   # メインTUIモデル（状態管理、タスクパイプライン）
    keys.go                  # キーバインド定義
    styles.go                # Lipglossスタイル定義
    messages.go              # Bubble Tea用カスタムメッセージ型
    components/
      issuelist.go           # 左ペイン: Issue一覧コンポーネント
      taskdetail.go          # 右ペイン: タスク詳細・ログビューア
  claude/
    claude.go                # Claude Code CLI実行・ストリーミング
    stream.go                # StreamEventからのテキスト抽出
    types.go                 # StreamEvent/Message型定義
  github/
    github.go                # GitHub APIクライアント（gh CLIラッパー）
    types.go                 # Issue/Label型定義
  git/
    git.go                   # Git操作（worktree, commit, push）
  task/
    types.go                 # Task/Status型定義
```

## ビルド・実行

```bash
# ビルド
go build -o ccpilot

# 実行（Gitリポジトリのルートで）
./ccpilot [-interval 60s] [-label ai-ready] [-concurrency 1]
```

## テスト

```bash
go test ./...
```

現時点ではテストファイルは未作成。

## タスク処理パイプライン

1. ラベル付きIssueをポーリングで取得
2. Issue毎にGit worktreeを作成して隔離
3. Claude Code CLIにIssue内容をプロンプトとして実行
4. 変更をコミット・プッシュ
5. PRを自動作成

## コーディング規約

- パッケージは`internal/`配下に機能別で分割
- 外部コマンド実行は`exec.CommandContext`を使用しコンテキストによるキャンセルをサポート
- TUIのメッセージパッシングはBubble Teaの`Cmd`/`Msg`パターンに従う
