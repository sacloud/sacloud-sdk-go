// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"context"
	"fmt"
	"runtime"

	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

const (
	DefaultAPIRootURL = "https://secure.sakura.ad.jp/cloud/zone/is1a/api/simpleai/1.0"
	ServiceKey        = "simple_ai"
)

var UserAgent = fmt.Sprintf(
	"simple-ai-api-go/%s (%s/%s; +https://github.com/sacloud/sacloud-sdk-go/api/simple-ai)",
	Version,
	runtime.GOOS,
	runtime.GOARCH,
)

type dummySecuritySource struct{}

func (dummySecuritySource) SakuraCloudApiKey(context.Context, v1.OperationName) (v1.SakuraCloudApiKey, error) {
	return v1.SakuraCloudApiKey{}, nil
}

func NewClient(client saclient.ClientAPI) (*v1.Client, error) {
	cfg, err := client.EndpointConfig()
	if err != nil {
		return nil, NewError("NewClient", err)
	}

	endpoint := DefaultAPIRootURL
	if ep, ok := cfg.Endpoints[ServiceKey]; ok && ep != "" {
		endpoint = ep
	}
	return NewClientWithAPIRootURL(client, endpoint)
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
