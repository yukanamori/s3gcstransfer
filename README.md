# s3-gcs-transfer

Google Cloud Storage (GCS) と Amazon S3 間でのバイダイレクショナルなオブジェクト転送をサポートする Go ライブラリです。AWS Secrets Manager に保存した GCP サービスアカウントキーを利用して GCS クライアントを初期化し、安全なクロスクラウド転送を実現します。

## 特徴

- AWS Secrets Manager に登録したサービスアカウントキーから GCS クライアントを自動生成
- GCS バケット配下のオブジェクト一覧取得（サブフォルダまで再帰）
- GCS ↔ S3 転送処理をワンメソッドで提供
- Secrets Manager / S3 / GCS を差し替え可能なインターフェースでテスト容易性を確保
- 実サービス／モックの両方に対する実行サンプルを同梱

## 前提条件

- AWS アカウントと IAM 認証情報（Secrets Manager と S3 へアクセス可能であること）
- GCP プロジェクトとサービスアカウント（Storage Object 管理権限付与済み）
- Secrets Manager 上にサービスアカウントキー(JSON)を格納済みであること
- Go 1.21+（`go.mod` に準拠）

## インストール

```bash
go get github.com/yukanamori/s3gcstransfer
```

プロジェクトをチェックアウトした場合は依存関係を取得してください。

```bash
go mod tidy
```

## 使い方

### ライブラリの初期化

AWS Secrets Manager 上のシークレット ID と AWS リージョンを指定すると、内部で Secrets Manager / S3 / GCS クライアントを初期化します。

```go
ctx := context.Background()

client, err := s3gcstransfer.New(ctx, s3gcstransfer.Config{
	GCPServiceAccountSecretName: "your/secret/id",
	AWSRegion:                   "ap-northeast-1",
})
if err != nil {
	log.Fatal(err)
}
defer client.Close()
```

`GCPServiceAccountSecretName` には AWS Secrets Manager 上に保存した GCP サービスアカウントキーのシークレット ID を指定します。`AWSRegion` は Secrets Manager/S3 のデフォルトリージョンです。

### 主な API

```go
// GCS のオブジェクト一覧
objects, err := client.ListGCSBucket(ctx, "your-gcs-bucket", "prefix/")
if err != nil {
	log.Fatal(err)
}
for _, obj := range objects {
	fmt.Println(obj.Name, obj.Size)
}

// S3 → GCS 転送
err = client.TransferS3ObjectToGCS(
	ctx,
	"source-s3-bucket",
	"path/to/object.txt",
	"destination-gcs-bucket",
	"copy/object.txt",
)
if err != nil {
	log.Fatal(err)
}

// GCS → S3 転送
err = client.TransferGCSObjectToS3(
	ctx,
	"source-gcs-bucket",
	"path/to/object.txt",
	"destination-s3-bucket",
	"copied/object.txt",
)
if err != nil {
	log.Fatal(err)
}
```

## サンプル

- `examples/basic/main.go`: Secrets Manager / S3 / GCS を実際に利用するラウンドトリップサンプル
- `examples/mock/main.go`: 外部サービスを呼ばずに挙動を確認できるモック利用サンプル

### 実サービスを利用したサンプル

`examples/basic/main.go` の定数（シークレット ID / バケット名など）を実環境に合わせて修正したうえで実行します。

```bash
go run ./examples/basic
```

このサンプルは以下を行います。

1. 指定した GCS バケットからオブジェクト一覧を取得し、先頭の 1 件を選択する
2. 選択したオブジェクトを S3 バケットへ転送する
3. 転送した S3 オブジェクトを別名で GCS バケットにアップロードする

### ローカル環境でのモック利用

外部サービスへ接続せずに挙動を確認したい場合は `examples/mock/main.go` を参照してください。Secrets Manager・S3・GCS の各実装をモックに差し替えた例を示しています。

```bash
go run ./examples/mock
```

## 開発

ライブラリを変更した場合は `go test ./...` を実行してモックを用いたユニットテストを確認してください。`examples/` ディレクトリは実行例のためテストは含まれていません。

## ライセンス

このプロジェクトは MIT License の下で配布されています。詳細は `LICENSE` を参照してください。
