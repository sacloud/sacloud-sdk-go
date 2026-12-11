// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package dedicatedstorage_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	dedicatedstorage "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage"
	v1 "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage/apis/v1"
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

	c, e = dedicatedstorage.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

var fakeBadRequest = map[string]any{
	"is_fatal":  true,
	"status":    "400 Bad Request",
	"error_msg": "bad request",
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
