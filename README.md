# qf-mcp

Model Context Protocol (MCP) サーバー。AIアシスタントがNeovimのRPCインターフェースを通じてVimのquickfixおよびlocation listと対話できるようにします。Claudeやその他のMCPクライアントが、エディタ内のコードエラー、検索結果、カスタムquickfixエントリを直接操作できます。

## 概要

qf-mcpは、AIアシスタントとVimの強力なquickfixシステムの橋渡しをします。quickfix操作をMCPツールとして公開することで、AIが以下を実行できます:

- 様々なソース（lintエラー、検索結果、git diff）からquickfixリストを作成・追加
- quickfixアイテムをプログラム的にナビゲート
- 制御された安全な方法でVimコマンドを実行
- 高度なワークフロー自動化のためにquickfix操作に動的フックを追加

サーバーはNeovimとRPC (msgpack-rpc) で通信するため、X11自動化ツールが動作しないWayland環境を含む、すべてのNeovimセットアップと互換性があります。

## 機能

- **7つのMCPツール** による包括的なquickfix制御:
  - `qf.set_list` - quickfixまたはlocation listの作成・追加
  - `qf.get_cursor_item` - 現在のquickfixアイテムの詳細取得
  - `qf.get_list` - quickfixリスト全体の取得
  - `qf.jump` - quickfixアイテム間のナビゲーション
  - `qf.add_hooks` - quickfix操作への動的フック追加（`--allow-hooks` を付けたときだけ）
  - `vim.cmd` - ホワイトリストに登録されたVimコマンドの実行
  - `health_check` - サーバーステータスの確認

- **Neovim RPC統合** - UnixソケットまたはTCP経由の直接通信
- **Wayland互換** - X11依存なし、Neovimが動作するすべての環境で動作
- **コマンドホワイトリスト** - `vim.cmd` は登録済みのコマンドだけを実行。任意のコマンドを動かせる `qf.add_hooks` は、起動時に許可したときだけ提供
- **拡張可能なフックシステム** - quickfix操作にカスタム動作を追加
- **構造化エラーハンドリング** - デバッグ用の詳細なエラーコードとメッセージ

## 前提条件

### 必須
- **Neovim 0.9+** (`--listen`サポート付き)
- **Go 1.23+** (ソースからビルドする場合)

### オプション (高度な機能用)
- **vim-qfhooks プラグイン** - `qf.add_hooks`ツールと高度なquickfix操作に必要
  - リポジトリ: https://github.com/kis9a/vim-qfhooks
  - **注意**: コアのquickfix機能（set_list, get_cursor_item, jump等）はこのプラグインなしでも動作します
  - このプラグインがない場合、`qf.add_hooks`ツールは利用できず、一部の高度な機能が標準のVim APIにフォールバックします

## インストール

詳細なインストール手順は [INSTALL.md](INSTALL.md) を参照してください。

### クイックスタート

```bash
# 1. NeovimをRPCリスナー付きで起動
nvim --listen /tmp/nvim.sock

# 2. MCPサーバーを実行
qf-mcp --nvim-address /tmp/nvim.sock
```

サーバーはstdioトランスポート上で起動し、MCPプロトコルメッセージを受信する準備が整います。

## MCPツール

### 1. qf.set_list

提供されたアイテムでquickfixまたはlocation listを作成または更新します。

**入力スキーマ:**
```json
{
  "items": [
    {
      "file": "/path/to/file.go",
      "lnum": 42,
      "col": 10,
      "text": "undefined variable: foo"
    }
  ],
  "title": "Lint Errors",
  "contextKey": "lint-context",
  "useLocationList": false,
  "action": "r"
}
```

`action` は `"r"`（置き換え、省略時）、`"a"`（追加）、`" "`（新しいリスト）。追加のときは、`title` と `contextKey` を省くと元のまま残ります。

**使用例:**
- linter/コンパイラ出力からquickfixに追加
- 検索結果からナビゲート可能なリストを作成
- コードレビュー用にgit diffハンクをインポート

### 2. qf.get_cursor_item

現在のカーソル位置のquickfixアイテムを取得します。

**入力スキーマ:**
```json
{}
```

**出力:**
```json
{
  "file": "/path/to/file.go",
  "lnum": 42,
  "col": 10,
  "text": "undefined variable: foo",
  "title": "Lint Errors",
  "context": {
    "type": "lint",
    "severity": "error"
  }
}
```

### 3. qf.jump

quickfixリスト内をナビゲートします。

**入力スキーマ:**
```json
{
  "op": "next"
}
```

