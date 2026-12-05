// Copyright 2025- The sacloud/workflows-api-go Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package workflows_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sacloud/sacloud-sdk-go/api/workflows"
	v1 "github.com/sacloud/sacloud-sdk-go/api/workflows/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

func mocker(t *testing.T, v any, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusNoContent || v == nil {
			return
		}

		body, err := json.Marshal(v)
		require.NoError(t, err)
		_, err = w.Write(body)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, status ...int) *v1.Client {
	if len(status) == 0 {
		status = []int{http.StatusOK}
	}

	server := httptest.NewServer(mocker(t, v, status[0]))
	t.Cleanup(server.Close)

	client, err := theClient.DupWith(saclient.WithTestServer(server), saclient.WithoutRetry())
	require.NoError(t, err)

	apiClient, err := workflows.NewClientWithAPIRootURL(client, server.URL)
	require.NoError(t, err)
	require.NoError(t, client.Populate())

	return apiClient
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)

	client, err := workflows.NewClient(&theClient)
	require.NoError(t, err)

	return client
}

var fakeBadRequest = map[string]any{
	"is_ok":   false,
	"Message": "bad request",
}

func assertBadRequest(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
	assert.ErrorContains(t, err, "bad request")
}

func jsonify[T any](t *testing.T, value T) T {
	t.Helper()
	body, err := json.Marshal(value)
	require.NoError(t, err)

	var expected T
	require.NoError(t, json.Unmarshal(body, &expected))
	return expected
}

var localnow = time.Now().Local().Truncate(time.Second)
