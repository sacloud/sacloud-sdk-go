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
	"net/http"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/cloudhsm"
	v1 "github.com/sacloud/sacloud-sdk-go/api/cloudhsm/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func licenseOp(t *testing.T, resp any, status ...int) LicenseAPI {
	return NewLicenseOp(newTestClient(t, resp, status...))
}

func TestLicenseOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedCloudHSMSoftwareLicenseList{
			Count:    1,
			From:     0,
			Total:    1,
			Licenses: []v1.CloudHSMSoftwareLicense{TemplateLicense},
		}
		api := licenseOp(t, expected)

		licenses, err := api.List(t.Context(), nil, nil)
		require.NoError(t, err)
		require.NotNil(t, licenses)
		require.Len(t, licenses, 1)
	})
}

func TestLicenseOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := licenseOp(t, TemplateWrappedLicense)

		res, err := api.Read(t.Context(), "12345")
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedLicense.GetLicense(), *res)
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse("No License matches the given query.")
		api := licenseOp(t, expected, http.StatusNotFound)

		license, err := api.Read(t.Context(), "99999")
		require.Nil(t, license)
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No License matches the given query")
	})
}

func TestLicenseOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		api := licenseOp(t, TemplateWrappedCreateLicense, http.StatusCreated)

		res, err := api.Create(t.Context(), CloudHSMSoftwareLicenseCreateParams{
			Name:        "Test License",
			Description: new("This is a test license"),
			Tags: []string{
				"tag1",
				"tag2",
			},
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedCreateLicense.GetLicense(), *res)
	})

	t.Run("422", func(t *testing.T) {
		expected := newErrorResponse("Invalid request body.")
		api := licenseOp(t, expected, http.StatusUnprocessableEntity)

		license, err := api.Create(t.Context(), CloudHSMSoftwareLicenseCreateParams{
			Name: "test license",
		})
		require.Nil(t, license)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body")
	})
}

func TestLicenseOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api := licenseOp(t, TemplateWrappedLicense)

		res, err := api.Update(t.Context(), "12345", CloudHSMSoftwareLicenseUpdateParams{
			Description: new("Updated Description"),
			Name:        "Updated Name",
			Tags: []string{
				"tag1",
				"tag2",
			},
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedLicense.GetLicense(), *res)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Invalid update parameters.")
		api := licenseOp(t, expected, http.StatusUnprocessableEntity)

		license, err := api.Update(t.Context(), "0", CloudHSMSoftwareLicenseUpdateParams{
			Name: "test license",
		})
		require.Nil(t, license)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters")
	})
}

func TestLicenseOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api := licenseOp(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), "12345")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Not found")
		api := licenseOp(t, expected, http.StatusNotFound)

		err := api.Delete(t.Context(), "0")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Not found")
	})
}

func TestLicenseIntegrated(t *testing.T) {
	client := newIntegratedClient(t)
	api := NewLicenseOp(client)
	ctx := t.Context()

	// Create
	created, err := api.Create(ctx, CloudHSMSoftwareLicenseCreateParams{
		Name:        testutil.RandomName("test-license-", 16, testutil.CharSetAlphaNum),
		Description: new(testutil.Random(128, testutil.CharSetAlphaNum)),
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
	require.Equal(t, created.GetID(), read.GetID())
	require.Equal(t, created.GetName(), read.GetName())

	// List
	licenses, err := api.List(ctx, new(10), new(0))
	require.NoError(t, err)
	require.NotNil(t, licenses)
	require.NotEmpty(t, licenses)

	// Update
	newDesc := "updated integration test License"
	updateReq := CloudHSMSoftwareLicenseUpdateParams{
		Description: &newDesc,
		Name:        read.GetName(),
	}
	updated, err := api.Update(ctx, id, updateReq)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, newDesc, updated.GetDescription())
}