**サポートされる操作:**
- `next` / `prev` - 次/前のアイテムへジャンプ
- `first` / `last` - 最初/最後のアイテムへジャンプ
- `open` / `close` - quickfixウィンドウを開く/閉じる
- `cc` - 現在のアイテムへジャンプ

### 4. qf.add_hooks

quickfix操作に動的フックを追加します。

**注意**: このツールには **vim-qfhooks プラグイン** が必要です。フックには任意のVimコマンド（`!` による外部コマンドも）を書けるので、AIに任せてよいときだけ、`qf-mcp --allow-hooks` で起動してください。付けなければ、このツールはAIに見えません。

同じ `contextKey`（または `titlePattern`）のフックは置き換わります。ほかのキーのフックは変わりません。

**入力スキーマ:**
```json
{
  "contextKey": "my-context",
  "hooks": [
    {
      "cmds": ["copen"],
      "stage": "after",
      "hook": "echo 'Quickfix opened'",
      "priority": 10
    }
  ]
}
```

**使用例:**
- quickfixが開かれたときに自動的にアクションを実行
- 特定のコンテキストに基づいてワークフローをカスタマイズ
- エディタとAIアシスタント間のインタラクションを自動化

### 5. vim.cmd

ホワイトリストに登録されたVimコマンドを実行します。

**入力スキーマ:**
```json
{
  "cmd": "copen"
}
```

**ホワイトリスト登録コマンド:**
- `copen`, `cclose`, `clist`, `lopen`, `lclose`, `llist`, `botright copen`, `botright lopen` - Quickfix/location listの表示
- `cnext`, `cprev`, `cfirst`, `clast`, `cc`, `lnext`, `lprev`, `lfirst`, `llast`, `ll` - ナビゲーション
- `cnfile`, `cpfile`, `lnfile`, `lpfile` - ファイル間ナビゲーション
- `bdelete`, `quit` - バッファとウィンドウを閉じる

**セキュリティ注意**: その他のコマンドは任意のコード実行を防ぐためブロックされます。コマンド名は小文字で書きます（`Quit` のような大文字始まりは、利用者が定義した別のコマンドなので拒否します）。また、`qf.set_list` の `file` に `://` を含むもの（`term://` など）は、開いただけでコマンドが動くことがあるため受け付けません。

これらは直接実行するコマンドの制限で、隔離ではありません。あなたが登録したフックや autocmd は、AI がリスト内を移動したときにも動きます。`--allow-hooks` で追加したフックは、サーバーを止めても Neovim を終了するまで残ります。

### 6. health_check

Neovim接続とフックシステムの可用性を確認します。

**入力スキーマ:**
```json
{}
```

**出力:**
```json
{
  "neovimConnected": true,
  "qfhooksInstalled": true,
  "version": {
    "major": "0",
    "minor": "12",
    "patch": "4",
    "api_level": "14"
  }
}
```

## 設定

### 環境変数

- `NVIM_LISTEN_ADDRESS` - Neovimソケットアドレス（`--nvim-address`フラグで上書き可能）
- `LOG_LEVEL` - ログレベル: `debug`, `info`, `warn`, `error` (デフォルト: `info`)

### Claude Desktop設定

`~/Library/Application Support/Claude/claude_desktop_config.json`に追加:

```json
{
  "mcpServers": {
    "qf-mcp": {
      "command": "/usr/local/bin/qf-mcp",
      "args": ["--nvim-address", "/tmp/nvim.sock"],
      "env": {
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

### NeovimをRPC付きで起動

**Unixソケット（推奨）:**
```bash
nvim --listen /tmp/nvim.sock
```

**TCPソケット:**
```bash
nvim --listen localhost:6666
```

**init.vimで自動起動:**
```vim
" ~/.config/nvim/init.vim
call serverstart('/tmp/nvim.sock')
```

**Lua設定:**
```lua
-- ~/.config/nvim/init.lua
vim.fn.serverstart('/tmp/nvim.sock')
```

## アーキテクチャ

```
┌─────────────────┐
│  Claude / AI    │
│    Assistant    │
└────────┬────────┘
         │ MCP Protocol (stdio)
┌────────▼────────┐
│    qf-mcp       │
│   MCP Server    │
└────────┬────────┘
         │ msgpack-rpc
         │
