// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package seg_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-faster/jx"
	seg "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway"
	v1 "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

func mocker(t *testing.T, v any, s int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(s)
		if s == http.StatusNoContent {
			return
		}
		if v == nil {
			return
		}

		var b []byte
		if enc, ok := v.(interface{ Encode(*jx.Encoder) }); ok {
			// use the ogen-generated encoder so that fake values round-trip
			// through the generated decoder
			e := &jx.Encoder{}
			enc.Encode(e)
			b = e.Bytes()
		} else {
			var err error
			b, err = json.Marshal(v)
			require.NoError(t, err)
		}

		_, err := w.Write(b)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, s ...int) (c *v1.Client) {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(
		saclient.WithTestServer(sv),
		saclient.WithForceAutomaticAuthentication(),
	)
	require.NoError(t, e)

	c, e = seg.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)
	testutil.PreCheckEnvsFunc(
		"SAKURA_SEG_SWITCH_ID",
		"SAKURA_SEG_SERVER_IP",
		"SAKURA_SEG_NETMASK_LEN",
		"SAKURA_SEG_CR_ENDPOINTS",
		"SAKURA_SEG_MONITORING_ENDPOINTS",
		"SAKURA_SEG_DNS_PRIVATEZONE",
		"SAKURA_SEG_DNS_UPSTREAM_SERVER_1",
		"SAKURA_SEG_DNS_UPSTREAM_SERVER_2",
	)(t)

	client, err := seg.NewClient(&theClient)
	require.NoError(t, err)

	return client
}
