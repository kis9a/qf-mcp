# CLAUDE.md

このファイルは、Claude Code (claude.ai/code) がこのリポジトリのコードを扱う際のガイダンスを提供します。

## プロジェクト概要

これは、AIアシスタントがNeovimのRPCインターフェースを通じてVimのquickfixおよびlocation listと対話できるようにするModel Context Protocol (MCP)サーバーです。このサーバーは、quickfixナビゲーション、フック管理、Vimコマンド実行をプログラムで制御できる7つのMCPツールを公開しています。

## 開発コマンド

### ビルド
```bash
go build -o qf-mcp ./cmd/qf-mcp
```

### テスト実行
```bash
# ユニットテスト
go test ./internal/... -v

# 統合テスト(実行中のNeovimインスタンスが必要)
# ターミナル1: Neovimを起動
nvim --listen /tmp/nvim-test.sock --headless

# ターミナル2: 統合テストを実行
NVIM_TEST_ADDRESS=/tmp/nvim-test.sock go test ./test/... -v

# または、ヘルパースクリプトを使用(Neovimを自動起動)
./test/setup_test.sh go test ./test/... -v
```

### サーバーの実行
```bash
# Unixソケットを使用
qf-mcp --nvim-address /tmp/nvim.sock

# 環境変数を使用
NVIM_LISTEN_ADDRESS=/tmp/nvim.sock qf-mcp

# TCPソケットを使用
qf-mcp --nvim-address localhost:6666
```

## アーキテクチャ

コードベースは階層化されたアーキテクチャに従っています:

```
cmd/qf-mcp/main.go
    ↓ 作成
internal/mcp/server.go (MCPサーバー)
    ↓ 登録
internal/tools/*.go (ツール実装)
    ↓ 使用
internal/nvim/client.go (Neovim RPCラッパー)
    ↓ msgpack-rpc経由で通信
Neovimインスタンス (--listen)
```

### 主要コンポーネント

1. **MCPレイヤー** (`internal/mcp/server.go`)
   - MCP SDKサーバーをラップ
   - MCPプロトコル用のstdioトランスポートを管理
   - サーバーのライフサイクルとグレースフルシャットダウンを処理
   - 起動時にNeovimに接続

2. **ツールレイヤー** (`internal/tools/`)
   - 各ツールには独自のファイルがあります: `qf_set_list.go`, `qf_get_item.go`, `qf_jump.go`, `qf_hooks.go`, `vim_cmd.go`, `health.go`, `qf_get_list.go`
   - `register.go`はすべてのツールをMCPサーバーに登録
   - `types.go`は共有データ構造を定義
   - ツールはクライアントラッパー経由でNeovimと通信

3. **Neovimクライアント** (`internal/nvim/`)
   - `client.go`: タイムアウト処理(デフォルト30秒)を備えたneovim/go-clientのラッパー
   - `connection.go`: アドレスの解析と検出を処理
   - すべてのRPC呼び出しはタイムアウト保護のためにgoroutine + channelを使用
   - 重要: RPCクライアントが動作するには、`Serve()`をgoroutineで実行する必要があります

4. **エラーハンドリング** (`internal/errors/errors.go`)
   - 構造化されたエラーコード(1xxx:接続、2xxx:検証、4xxx:セキュリティ、5xxx:タイムアウト)
   - `QFMCPError`はエラーをコードとコンテキストでラップ
   - すべてのツールエラーは適切なコードを持つ構造化されたエラーを返す必要があります

5. **ロギング** (`internal/logz/logger.go`)
   - 構造化されたJSONロギングにzerologを使用
   - すべてのログはstderrに出力(stdoutはMCPプロトコル用に予約)
   - LOG_LEVEL環境変数を設定して詳細度を制御

## 重要な実装詳細

### Neovim RPCクライアントパターン

neovim/go-clientライブラリを使用する場合、メッセージハンドラをgoroutineで起動する**必要があります**:

```go
nvimClient, _ := nvim.New(conn, conn, conn, nil)
go func() {
    nvimClient.Serve()  // 必須 - これがないとRPC呼び出しが永久にハングします
}()
time.Sleep(100 * time.Millisecond)  // ハンドラの起動に時間を与える
```

正規の実装については`internal/nvim/client.go:67-75`を参照してください。

### タイムアウトパターン

すべてのNeovim操作はハングを防ぐためにタイムアウトパターンを使用します:

