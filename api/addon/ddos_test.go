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
	v1 "github.com/sacloud/sacloud-sdk-go/api/addon/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func ddosOp(t *testing.T, v encodable, s ...int) DDoSAPI {
	return NewDDoSOp(newTestClient(t, v, s...))
}

func TestNewDDoSOp(t *testing.T) {
	api := ddosOp(t, nil, http.StatusAccepted)
	require.NotNil(t, api)
}

func TestDDoSOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := ddosOp(t, &MockListResourcesResponse)

		result, err := api.List(t.Context())
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Len(t, result, 1)
		require.Equal(t, &MockResourceGroupResource, &result[0])
	})
	t.Run("400", func(t *testing.T) {
		api := ddosOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := ddosOp(t, nil, http.StatusNotFound)

		result, err := api.List(t.Context())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestDDoSOp_Create(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		api := ddosOp(t, &MockPostDeploymentResponse, http.StatusAccepted)

		result, err := api.Create(t.Context(), DDoSCreateParams{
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
		api := ddosOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Create(t.Context(), DDoSCreateParams{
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

func TestDDoSOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := ddosOp(t, &MockResourceResponse)

		result, err := api.Read(t.Context(), "test-rg")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockResourceResponse, result)
	})
	t.Run("400", func(t *testing.T) {
		api := ddosOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Read(t.Context(), "invalid-location")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := ddosOp(t, nil, http.StatusNotFound)

		result, err := api.Read(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.Nil(t, result)
	})
}

func TestDDoSOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api := ddosOp(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), "test-rg")
		require.NoError(t, err)
	})
	t.Run("400", func(t *testing.T) {
		api := ddosOp(t, &MockErrorResponse, http.StatusBadRequest)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := ddosOp(t, nil, http.StatusNotFound)

		err := api.Delete(t.Context(), "nonexistent-rg")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestDDoSOp_Status(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := ddosOp(t, &MockDeploymentStatus)

		result, err := api.Status(t.Context(), "test-rg", "test-deployment")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, &MockDeploymentStatus, result)
	})
	t.Run("400", func(t *testing.T) {
		api := ddosOp(t, &MockErrorResponse, http.StatusBadRequest)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.False(t, saclient.IsNotFoundError(err))
	})
	t.Run("404", func(t *testing.T) {
		api := ddosOp(t, nil, http.StatusNotFound)

		result, err := api.Status(t.Context(), "test-rg", "nonexistent-deployment")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.Nil(t, result)
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestDDoSOp_Integrated(t *testing.T) {
	client := IntegratedClient(t)
	api := NewDDoSOp(client)

	// Create
	result, err := api.Create(t.Context(), DDoSCreateParams{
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
