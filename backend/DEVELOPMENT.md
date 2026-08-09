# DEVELOPMENT.md
zero-interview の開発方針

### 1. 型ベースの開発方針
Protobuf と Connect-go を軸にし、API契約とデータ構造の型安全性を徹底する！

### 2. レイヤーの責務分離
保守性を高めるため、以下の多層アーキテクチャを採用

`handler.go`: ConnectRPCの入出力処理、エラーの connect.Code 変換

`service.go`: ビジネスロジック、エラーのドメインマッピング

`repository.go`: sqlx によるDBアクセス、生エラーの返却

`model.go`: 構造体およびDBマッピングタグの定義

`context.go`: コンテキスト値の安全なやり取り（オプション）

### 3. 読み取り専用APIの設計
副作用のないRPCには、Protobufでオプションを明示する！

```
Protocol Buffers
rpc GetJob(GetJobRequest) returns (GetJobResponse) {
  option idempotency_level = NO_SIDE_EFFECTS;
}
```
効果: Connect-go が検知し、安全な GET リクエストも有効化する

### 4. 認証の統一
`auth.Interceptor` で検証済みの UserID をコンテキストへ自動注入し、各層で安全に活用
