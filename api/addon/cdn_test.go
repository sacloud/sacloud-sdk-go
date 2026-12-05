// Copyright 2025- The sacloud/addon-api-go Authors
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

package addon_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/addon"
	v1 "github.com/sacloud/sacloud-sdk-go/api/addon/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func cdnOp(t *testing.T, v encodable, s ...int) CDNAPI {
	return NewCDNOp(newTestClient(t, v, s...))
}

func TestNewCDNOp(t *testing.T) {
	api := cdnOp(t, nil, http.StatusAccepted)
	require.NotNil(t, api)
}

func TestCDNOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := cdnOp(t, &MockListResourcesResponse)

		result, err := api.List(t.Context())
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Len(t, result, 1)
		require.Equal(t, &MockResourceGroupResource, &result[0])
	})
	t.Run("400", func(t *testing.T) {
		api := cdnOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := cdnOp(t, nil, http.StatusNotFound)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestCDNOp_Create(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		api := cdnOp(t, &MockPostDeploymentResponse, http.StatusAccepted)

		result, err := api.Create(t.Context(), CDNCreateParams{
			Location:     "japaneast",
			PricingLevel: v1.PricingLevel1,
			Patterns:     []string{"/*"},
			Origin:       MockFrontDoorOrigin,
		})
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockPostDeploymentResponse, result)
	})
	t.Run("400", func(t *testing.T) {
		api := cdnOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Create(t.Context(), CDNCreateParams{
			Location:     "japaneast",
			PricingLevel: v1.PricingLevel1,
			Patterns:     []string{"/*"},
			Origin:       MockFrontDoorOrigin,
		})
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Contains(t, err.Error(), `"errors"`)
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
}

func TestCDNOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := cdnOp(t, &MockResourceResponse)

		result, err := api.Read(t.Context(), "test-rg")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockResourceResponse, result)
	})
	t.Run("400", func(t *testing.T) {
		api := cdnOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Read(t.Context(), "invalid-location")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := cdnOp(t, nil, http.StatusNotFound)

		result, err := api.Read(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.Nil(t, result)
	})
}

func TestCDNOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api := cdnOp(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), "test-rg")
		require.NoError(t, err)
	})
	t.Run("400", func(t *testing.T) {
		api := cdnOp(t, &MockErrorResponse, http.StatusBadRequest)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := cdnOp(t, nil, http.StatusNotFound)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestCDNOp_Purge(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		notFound   bool
		errMessage string
	}{
		{name: "accepted", status: http.StatusAccepted, body: `{"resourceGroupName":"test-rg"}`},
		{name: "bad request", status: http.StatusBadRequest, body: `{"errors":[{"code":"Invalid","message":"Bad request"}]}`, errMessage: "Bad request"},
		{name: "not found", status: http.StatusNotFound, notFound: true},
		{name: "unexpected status", status: http.StatusInternalServerError, errMessage: "500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type request struct {
				method, path, body string
				err                error
			}
			requests := make(chan request, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				requests <- request{r.Method, r.URL.Path, string(body), err}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			client, err := v1.NewClient(server.URL)
			require.NoError(t, err)

			result, err := NewCDNOp(client).Purge(t.Context(), "test-rg", CDNPurgeParams{
				Location:     "japaneast",
				ContentPaths: []string{"/images/*", "/index.html"},
			})
			if tt.status == http.StatusAccepted {
				require.NoError(t, err)
				require.NotNil(t, result)
				name, ok := result.ResourceGroupName.Get()
				require.True(t, ok)
				require.Equal(t, "test-rg", name)
			} else {
				require.Error(t, err)
				require.Equal(t, http.StatusAccepted, saclient.StatusCodeOf(err))
				require.Nil(t, result)
				require.Equal(t, tt.notFound, saclient.IsNotFoundError(err))
				if tt.errMessage != "" {
					require.ErrorContains(t, err, tt.errMessage)
				}
			}
			req := <-requests
			require.NoError(t, req.err)
			require.Equal(t, http.MethodPost, req.method)
			require.Equal(t, "/cdn/test-rg/purge", req.path)
			require.JSONEq(t, `{"location":"japaneast","contentPaths":["/images/*","/index.html"]}`, req.body)
		})
	}
	t.Run("invalid request", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("invalid request was sent")
		}))
		defer server.Close()
		client, err := v1.NewClient(server.URL)
		require.NoError(t, err)
		api := NewCDNOp(client)

		for _, params := range []CDNPurgeParams{
			{Location: "invalid", ContentPaths: []string{"/*"}},
			{Location: "japaneast", ContentPaths: nil},
		} {
			result, err := api.Purge(t.Context(), "test-rg", params)
			require.ErrorContains(t, err, "CDN.Purge")
			require.Nil(t, result)
		}
	})
}

func TestCDNOp_Status(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := cdnOp(t, &MockDeploymentStatus)

		result, err := api.Status(t.Context(), "test-rg", "test-deployment")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockDeploymentStatus, result)
	})
	t.Run("400", func(t *testing.T) {
		api := cdnOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := cdnOp(t, nil, http.StatusNotFound)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestCDNOp_Integrated(t *testing.T) {
	client := IntegratedClient(t)
	api := NewCDNOp(client)

	// Create
	result, err := api.Create(t.Context(), CDNCreateParams{
		Location:     "japaneast",
		PricingLevel: v1.PricingLevel1,
		Patterns:     []string{"/*"},
		Origin: v1.FrontDoorOrigin{
			HostName:   "azure.com",
			HostHeader: "azure.microsoft.com",
		},
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	rg, ok := result.ResourceGroupName.Get()
	require.True(t, ok)
	require.NotEmpty(t, rg)

	dn, ok := result.DeploymentName.Get()
	require.True(t, ok)
	require.NotEmpty(t, dn)

	testutil.Cleanup(t, func(ctx context.Context) {
		// Delete
		err := api.Delete(ctx, rg)
		require.NoError(t, err)
	})

	// List
	list, err := api.List(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, list)

	// Status
	status, err := api.Status(t.Context(), rg, dn)
	require.NoError(t, err)
	require.NotNil(t, status)

	// Read
	// このレスポンスはタイミング依存
	// プロビジョニングが完了していたりしていなかったりする
	read, err := api.Read(t.Context(), rg)
	if saclient.IsNotFoundError(err) {
		require.Nil(t, read)
	} else {
		require.NoError(t, err)
		require.NotNil(t, read)
	}
}
