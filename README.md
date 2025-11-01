# s3-gcs-transfer

Google Cloud Storage と Amazon S3 間のファイル転送・取得を行う Go ライブラリです。AWS Secrets Manager から取得したサービスアカウントキーを利用して GCS クライアントを初期化し、以下の機能を提供します。

- GCS バケット配下のオブジェクト一覧取得（サブフォルダ再帰）
- GCS オブジェクトのダウンロード（ローカル書き込み / S3 転送）
- S3 から GCS へのオブジェクト転送
- GCS から S3 へのオブジェクト転送
- ローカル環境向けのモック実装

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

### GCS のオブジェクト一覧

```go
objects, err := client.ListGCSBucket(ctx, "your-gcs-bucket", "prefix/")
if err != nil {
	log.Fatal(err)
}
for _, obj := range objects {
	fmt.Println(obj.Name, obj.Size)
}
```

### S3 → GCS 転送

```go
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
```

### GCS → S3 転送

```go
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

### 実サービスを利用したサンプル

実際の Secrets Manager / S3 / GCS を利用したサンプルは `examples/basic/main.go` を参照してください。ファイル冒頭の定数（シークレット ID / バケット名など）を実環境に合わせて修正したうえで実行します。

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

## ライセンス

このプロジェクトは MIT License の下で配布されています。詳細は `LICENSE` を参照してください。
