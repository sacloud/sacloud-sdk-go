// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package nosql_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	nosql "github.com/sacloud/sacloud-sdk-go/api/nosql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/nosql/apis/v1"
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
		b, err := json.Marshal(v)
		require.NoError(t, err)

		_, err = w.Write(b)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, s ...int) (c *v1.Client) {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv), saclient.WithoutRetry())
	require.NoError(t, e)

	c, e = nosql.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)

	client, err := nosql.NewClient(&theClient)
	require.NoError(t, err)

	return client
}

var fakeBadRequest = map[string]any{
	"is_fatal":   true,
	"serial":     "3a5a51fdxxxxx5f6794e82cc8d00d3xx",
	"status":     "400 Bad Request",
	"error_code": "bad_request",
	"error_msg":  "bad request",
}

var fakeNotFound = map[string]any{
	"is_fatal":   true,
	"serial":     "3a5a51fdxxxxx5f6794e82cc8d00d3xx",
	"status":     "404 Not Found",
	"error_code": "not_found",
	"error_msg":  "not found",
}

// jsonify round-trips the value through JSON so that it can be compared with
// decoded responses (e.g. timestamps lose their monotonic clock reading).
func jsonify[T any](t *testing.T, v T) T {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	var expected T
	require.NoError(t, json.Unmarshal(b, &expected))
	return expected
}
