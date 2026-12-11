// Copyright 2025- The sacloud/cloudhsm-api-go Authors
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

package cloudhsm_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/cloudhsm"
	v1 "github.com/sacloud/sacloud-sdk-go/api/cloudhsm/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func cloudHSMOp(t *testing.T, resp any, status ...int) CloudHSMAPI {
	return NewCloudHSMOp(newTestClient(t, resp, status...))
}

func TestCloudHSMOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedCloudHSMList{
			Count:     1,
			From:      0,
			Total:     1,
			CloudHSMs: []v1.CloudHSM{TemplateCloudHSM},
		}
		api := cloudHSMOp(t, expected)

		cloudhsms, err := api.List(t.Context(), nil, nil)
		require.NoError(t, err)
		require.NotNil(t, cloudhsms)
		require.Len(t, cloudhsms, 1)
	})
}

func TestCloudHSMOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := cloudHSMOp(t, TemplateWrappedCloudHSM)

		res, err := api.Read(t.Context(), "12345")
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedCloudHSM.GetCloudHSM(), *res)
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse("No CloudHSM matches the given query.")
		api := cloudHSMOp(t, expected, http.StatusNotFound)

		cloudhsm, err := api.Read(t.Context(), "99999")
		require.Nil(t, cloudhsm)
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No CloudHSM matches the given query")
	})
}

func TestCloudHSMOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		api := cloudHSMOp(t, TemplateWrappedCreateCloudHSM, http.StatusCreated)

		res, err := api.Create(t.Context(), CloudHSMCreateParams{
			Name:        "Test HSM",
			Description: new("This is a test HSM"),
			Tags: []string{
				"tag1",
				"tag2",
			},
			IPv4NetworkAddress: "192.168.100.0",
			IPv4PrefixLength:   24,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedCreateCloudHSM.GetCloudHSM(), *res)
	})

	t.Run("422", func(t *testing.T) {
		expected := newErrorResponse("Invalid request body.")
		api := cloudHSMOp(t, expected, http.StatusUnprocessableEntity)

		cloudhsm, err := api.Create(t.Context(), CloudHSMCreateParams{
			Name:               "test HSM",
			IPv4NetworkAddress: "192.168.100.0",
		})
		require.Nil(t, cloudhsm)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body")
	})
}

func TestCloudHSMOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := cloudHSMOp(t, TemplateWrappedCloudHSM)

		res, err := api.Update(t.Context(), "12345", CloudHSMUpdateParams{
			Description: new("Updated Description"),
			Name:        "Updated Name",
			Tags: []string{
				"tag1",
				"tag2",
			},
			IPv4NetworkAddress: "192.168.100.0",
			IPv4PrefixLength:   24,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedCloudHSM.GetCloudHSM(), *res)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Invalid update parameters.")
		api := cloudHSMOp(t, expected, http.StatusUnprocessableEntity)

		cloudhsm, err := api.Update(t.Context(), "0", CloudHSMUpdateParams{
			Name:               "test HSM",
			IPv4NetworkAddress: "192.168.100.0",
		})
		require.Nil(t, cloudhsm)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters")
	})
}

func TestCloudHSMOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api := cloudHSMOp(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), "12345")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Not found")
		api := cloudHSMOp(t, expected, http.StatusNotFound)

		err := api.Delete(t.Context(), "0")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Not found")
	})
}

//nolint:gosec // no security issue here
func TestCloudHSMIntegrated(t *testing.T) {
	client := newIntegratedClient(t)
	api := NewCloudHSMOp(client)
	ctx := t.Context()

	// Create
	created, err := api.Create(ctx, CloudHSMCreateParams{
		Name:        testutil.RandomName("test-cloudhsm-", 16, testutil.CharSetAlphaNum),
		Description: new(testutil.Random(128, testutil.CharSetAlphaNum)),
		// This IP address is arbitrary, but recommended to be in the private range.
		IPv4NetworkAddress: fmt.Sprintf("172.%d.%d.0", rand.Uint32N(31), rand.Uint32N(255)),
		IPv4PrefixLength:   28,
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	id, ok := created.GetID().Get()
	require.True(t, ok)

	// Delete
	testutil.Cleanup(t, func(ctx context.Context) {
		err := api.Delete(ctx, id)
		require.NoError(t, err)
	})

	// Read
	read, err := api.Read(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, id, read.GetID())
	require.Equal(t, created.GetName(), read.GetName())

	// List
	cloudhsms, err := api.List(ctx, new(10), new(0))
	require.NoError(t, err)
	require.NotNil(t, cloudhsms)
	require.NotEmpty(t, cloudhsms)

	// Update
	newDesc := "updated integration test CloudHSM"
	updateReq := CloudHSMUpdateParams{
		Description:        new(newDesc),
		Name:               read.GetName(),
		IPv4NetworkAddress: read.IPv4NetworkAddress,
		IPv4PrefixLength:   read.IPv4PrefixLength,
	}
	updated, err := api.Update(ctx, id, updateReq)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, newDesc, updated.GetDescription())
}
