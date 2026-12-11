// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package apigw_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	apigw "github.com/sacloud/sacloud-sdk-go/api/apigw"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apigw/apis/v1"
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

func MockedClient(t *testing.T, v any, s ...int) *v1.Client {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, err := theClient.DupWith(saclient.WithTestServer(sv), saclient.WithoutRetry())
	require.NoError(t, err)

	c, err := apigw.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, err)

	require.NoError(t, sa.Populate())

	return c
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)
	testutil.PreCheckEnvsFunc(
		"SAKURA_TEST_DOMAIN",
		"SAKURA_TEST_HOST",
	)(t)

	client, err := apigw.NewClient(&theClient)
	require.NoError(t, err)

	return client
}

func fakeBadRequest() map[string]any {
	return map[string]any{
		"message": "bad request",
	}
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
