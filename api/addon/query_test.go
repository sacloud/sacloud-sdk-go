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
	"net/http"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/addon"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func queryOp(t *testing.T, v encodable, s ...int) QueryAPI {
	return NewQueryOp(newTestClient(t, v, s...))
}

func TestNewQueryOp(t *testing.T) {
	api := queryOp(t, nil, http.StatusAccepted)
	require.NotNil(t, api)
}

func TestQueryOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := queryOp(t, &MockListResourcesResponse)

		result, err := api.List(t.Context())
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Len(t, result, 1)
		require.Equal(t, &MockResourceGroupResource, &result[0])
	})
	t.Run("400", func(t *testing.T) {
		api := queryOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := queryOp(t, nil, http.StatusNotFound)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestQueryOp_Create(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		api := queryOp(t, &MockPostDeploymentResponse, http.StatusAccepted)

		result, err := api.Create(t.Context(), "japaneast")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockPostDeploymentResponse, result)
	})
	t.Run("400", func(t *testing.T) {
		api := queryOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Create(t.Context(), "japaneast")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Contains(t, err.Error(), `"errors"`)
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
}

func TestQueryOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := queryOp(t, &MockResourceResponse)

		result, err := api.Read(t.Context(), "test-rg")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockResourceResponse, result)
	})
	t.Run("400", func(t *testing.T) {
		api := queryOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Read(t.Context(), "invalid-location")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := queryOp(t, nil, http.StatusNotFound)

		result, err := api.Read(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.Nil(t, result)
	})
}

func TestQueryOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api := queryOp(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), "test-rg")
		require.NoError(t, err)
	})
	t.Run("400", func(t *testing.T) {
		api := queryOp(t, &MockErrorResponse, http.StatusBadRequest)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := queryOp(t, nil, http.StatusNotFound)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestQueryOp_Status(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := queryOp(t, &MockDeploymentStatus)

		result, err := api.Status(t.Context(), "test-rg", "test-deployment")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockDeploymentStatus, result)
	})
	t.Run("400", func(t *testing.T) {
		api := queryOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := queryOp(t, nil, http.StatusNotFound)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestQueryOp_Integrated(t *testing.T) {
	client := IntegratedClient(t)
	api := NewQueryOp(client)

	// Create
	result, err := api.Create(t.Context(), "japaneast")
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
