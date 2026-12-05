// Copyright 2025- The sacloud/monitoring-suite-api-go Authors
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

package monitoringsuite_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func newTestDashboardClient(t *testing.T, res any, status ...int) *v1.Client {
	return newTestClient(t, res, status...)
}

func TestDashboardOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedDashboardProjectList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.DashboardProject{TemplateDashboardProject},
		}
		client := newTestDashboardClient(t, expected)
		api := NewDashboardOp(client)
		ctx := t.Context()

		projects, err := api.List(ctx, nil, nil)
		require.NoError(t, err)
		require.NotNil(t, projects)
		require.Equal(t, 1, len(projects))
	})
}

func TestDashboardOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestDashboardClient(t, TemplateWrappedDashboardProject)
		api := NewDashboardOp(client)
		ctx := t.Context()

		res, err := api.Read(ctx, "12345")
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateWrappedDashboardProject.GetID(), res.GetID())
		require.Equal(t, TemplateWrappedDashboardProject.GetName(), res.GetName())
		require.Equal(t, TemplateWrappedDashboardProject.GetDescription(), res.GetDescription())
		require.Equal(t, TemplateWrappedDashboardProject.GetTags(), res.GetTags())
		require.Equal(t, TemplateWrappedDashboardProject.GetAccountID(), res.GetAccountID())
		require.Equal(t, TemplateWrappedDashboardProject.GetResourceID(), res.GetResourceID())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No DashboardProject matches the given query.")
		client := newTestDashboardClient(t, expected, http.StatusNotFound)
		api := NewDashboardOp(client)
		ctx := t.Context()

		project, err := api.Read(ctx, "99999")
		require.Nil(t, project)
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No DashboardProject matches the given query.")
	})
}

func TestDashboardOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		client := newTestDashboardClient(t, TemplateDashboardProject, http.StatusCreated)
		api := NewDashboardOp(client)
		ctx := t.Context()

		res, err := api.Create(ctx, DashboardProjectCreateParams{
			Name:        "Test Project",
			Description: new("This is a test project"),
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid request body.")
		client := newTestDashboardClient(t, expected, http.StatusBadRequest)
		api := NewDashboardOp(client)
		ctx := t.Context()

		project, err := api.Create(ctx, DashboardProjectCreateParams{})
		require.Nil(t, project)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body.")
	})
}

func TestDashboardOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestDashboardClient(t, TemplateWrappedDashboardProject)
		api := NewDashboardOp(client)
		ctx := t.Context()

		updateReq := DashboardProjectUpdateParams{
			Name:        new("Updated Project Name"),
			Description: new("Updated description"),
		}
		res, err := api.Update(ctx, "12345", updateReq)
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid update parameters.")
		client := newTestDashboardClient(t, expected, http.StatusBadRequest)
		api := NewDashboardOp(client)
		ctx := t.Context()

		updateReq := DashboardProjectUpdateParams{}
		project, err := api.Update(ctx, "0", updateReq)
		require.Nil(t, project)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters.")
	})
}

func TestDashboardOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestDashboardClient(t, nil, http.StatusNoContent)
		api := NewDashboardOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "12345")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid delete request.")
		client := newTestDashboardClient(t, expected, http.StatusBadRequest)
		api := NewDashboardOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "0")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid delete request.")
	})
}

func TestDashboardIntegrated(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)
	api := NewDashboardOp(client)
	ctx := t.Context()

	// Create
	created, err := api.Create(ctx, DashboardProjectCreateParams{
		Name:        testutil.RandomName("test-dashboard-project-", 16, testutil.CharSetAlphaNum),
		Description: new(testutil.Random(128, testutil.CharSetAlphaNum)),
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	did := fmt.Sprintf("%d", created.GetID())

	// Delete
	testutil.Cleanup(t, func(c context.Context) {
		err := api.Delete(c, did)
		require.NoError(t, err)
	})

	// Read
	read, err := api.Read(ctx, did)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, created.GetID(), read.GetID())
	require.Equal(t, created.GetName(), read.GetName())

	// List
	projects, err := api.List(ctx, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, projects)
	require.NotEmpty(t, projects)

	// Update
	newDesc := "updated integration test dashboard"
	updateReq := DashboardProjectUpdateParams{
		Description: new(newDesc),
	}
	updated, err := api.Update(ctx, did, updateReq)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, newDesc, updated.GetDescription().Or("failure"))
}
