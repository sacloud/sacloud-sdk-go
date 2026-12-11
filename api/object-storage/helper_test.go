// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package objectstorage_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	objectstorage "github.com/sacloud/sacloud-sdk-go/api/object-storage"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

// theClient is declared in acceptance_test.go.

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

func MockedClients(t *testing.T, v any, s ...int) (fed *objectstorage.FedClient, site *objectstorage.SiteClient) {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv), saclient.WithoutRetry())
	require.NoError(t, e)

	fed, e = objectstorage.NewFedClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	site, e = objectstorage.NewSiteClientWithAPIRootURL(sa, sv.URL, fakeSiteID())
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedClients(t *testing.T) (*objectstorage.FedClient, *objectstorage.SiteClient) {
	testutil.PreCheckTestAcc(t)

	fed, err := objectstorage.NewFedClient(&theClient)
	require.NoError(t, err)

	site, err := objectstorage.NewSiteClient(&theClient, fakeSiteID())
	require.NoError(t, err)

	return fed, site
}

var fakeBadRequest = map[string]any{
	"error": map[string]any{
		"code":     400,
		"message":  "bad request",
		"trace_id": "01234567-89ab-cdef-0123-456789abcdef",
		"errors":   []any{},
	},
}

func fakeSiteID() string {
	return "isk01"
}

func fakeBucketName() string {
	return "test-bucket"
}

func fakeKeyID() string {
	return "123456789012"
}

func fakePermissionID() string {
	return "123456789012"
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
