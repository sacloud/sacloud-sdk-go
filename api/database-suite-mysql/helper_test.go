// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	db "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	serviceID    = "019a5566-7788-7999-8aaa-bbccddeeff00"
	operationID  = "019a5566-7788-7999-8aaa-bbccddeeff01"
	serviceSRN   = "srnv1:sakura-is1:sakura.database-suite.mysql.database-service:" + serviceID
	operationSRN = "srnv1:sakura-is1:sakura.database-suite.mysql.operation:" + operationID
	servicePath  = "/database-services/" + serviceID
)

var createdAt = v1.JstDateTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

var (
	fakeBadRequest = &v1.HTTPError{Serial: "test", ErrorCode: "bad_request", ErrorMsg: "invalid request"}
	fakeForbidden  = &v1.HTTPError{Serial: "test", ErrorCode: "forbidden", ErrorMsg: "access denied"}
	fakeNotFound   = &v1.HTTPError{Serial: "test", ErrorCode: "not_found", ErrorMsg: "resource not found"}
	fakeConflict   = &v1.HTTPError{Serial: "test", ErrorCode: "conflict", ErrorMsg: "invalid state"}
)

func IntegratedClient(t *testing.T) *v1.Client {
	t.Helper()
	testutil.PreCheckTestAcc(t)

	var base saclient.Client
	client, err := db.NewClient(&base)
	require.NoError(t, err)
	return client
}

func MockedClient(t *testing.T, method, uri string, req any, status int, response any) *v1.Client {
	t.Helper()
	body, err := json.Marshal(response)
	require.NoError(t, err)
	var request []byte
	if req != nil {
		request, err = json.Marshal(req)
		require.NoError(t, err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, method, r.Method)
		assert.Equal(t, uri, r.RequestURI)
		actual, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		if req == nil {
			assert.Empty(t, actual)
		} else {
			assert.JSONEq(t, string(request), string(actual))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, err = w.Write(body)
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	var base saclient.Client
	client, err := base.DupWith(saclient.WithTestServer(server), saclient.WithoutRetry())
	require.NoError(t, err)
	c, err := db.NewClientWithAPIRootURL(client, server.URL)
	require.NoError(t, err)
	return c
}

func assertAPIError(t *testing.T, err error, method string, status int, body *v1.HTTPError) {
	t.Helper()
	require.Error(t, err)
	assert.Equal(t, status, saclient.StatusCodeOf(err))
	assert.ErrorContains(t, err, method)
	assert.ErrorContains(t, err, string(body.ErrorCode)+": "+body.ErrorMsg)
	if status == http.StatusNotFound {
		assert.True(t, saclient.IsNotFoundError(err))
	}
}
