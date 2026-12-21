// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

const (
	DefaultAPIRootURL = "https://secure.sakura.ad.jp/cloud/zone/is1a/api/networking-suite/1.0/"
	DefaultEndpoint   = "https://secure.sakura.ad.jp/cloud/zone/"
	DefaultZone       = "is1a"
	serviceKey        = "networking_suite_seg"
	Version           = "0.1.0"
)

var UserAgent = fmt.Sprintf(
	"networking-suite-seg-api-go/%s (%s/%s; +https://github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg)",
	Version, runtime.GOOS, runtime.GOARCH,
)

type dummySecuritySource struct{}

func (dummySecuritySource) BearerAuth(context.Context, v1.OperationName) (v1.BearerAuth, error) {
	return v1.BearerAuth{}, nil
}

func NewClient(client saclient.ClientAPI) (*v1.Client, error) {
	cfg, err := client.EndpointConfig()
	if err != nil {
		return nil, NewError("NewClient", err)
	}

	apiURL := DefaultAPIRootURL
	if ep := cfg.Endpoints[serviceKey]; ep != "" {
		apiURL = ep
	} else if cfg.Zone != "" {
		zone := strings.Trim(cfg.Zone, "/")
		apiURL = fmt.Sprintf("%s/%s/api/networking-suite/1.0/", strings.TrimSuffix(DefaultEndpoint, "/"), zone)
	}
	return NewClientWithAPIRootURL(client, apiURL)
}

func NewClientWithAPIRootURL(client saclient.ClientAPI, apiRootURL string) (*v1.Client, error) {
	dupable, ok := client.(saclient.ClientOptionAPI)
	if !ok {
		return nil, NewError("client does not implement saclient.ClientOptionAPI", nil)
	}
	augmented, err := dupable.DupWith(
		saclient.WithUserAgent(UserAgent),
		saclient.WithForceAutomaticAuthentication(),
	)
	if err != nil {
		return nil, NewError("failed to configure client", err)
	}
	if err := augmented.Populate(); err != nil {
		return nil, NewError("failed to populate client", err)
	}
	return v1.NewClient(apiRootURL, dummySecuritySource{}, v1.WithClient(augmented))
}
