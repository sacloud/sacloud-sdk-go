# sacloud-sdk-go/api/simple-ai

Go言語向けのさくらのクラウド シンプルAI APIライブラリ

## 概要

sacloud-sdk-go/api/simple-ai は、さくらのクラウド シンプルAI APIをGo言語から利用するためのライブラリです。

プランの参照、ワークスペースやAPIキーの管理ができます。

## 使い方

次の例では、プラン、ワークスペース、および各ワークスペースのAPIキーを一覧表示します。

```go
package main

import (
	"context"
	"fmt"

	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

func main() {
	var theClient saclient.Client
	ctx := context.Background()
	client, err := simpleai.NewClient(&theClient)
	if err != nil {
		panic(err)
	}

	plans, err := simpleai.NewPlanOp(client).List(ctx)
	if err != nil {
		panic(err)
	}
	for _, plan := range plans {
		fmt.Printf("Plan: %s (%s)\n", plan.Name, plan.ID)
	}

	workspaces, err := simpleai.NewWorkspaceOp(client).List(ctx)
	if err != nil {
		panic(err)
	}

	apikeyOp := simpleai.NewApikeyOp(client)
	for _, workspace := range workspaces {
		fmt.Printf("Workspace: %s (%s)\n", workspace.Name, workspace.ID)
		keys, err := apikeyOp.List(ctx, workspace.ID)
		if err != nil {
			panic(err)
		}
		for _, key := range keys {
			fmt.Printf("  API key: %s (%s)\n", key.Name, key.ID)
		}
	}
}
```

ワークスペースやAPIキーの作成・更新・削除の例は [workspace_test.go](./workspace_test.go) と [apikey_test.go](./apikey_test.go) を参照してください。

:warning:  v1.0に達するまでは互換性のない形で変更される可能性がありますのでご注意ください。

## License

Copyright (C) 2026- The sacloud/sacloud-sdk-go Authors.
This project is published under [Apache 2.0 License](LICENSE).
