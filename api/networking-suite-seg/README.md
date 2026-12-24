# sacloud-sdk-go/api/networking-suite-seg

Go言語向けのさくらのクラウド ネットワークスイートのサービスエンドポイントゲートウェイ APIライブラリ

## 概要

sacloud-sdk-go/api/networking-suite-seg はさくらのクラウド ネットワークスイートのサービスエンドポイントゲートウェイ API クライアントです。スイッチ向けサービスエンドポイントゲートウェイとは異なります。

## 使用例

以下の例では、既存のサブネットグループにゲートウェイを作成し、返された SRN を使って詳細を取得します。他にも作成したゲートウェイを利用してサービスルート、サブネットアソシエーションを作成できます。

```go
package main

import (
	"context"
	"fmt"
	"log"

	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

func main() {
	ctx := context.Background()
	var c saclient.Client
	client, err := seg.NewClient(&c)
	if err != nil {
		log.Fatal(err)
	}

	gateways := seg.NewGatewayOp(client)
	created, err := gateways.Create(ctx, v1.CreateGateway{
		Name:             "example-gateway",
		Region:           v1.RegionRef{Code: "is1"},
		SubnetGroup:      v1.SakuraResourceNameRef{Srn: "srnv1:sakura-is1:sakura.networking-suite.subnet-group:1234567890"},
		GatewayClassName: v1.GatewayClassGATEWAYCLASSSEGPRIVATEACCESSP2P,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Created gateway:", created.Srn)

	id, err := srn.Parse(created.Srn)
	if err != nil {
		log.Fatal(err)
	}
	gateway, err := gateways.Read(ctx, id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Gateway:", gateway.Name, gateway.Region.Code, gateway.Status)

	params := v1.ListGatewaysParams{Limit: v1.NewOptInt32(20)}
	for {
		page, err := gateways.List(ctx, params)
		if err != nil {
			log.Fatal(err)
		}
		for _, item := range page.Items {
			fmt.Println(item.Name, item.Status, item.Srn)
		}
		if page.NextCursor.Value == "" {
			break
		}
		params.Cursor = page.NextCursor
	}

    // ServiceRoute, SubnetAssociation APIs are also supported
}
```

List APIで次のページを取得するには、レスポンスの `NextCursor` をリクエストの `Cursor` に指定します。

:warning:  v1.0に達するまでは互換性のない形で変更される可能性がありますのでご注意ください。

## License

Copyright (C) 2026- The sacloud/sacloud-sdk-go authors.
`sacloud/sacloud-sdk-go` Copyright (C) 2026- The sacloud/sacloud-sdk-go authors.
This project is published under [Apache 2.0 License](LICENSE).
