# dburl - DB接続URL生成CLIツール

各種データベース（MySQL, PostgreSQL, SQLite, SQL Server, MongoDB, Redis）の接続URL / DSN を生成する Go 製 CLI ツールです。  
外部依存ライブラリなしの標準ライブラリのみで動作します。

## インストール

Go 1.24 以上がインストールされていれば、以下の 1 コマンドで `dburl` コマンドをインストールできます。

```bash
go install github.com/gantake11/rice-management/tools/dburl@latest
```

インストール後、`dburl` コマンドが見つからない場合は `$(go env GOPATH)/bin` を `PATH` に追加してください。

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

### ローカルソースからビルド・インストールする場合

```bash
git clone https://github.com/gantake11/rice-management.git
cd rice-management/tools/dburl
go install .
```

## 対応フォーマット
- `uri`（デフォルト）: 標準的な URI 形式（例: `mysql://...`, `postgresql://...`）
- `jdbc`: Java / Spring Boot 向け JDBC URL（例: `jdbc:mysql://...`）
- `go-dsn`: Go ドライバ向け DSN 形式（例: `user:pass@tcp(localhost:3306)/dbname`）

## 使い方

`dburl <db-type> [flags]` の形式で実行できます（従来の `dburl -t <db-type> [flags]` も利用可能です）。

### 1. コマンドラインから生成

```bash
# MySQL (標準URI)
dburl mysql -u rice_user -p rice_password -d rice_management -q charset=utf8mb4
# => mysql://rice_user:rice_password@localhost:3306/rice_management?charset=utf8mb4

# MySQL (Spring Boot / JDBC URL)
dburl mysql -f jdbc -H localhost -P 3306 -d rice_management \
  -q serverTimezone=Asia/Tokyo -q characterEncoding=utf8
# => jdbc:mysql://localhost:3306/rice_management?characterEncoding=utf8&serverTimezone=Asia%2FTokyo

# PostgreSQL (特殊文字入りパスワードは自動URLエンコード)
dburl postgres -H db.example.com -u app -p 'p@ss:w/rd#1' -d mydb -q sslmode=require
# => postgresql://app:p%40ss%3Aw%2Frd%231@db.example.com:5432/mydb?sslmode=require

# Go DSN (go-sql-driver/mysql)
dburl mysql -f go-dsn -u rice_user -p rice_password -d rice_management -q parseTime=true
# => rice_user:rice_password@tcp(localhost:3306)/rice_management?parseTime=true

# SQLite (ファイルパスをそのまま指定可能)
dburl sqlite ./app.db
# => sqlite:///./app.db

dburl sqlite ./app.db -f jdbc
# => jdbc:sqlite:./app.db

# 標準入力からパスワードを安全に渡す（シェル履歴に残らない）
echo -n 'my#secret' | dburl mysql -u root --password-stdin -d app

# パスワードをマスクして出力（共有・ログ確認用）
dburl mysql -u rice_user -p secret -d rice_management --mask

# バージョン確認
dburl version
```

### 2. 対話モード

```bash
dburl -i
```
（ターミナル上で引数なしで `dburl` を実行した場合も対話モードで起動します）

## オプション一覧

| フラグ | 短縮 | 説明 |
| :--- | :--- | :--- |
| `--type` | `-t` | DB種別 (`mysql`, `postgres`, `sqlite`, `sqlserver`, `mongodb`, `redis`) ※第1引数でも指定可 |
| `--format` | `-f` | 出力形式 (`uri`, `jdbc`, `go-dsn`) デフォルト: `uri` |
| `--host` | `-H` | ホスト名（デフォルト: `localhost`） |
| `--port` | `-P` | ポート番号（省略時は各DBのデフォルトポート） |
| `--user` | `-u` | ユーザー名 |
| `--password` | `-p` | パスワード |
| `--password-stdin` | — | 標準入力からパスワードを読み込む |
| `--db` | `-d` | DB名（SQLiteはファイルパス、RedisはDB番号） |
| `--param` | `-q` | クエリパラメータ `key=value`（複数回指定可） |
| `--interactive` | `-i` | 対話モードで起動 |
| `--mask` | — | パスワードを `****` にマスクして出力 |
| `--version` | `-v` | バージョンを表示 |
