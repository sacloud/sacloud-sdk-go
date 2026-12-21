// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

const (
	DefaultAPIRootURL = "https://secure.sakura.ad.jp/cloud/zone/is1a/api/database-suite/1.0/mysql"
	DefaultEndpoint   = "https://secure.sakura.ad.jp/cloud/zone/"
	DefaultZone       = "is1a"
	serviceKey        = "database_suite_mysql"
)

var UserAgent = fmt.Sprintf(
	"database-suite-mysql-api-go/%s (%s/%s; +https://github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql)",
	Version,
	runtime.GOOS,
	runtime.GOARCH,
)

type dummySecuritySource struct{}

func (dummySecuritySource) BasicAuth(context.Context, v1.OperationName) (v1.BasicAuth, error) {
	return v1.BasicAuth{}, nil
}

func NewClient(client saclient.ClientAPI) (*v1.Client, error) {
	cfg, err := client.EndpointConfig()
	if err != nil {
		return nil, NewError("NewClient", err)
	}

	apiUrl := DefaultAPIRootURL
	// 他のクライアントと挙動をあわせるため、エンドポイントの設定がある場合はそちらを最優先とする
	if ep, ok := cfg.Endpoints[serviceKey]; ok && ep != "" {
		apiUrl = ep
	} else if cfg.Zone != "" {
		const path = "api/database-suite/1.0/mysql"
		apiUrl = fmt.Sprintf("%s/%s/%s", strings.TrimSuffix(DefaultEndpoint, "/"), strings.TrimPrefix(strings.TrimSuffix(cfg.Zone, "/"), "/"), path)
	}
	return NewClientWithAPIRootURL(client, apiUrl)
}

func NewClientWithAPIRootURL(client saclient.ClientAPI, apiRootURL string) (*v1.Client, error) {
	if dupable, ok := client.(saclient.ClientOptionAPI); !ok {
		return nil, NewError("client does not implement saclient.ClientOptionAPI", nil)
	} else if augmented, err := dupable.DupWith(
		saclient.WithUserAgent(UserAgent),
		saclient.WithForceAutomaticAuthentication(),
	); err != nil {
		return nil, err
	} else {
		if err := augmented.Populate(); err != nil {
			return nil, NewError("failed to populate client", err)
		}
		return v1.NewClient(apiRootURL, dummySecuritySource{}, v1.WithClient(augmented))
	}
}
