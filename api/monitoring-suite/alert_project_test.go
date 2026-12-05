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
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestAlertProjectOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedAlertProjectList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.AlertProject{TemplateAlertProject},
		}
		client := newTestClient(t, expected)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		projects, err := api.List(ctx, nil, nil)
		require.NoError(t, err)
		require.NotNil(t, projects)
		require.Equal(t, 1, len(projects))

		project := projects[0]
		require.Equal(t, TemplateAlertProject.GetName(), project.GetName())
		require.Equal(t, TemplateAlertProject.GetDescription(), project.GetDescription())
		require.Equal(t, TemplateAlertProject.GetAccountID(), project.GetAccountID())
		require.Equal(t, TemplateAlertProject.GetResourceID(), project.GetResourceID())
		require.Equal(t, TemplateAlertProject.GetTags(), project.GetTags())
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		_, err := api.List(ctx, nil, nil)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestAlertProjectOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedAlertProject)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		actual, err := api.Read(ctx, "12345")
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateWrappedAlertProject.GetName(), actual.GetName())
		require.Equal(t, TemplateWrappedAlertProject.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateWrappedAlertProject.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateWrappedAlertProject.GetResourceID(), actual.GetResourceID())
		require.Equal(t, TemplateWrappedAlertProject.GetTags(), actual.GetTags())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No AlertProject matches the given query.")
		client := newTestClient(t, expected, http.StatusNotFound)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		_, err := api.Read(ctx, "12345")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No AlertProject matches the given query.")
	})
}

func TestAlertProjectOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		client := newTestClient(t, TemplateAlertProject, http.StatusCreated)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		createReq := AlertProjectCreateParams{
			Name: "created-alert-project",
		}
		actual, err := api.Create(ctx, createReq)
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateAlertProject.GetName(), actual.GetName())
		require.Equal(t, TemplateAlertProject.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateAlertProject.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateAlertProject.GetResourceID(), actual.GetResourceID())
		require.Equal(t, TemplateAlertProject.GetTags(), actual.GetTags())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid request body.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		createReq := AlertProjectCreateParams{
			Name: "",
		}
		actual, err := api.Create(ctx, createReq)
		require.Nil(t, actual)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body.")
	})
}

func TestAlertProjectOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedAlertProject)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		str := "Updated alert project"
		updateReq := AlertProjectUpdateParams{
			Name:        nil,
			Description: &str,
		}
		actual, err := api.Update(ctx, "54321", updateReq)
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateWrappedAlertProject.GetName(), actual.GetName())
		require.Equal(t, TemplateWrappedAlertProject.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateWrappedAlertProject.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateWrappedAlertProject.GetResourceID(), actual.GetResourceID())
		require.Equal(t, TemplateWrappedAlertProject.GetTags(), actual.GetTags())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid update parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		actual, err := api.Update(ctx, "0", AlertProjectUpdateParams{nil, nil})
		require.Nil(t, actual)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters.")
	})
}

func TestAlertProjectOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "54321")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid delete request.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewAlertProjectOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "0")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid delete request.")
	})
}

func TestAlertProjectOp_ListHistories(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedHistoryList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.History{TemplateHistory},
		}
		client := newTestClient(t, expected)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		params := AlertsProjectsHistoriesListParams{"0", nil, nil, nil, nil, nil}
		histories, err := api.ListHistories(ctx, params)
		require.NoError(t, err)
		require.NotNil(t, histories)
		require.Equal(t, 1, len(histories))
		require.Equal(t, TemplateHistory.GetUID(), histories[0].GetUID())
		require.Equal(t, TemplateHistory.GetProjectID(), histories[0].GetProjectID())
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		params := AlertsProjectsHistoriesListParams{"0", nil, nil, nil, nil, nil}
		_, err := api.ListHistories(ctx, params)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestAlertProjectOp_ReadHistory(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateHistory)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		history, err := api.ReadHistory(ctx, "12345", uuid.New())
		require.NoError(t, err)
		require.NotNil(t, history)
		require.Equal(t, TemplateHistory.GetUID(), history.GetUID())
		require.Equal(t, TemplateHistory.GetProjectID(), history.GetProjectID())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No History matches the given query.")
		client := newTestClient(t, expected, http.StatusNotFound)
		api := NewAlertProjectOp(client)
		ctx := t.Context()
		_, err := api.ReadHistory(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "No History matches the given query.")
	})
}

func TestAlertProjectIntegrated(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)

	api := NewAlertProjectOp(client)
	ctx := t.Context()
	tmp := WithAlertProject(t, client, ctx)
	aid := fmt.Sprintf("%d", tmp.GetID())

	read, err := api.Read(ctx, aid)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, tmp.GetID(), read.GetID())
	require.Equal(t, tmp.GetName(), read.GetName())
	require.Equal(t, tmp.GetDescription(), read.GetDescription())

	histories, err := api.ListHistories(ctx, AlertsProjectsHistoriesListParams{ProjectID: aid})
	require.NoError(t, err)
	require.NotNil(t, histories)

	updatedDesc := testutil.Random(256, testutil.CharSetAlphaNum)
	updated, err := api.Update(ctx, aid, AlertProjectUpdateParams{
		Description: &updatedDesc,
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, tmp.GetID(), updated.GetID())
	require.Equal(t, tmp.GetName(), updated.GetName())
	require.Equal(t, updatedDesc, updated.GetDescription().Or("failure"))

	projects, err := api.List(ctx, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, projects)
	require.GreaterOrEqual(t, len(projects), 1)
}
