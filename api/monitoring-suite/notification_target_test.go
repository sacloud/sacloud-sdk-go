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
	"net/url"
	"testing"

	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestNotificationTargetService_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedNotificationTargetList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.NotificationTarget{TemplateNotificationTarget},
		}
		client := newTestClient(t, expected)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()
		params := NotificationTargetsListParams{
			Count: new(20),
			From:  new(0),
		}
		targets, err := api.List(ctx, "12345", params)
		require.NoError(t, err)
		require.NotNil(t, targets)
		require.Equal(t, 1, len(targets))

		target := targets[0]
		require.Equal(t, TemplateNotificationTarget.GetUID(), target.GetUID())
		require.Equal(t, TemplateNotificationTarget.GetProjectID(), target.GetProjectID())
		require.Equal(t, TemplateNotificationTarget.GetServiceType(), target.GetServiceType())
		require.Equal(t, TemplateNotificationTarget.GetURL(), target.GetURL())
		require.Equal(t, TemplateNotificationTarget.GetConfig(), target.GetConfig())
		require.Equal(t, TemplateNotificationTarget.GetDescription(), target.GetDescription())
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()
		params := NotificationTargetsListParams{}
		_, err := api.List(ctx, "12345", params)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestNotificationTargetService_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateNotificationTarget)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		actual, err := api.Read(ctx, "12345", uuid.New())
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateNotificationTarget.GetUID(), actual.GetUID())
		require.Equal(t, TemplateNotificationTarget.GetProjectID(), actual.GetProjectID())
		require.Equal(t, TemplateNotificationTarget.GetServiceType(), actual.GetServiceType())
		require.Equal(t, TemplateNotificationTarget.GetURL(), actual.GetURL())
		require.Equal(t, TemplateNotificationTarget.GetConfig(), actual.GetConfig())
		require.Equal(t, TemplateNotificationTarget.GetDescription(), actual.GetDescription())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No NotificationTarget matches the given query.")
		client := newTestClient(t, expected, http.StatusNotFound)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		_, err := api.Read(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No NotificationTarget matches the given query.")
	})
}

func TestNotificationTargetService_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		nt := TemplateNotificationTarget
		client := newTestClient(t, nt, http.StatusCreated)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		url, _ := url.Parse("https://example.com/notify")
		createParams := NotificationTargetCreateParams{
			ServiceType: v1.NotificationTargetServiceTypeSAKURASIMPLENOTICE,
			URL:         url,
		}
		actual, err := api.Create(ctx, "12345", createParams)
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, nt.GetUID(), actual.GetUID())
		require.Equal(t, nt.GetProjectID(), actual.GetProjectID())
		require.Equal(t, nt.GetServiceType(), actual.GetServiceType())
		require.Equal(t, nt.GetURL(), actual.GetURL())
		require.Equal(t, nt.GetConfig(), actual.GetConfig())
		require.Equal(t, nt.GetDescription(), actual.GetDescription())
	})
}

// Update
func TestNotificationTargetService_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		nt := TemplateNotificationTarget
		client := newTestClient(t, nt)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		updateParams := NotificationTargetUpdateParams{
			ServiceType: new(v1.PatchedNotificationTargetRequestServiceTypeSAKURASIMPLENOTICE),
			URL:         new("https://example.com/notify"),
			Description: new("description"),
		}
		updated, err := api.Update(ctx, "12345", uuid.New(), updateParams)
		require.NoError(t, err)
		require.NotNil(t, updated)
		require.Equal(t, nt.GetUID(), updated.GetUID())
		require.Equal(t, nt.GetProjectID(), updated.GetProjectID())
		require.Equal(t, nt.GetServiceType(), updated.GetServiceType())
		require.Equal(t, nt.GetURL(), updated.GetURL())
		require.Equal(t, nt.GetConfig(), updated.GetConfig())
		require.Equal(t, nt.GetDescription(), updated.GetDescription())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid update parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		updateParams := NotificationTargetUpdateParams{}
		updated, err := api.Update(ctx, "12345", uuid.New(), updateParams)
		require.Nil(t, updated)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters.")
	})
}

// Delete
func TestNotificationTargetService_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "12345", uuid.New())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid delete request.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationTargetOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid delete request.")
	})
}

// Integration test for NotificationTarget
func TestNotificationTargetIntegrated(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)
	api := NewNotificationTargetOp(client)
	ctx := t.Context()
	project := WithAlertProject(t, client, ctx)
	created := WithNotificationTarget(t, client, ctx, project.GetID())
	id := fmt.Sprintf("%d", project.GetID())
	nid := created.GetUID()

	// Read
	read, err := api.Read(ctx, id, nid)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, created.GetUID(), read.GetUID())
	require.Equal(t, created.GetProjectID(), read.GetProjectID())
	require.Equal(t, created.GetServiceType(), read.GetServiceType())
	require.Equal(t, created.GetURL(), read.GetURL())

	// List
	list, err := api.List(ctx, id, NotificationTargetsListParams{})
	require.NoError(t, err)
	require.NotNil(t, list)
	require.NotEmpty(t, list)

	// Update
	desc := "updated-integrated-test-notification-target"
	updateParams := NotificationTargetUpdateParams{
		Description: &desc,
	}
	updated, err := api.Update(ctx, id, nid, updateParams)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, desc, updated.GetDescription().Or("failure"))
}
