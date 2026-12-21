# sacloud-sdk-go/api/database-suite-mysql

Go言語向けのさくらのクラウド データベーススイート for MySQL APIライブラリ

## 概要

sacloud-sdk-go/api/database-suite-mysql はさくらのクラウド データベーススイート for MySQL APIをGo言語から利用するためのAPIライブラリです。

## 使用例

以下の例では、プロジェクト内の DB サービスを一覧表示し、カタログから作成時に指定できる MySQL バージョンとインスタンスタイプを取得します。

```go
package main

import (
	"context"
	"fmt"

	dbsuite "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

func main() {
	var theClient saclient.Client
	ctx := context.Background()
	client, err := dbsuite.NewClient(&theClient)
	if err != nil {
		panic(err)
	}

	services, err := dbsuite.NewDatabaseServiceOp(client).List(ctx)
	if err != nil {
		panic(err)
	}
	for _, service := range services {
		fmt.Printf("DB: %s (%s) %s\n", service.Name, service.State, service.ServiceSrn)
	}

	catalog := dbsuite.NewCatalogOp(client)
	entries, err := catalog.ListDbVersions(ctx)
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		for _, version := range entry.Versions {
			fmt.Println("MySQL:", version.Version)
		}
	}

	types, err := catalog.ListInstanceTypes(ctx)
	if err != nil {
		panic(err)
	}
	for _, item := range types {
		if item.Status == "available" {
			fmt.Println("Instance type:", item.InstanceType)
		}
	}

	// operation, notification, announcement APIs are also supported
}
```

DB サービスの作成・起動・停止・削除・パスワード変更は非同期で実行されます。処理状況を確認するには、レスポンスの `OperationSrn` を `srn.Parse(string(res.OperationSrn))` で `srn.SRN` に変換し、`dbsuite.NewOperationOp(client).Read(ctx, operationSRN)` に渡してください。

:warning:  v1.0に達するまでは互換性のない形で変更される可能性がありますのでご注意ください。

## License

Copyright (C) 2026- The sacloud/sacloud-sdk-go authors.
`sacloud/sacloud-sdk-go` Copyright (C) 2026- The sacloud/sacloud-sdk-go authors.
This project is published under [Apache 2.0 License](LICENSE).
