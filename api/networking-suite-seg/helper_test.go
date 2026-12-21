// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

type dummySecuritySource struct{}

func (dummySecuritySource) BearerAuth(context.Context, v1.OperationName) (v1.BearerAuth, error) {
	return v1.BearerAuth{}, nil
}

func mocker(t *testing.T, v any, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if status >= http.StatusBadRequest {
			w.Header().Set("Content-Type", "application/problem+json")
		} else {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(status)
		if status == http.StatusNoContent || v == nil {
			return
		}
		b, err := json.Marshal(v)
		require.NoError(t, err)
		_, err = w.Write(b)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, statuses ...int) *v1.Client {
	status := http.StatusOK
	if len(statuses) > 0 {
		status = statuses[0]
	}

	server := httptest.NewServer(mocker(t, v, status))
	t.Cleanup(server.Close)

	client, err := theClient.DupWith(
		saclient.WithTestServer(server),
		saclient.WithoutRetry(),
	)
	require.NoError(t, err)

	ogenClient, err := seg.NewClientWithAPIRootURL(client, server.URL)
	require.NoError(t, err)
	return ogenClient
}

func IntegratedClient(t *testing.T) *v1.Client {
	t.Helper()
	testutil.PreCheckTestAcc(t)

	client, err := seg.NewClient(&theClient)
	require.NoError(t, err)
	return client
}

var fakeBadRequest = map[string]any{
	"title":  "bad request",
	"status": http.StatusBadRequest,
	"detail": "bad request",
	"code":   "NWSSEG-400-0001",
	"errors": []map[string]string{
		{"field": "name", "reason": "invalid"},
	},
}

var fakeNotFound = map[string]any{
	"title":  "not found",
	"status": http.StatusNotFound,
	"detail": "not found",
	"code":   "NWSSEG-404-0001",
	"errors": []any{},
}

func jsonify[T any](t *testing.T, v T) T {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	var result T
	require.NoError(t, json.Unmarshal(b, &result))
	return result
}