```go
ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
defer cancel()

done := make(chan error, 1)
go func() {
    done <- c.nvim.Call(fn, result, args...)
}()

select {
case err := <-done:
    return err
case <-ctx.Done():
    return errors.Newf(errors.ErrTimeout, ...)
}
```

このパターンは`internal/nvim/client.go`の`Command()`、`Eval()`、`Call()`メソッドで使用されています。

### セキュリティ: コマンドホワイトリスト

`vim.cmd`ツールは`internal/tools/vim_cmd.go:13-36`で厳格なコマンドホワイトリストを強制します。承認されたコマンドのみが実行可能です。新しいコマンドを追加する場合:

1. `allowedCommands`スライスに追加
2. 危険な文字(パイプ、セミコロン、シェルエスケープ)をチェック
3. 違反に対して`errors.ErrCommandNotAllowed`(コード4001)を返す

### フックシステム統合

サーバーには優雅なフォールバック戦略があります:
- 起動時にフックシステムの可用性をチェック
- 見つからない場合は警告をログに記録するが操作は継続
- フックを必要とするツールは実行時に特定のエラーを返す
- `SetList`と`Jump`ツールは利用可能な場合はフックAPIを優先しますが、標準のVimコマンドにフォールバック

実装は`internal/nvim/client.go:238-262`とツールファイルを確認してください。

## テスト戦略

### ユニットテスト
- 個々のツールのパラメータ解析と検証をテスト
- Neovimクライアントのレスポンスをモック
- エラーハンドリングとエッジケースに焦点

### 統合テスト
- `--listen`フラグを持つ実際のNeovimインスタンスが必要
- `setup_test.sh`を使用してNeovimをヘッドレスモードで起動
- 実際のRPC通信とquickfix操作をテスト
- 例については`test/integration_test.go`を参照

### 手動テスト
1. Neovimを起動: `nvim --listen /tmp/nvim.sock`
2. サーバーをビルドして実行: `go build -o qf-mcp ./cmd/qf-mcp && ./qf-mcp --nvim-address /tmp/nvim.sock`
3. stdin経由でMCPメッセージを送信(JSON-RPC形式)

## デバッグ

### デバッグログの有効化
```bash
LOG_LEVEL=debug qf-mcp --nvim-address /tmp/nvim.sock
```

### よくある問題

**タイムアウトエラー (5001)**:
- Neovimが応答しているかチェック
- Neovimで長時間実行されているプロセスを探す
- Neovimで`:echo serverstart('/tmp/nvim.sock')`を使用してRPC接続を確認

**接続拒否 (1004)**:
- Neovimが実行中か確認: `ls -l /tmp/nvim.sock`
- ソケットのパーミッションがqf-mcpを実行するユーザーと一致するかチェック
- Neovimが`--listen`で起動されたか、または`serverstart()`が呼び出されたことを確認

**コマンドが許可されていない (4001)**:
- コマンドがホワイトリストにありません - `internal/tools/vim_cmd.go:13-36`を確認
- 安全であればホワイトリストに追加、そうでなければカスタムVimScriptには`qf.add_hooks`を使用

## 依存関係

- `github.com/modelcontextprotocol/go-sdk` - MCPプロトコル実装
- `github.com/neovim/go-client` - Neovim RPCクライアント(msgpack-rpc)
- `github.com/rs/zerolog` - 構造化ロギング

Goバージョン: 1.23.0 (`go.mod`を参照)

## MCPプロトコル詳細

サーバーはstdioトランスポートを使用します:
- stdinからJSON-RPCメッセージを読み取り
- stdoutにレスポンスを書き込み
- stderrにログ出力(決してstdoutを汚染しない)

すべてのツールハンドラは`internal/tools/register.go`のパターンに従います:
1. `CallToolRequest.Params.Arguments`をJSONとして解析
2. スキーマに対してパラメータを検証
3. ツールロジックを実行
4. JSONコンテンツまたはエラーを持つ`CallToolResult`を返す

## コードパターン

### エラーの返却
常に構造化されたエラーを使用:
```go
return errors.Newf(errors.ErrTimeout, err, "operation timed out: %s", op)
```

### ロギング
コンテキストを持つ構造化ロギングを使用:
```go
t.logger.Info().Str("command", cmd).Msg("Executing command")
```

### ツール登録
各ツールには以下が必要:
1. `internal/tools/tool_name.go`での実装
2. `internal/tools/register.go`での登録関数
3. 入力スキーマ関数
4. パラメータ解析関数