┌────────▼────────┐
│     Neovim      │
│  ┌───────────┐  │
│  │ Quickfix  │  │ - Quickfix/location list
│  │  System   │  │ - ナビゲーション
│  └───────────┘  │ - フックシステム (vim-qfhooks使用)
│                 │ - コンテキスト管理
│                 │ - 動的フック
└─────────────────┘
```

## 使用例ワークフロー

### Git Diffによるコードレビュー

```
1. Claudeに依頼: "現在のgit diffの全変更をquickfixリストに作成して"
2. Claudeがqf.set_listを使用してdiffハンクをquickfixに追加
3. Claudeがqf.jumpを使用して変更を順にナビゲート
4. 各アイテムについて、Claudeがqf.get_cursor_itemでコンテキストを読み取り
5. Claudeが各変更に基づいてレビューコメントを提供
```

### Lintエラーの修正

```
1. Claudeに依頼: "全てのlintエラーを修正して"
2. Claudeがlintコマンドを実行して出力をパース
3. qf.set_listでエラーをquickfixリストに追加
4. qf.jumpで各エラーに移動
5. qf.get_cursor_itemで詳細を取得し、修正を提案
```

## トラブルシューティング

### Neovimに接続できない

**症状:** `Error code 1004: Connection failed`

**解決方法:**
- Neovimが実行中か確認: `ls -l /tmp/nvim.sock`
- Neovimが`--listen`フラグ付きで起動されているか確認
- qf-mcpとNeovim両方でソケットパスが一致しているか確認

### フックシステムが利用不可

**症状:** health_checkで `qfhooksInstalled: false`、または `qf.add_hooks` がツールの一覧に出ない

**解決方法:**
- `--allow-hooks` を付けて起動しているか確認
- フックシステムはオプション、基本機能はこれなしでも動作します
- フックを有効にするには、vim-qfhooksプラグインをインストール:
  ```vim
  " vim-plug の場合
  Plug 'kis9a/vim-qfhooks'
  ```
- Neovimでプラグインが読み込まれているか確認

### コマンドが許可されない

**症状:** `Error code 4001: Command not allowed`

**説明:** コマンドがセキュリティ上の理由でホワイトリストに登録されていません。

**解決方法:**
- ホワイトリスト登録コマンドのみ使用（vim.cmdドキュメント参照）
- 新しいコマンドをホワイトリストに追加する場合はPRを提出
- カスタムVimScript実行にはqf.add_hooksを使用（`--allow-hooks` が必要）

### パーミッションエラー

**症状:** `Permission denied` on socket

**解決方法:**
- qf-mcpをNeovimと同じユーザーで実行していることを確認
- ソケットファイルのパーミッションを確認: `ls -l /tmp/nvim.sock`

## 開発

### ソースからビルド

```bash
# リポジトリをクローン
git clone https://github.com/kis9a/qf-mcp.git
cd qf-mcp

# バイナリをビルド
go build -o qf-mcp ./cmd/qf-mcp

# テストを実行
go test ./... -v

# Neovimがあれば、統合テストは設定を読まないNeovimを自分で起動します
```

### プロジェクト構造

```
qf-mcp/
├── cmd/qf-mcp/          # メインエントリポイント
├── internal/
│   ├── mcp/             # MCPサーバー実装
│   ├── nvim/            # Neovim RPCクライアント
│   ├── tools/           # MCPツール実装
│   ├── errors/          # エラーコード定義
│   └── logz/            # 構造化ログ
└── test/                # 統合テスト
```

## 貢献

貢献を歓迎します！以下の方法で参加できます:

1. Issueを作成してバグ報告や機能提案
2. PRを提出してコード改善
3. ドキュメントの改善
4. 使用例とワークフローの共有

## ライセンス

MIT License - 詳細は LICENSE ファイルを参照

## 関連プロジェクト

- **vim-qfhooks** - Vimのquickfixフックプラグイン（`qf.add_hooks`機能に必要）
  - https://github.com/kis9a/vim-qfhooks
- [Model Context Protocol](https://modelcontextprotocol.io/) - MCP仕様
- [go-client](https://github.com/neovim/go-client) - Neovim Go RPCクライアント

## サポート

- Issues: [GitHub Issues](https://github.com/kis9a/qf-mcp/issues)
- Discussions: [GitHub Discussions](https://github.com/kis9a/qf-mcp/discussions)

## 謝辞

以下のプロジェクトを使用して構築:
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) - MCPプロトコル実装
- [neovim/go-client](https://github.com/neovim/go-client) - Neovim RPCクライアント
- [zerolog](https://github.com/rs/zerolog) - 構造化ログ
- [vim-qfhooks](https://github.com/kis9a/vim-qfhooks) - Quickfixフックプラグイン
