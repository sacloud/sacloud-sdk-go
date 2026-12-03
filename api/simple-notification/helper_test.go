// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simplenotification_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-faster/jx"
	simplenotification "github.com/sacloud/sacloud-sdk-go/api/simple-notification"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-notification/apis/v1"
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

	c, e = simplenotification.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)
	testutil.PreCheckEnvsFunc(
		"SAKURA_DESTINATION_TEST_ID",
		"SAKURA_DESTINATION_TEST_MAILADDRESS",
		"SAKURA_ROUTING_TEST_LABEL",
		"SAKURA_ROUTING_TEST_LABELVAL",
		"SAKURA_ROUTING_TEST_SOURCEID",
		"SAKURA_ROUTING_TEST_TARGETGROUPID",
	)(t)

	client, err := simplenotification.NewClient(&theClient)
	require.NoError(t, err)

	return client
}

var fakeBadRequest = map[string]any{
	"is_fatal":   true,
	"status":     "400 Bad Request",
	"error_code": "bad_request",
	"error_msg":  "bad request",
}

var utcnow = time.Now().UTC().Truncate(time.Second)
var nilIcon = v1.NewNilCommonServiceItemIcon(v1.CommonServiceItemIcon{})
