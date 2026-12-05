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

	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestNotificationRoutingService_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedNotificationRoutingList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.NotificationRouting{TemplateNotificationRouting},
		}
		client := newTestClient(t, expected)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		routings, err := api.List(ctx, "12345", NotificationRoutingsListParams{Count: new(20), From: new(0)})
		require.NoError(t, err)
		require.NotNil(t, routings)
		require.Equal(t, 1, len(routings))

		routing := routings[0]
		require.Equal(t, TemplateNotificationRouting.GetUID(), routing.GetUID())
		require.Equal(t, TemplateNotificationRouting.GetProjectID(), routing.GetProjectID())
		require.Equal(t, TemplateNotificationRouting.GetNotificationTarget().UID, routing.GetNotificationTarget().UID)
		require.Equal(t, TemplateNotificationRouting.GetMatchLabels(), routing.GetMatchLabels())
		require.Equal(t, TemplateNotificationRouting.GetResendIntervalMinutes(), routing.GetResendIntervalMinutes())
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		_, err := api.List(ctx, "12345", NotificationRoutingsListParams{Count: new(20), From: new(0)})
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestNotificationRoutingService_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateNotificationRouting)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		actual, err := api.Read(ctx, "12345", uuid.New())
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateNotificationRouting.GetUID(), actual.GetUID())
		require.Equal(t, TemplateNotificationRouting.GetProjectID(), actual.GetProjectID())
		require.Equal(t, TemplateNotificationRouting.GetNotificationTarget().UID, actual.GetNotificationTarget().UID)
		require.Equal(t, TemplateNotificationRouting.GetMatchLabels(), actual.GetMatchLabels())
		require.Equal(t, TemplateNotificationRouting.GetResendIntervalMinutes(), actual.GetResendIntervalMinutes())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No NotificationRouting matches the given query.")
		client := newTestClient(t, expected, http.StatusNotFound)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		_, err := api.Read(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No NotificationRouting matches the given query.")
	})
}

func TestNotificationRoutingService_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		nr := TemplateNotificationRouting
		client := newTestClient(t, nr, http.StatusCreated)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		createParams := NotificationRoutingCreateParams{
			NotificationTargetUID: uuid.New(),
			MatchLabels: []v1.MatchLabelsItem{
				{Name: "severity", Value: "critical"},
			},
			ResendIntervalMinutes: new(60),
		}
		actual, err := api.Create(ctx, "12345", createParams)
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, nr.GetUID(), actual.GetUID())
		require.Equal(t, nr.GetProjectID(), actual.GetProjectID())
		require.Equal(t, nr.GetNotificationTarget().UID, actual.GetNotificationTarget().UID)
		require.Equal(t, nr.GetMatchLabels(), actual.GetMatchLabels())
		require.Equal(t, nr.GetResendIntervalMinutes(), actual.GetResendIntervalMinutes())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid create parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		createParams := NotificationRoutingCreateParams{}
		_, err := api.Create(ctx, "12345", createParams)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid")
	})
}

func TestNotificationRoutingService_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		nr := TemplateNotificationRouting
		client := newTestClient(t, nr)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		updateParams := NotificationRoutingUpdateParams{
			NotificationTargetUID: new(uuid.New()),
			MatchLabels:           []v1.MatchLabelsItem{},
			ResendIntervalMinutes: new(120),
		}
		updated, err := api.Update(ctx, "12345", uuid.New(), updateParams)
		require.NoError(t, err)
		require.NotNil(t, updated)
		require.Equal(t, nr.GetUID(), updated.GetUID())
		require.Equal(t, nr.GetProjectID(), updated.GetProjectID())
		require.Equal(t, nr.GetNotificationTarget().UID, updated.GetNotificationTarget().UID)
		require.Equal(t, nr.GetMatchLabels(), updated.GetMatchLabels())
		require.Equal(t, nr.GetResendIntervalMinutes(), updated.GetResendIntervalMinutes())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid update parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		updateParams := NotificationRoutingUpdateParams{}
		updated, err := api.Update(ctx, "12345", uuid.New(), updateParams)
		require.Nil(t, updated)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters.")
	})
}

func TestNotificationRoutingService_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "12345", uuid.New())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid delete request.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid delete request.")
	})
}

func TestNotificationRoutingService_Reorder(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		orders := []v1.NotificationRoutingOrderRequest{
			{NotificationRoutingUID: uuid.New(), Order: 1},
			{NotificationRoutingUID: uuid.New(), Order: 2},
		}
		err := api.Reorder(ctx, "12345", orders)
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid reorder parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewNotificationRoutingOp(client)
		ctx := t.Context()

		orders := []v1.NotificationRoutingOrderRequest{
			{NotificationRoutingUID: uuid.New(), Order: 1},
		}
		err := api.Reorder(ctx, "12345", orders)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid reorder parameters.")
	})
}

// Integration test for NotificationRouting
func TestNotificationRoutingIntegrated(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)
	api := NewNotificationRoutingOp(client)
	ctx := t.Context()
	project := WithAlertProject(t, client, ctx)
	createdTarget := WithNotificationTarget(t, client, ctx, project.GetID())
	targetID := createdTarget.GetUID()
	id := fmt.Sprintf("%d", project.GetID())

	// Create routing
	createParams := NotificationRoutingCreateParams{
		NotificationTargetUID: targetID,
		MatchLabels: []v1.MatchLabelsItem{
			{Name: "severity", Value: "critical"},
		},
		ResendIntervalMinutes: new(30),
	}
	created, err := api.Create(ctx, id, createParams)
	require.NoError(t, err)
	require.NotNil(t, created)
	rid := created.GetUID()

	// Cleanup routing
	testutil.Cleanup(t, func(c context.Context) {
		err := api.Delete(c, id, rid)
		require.NoError(t, err)
	})

	// Read
	read, err := api.Read(ctx, id, rid)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, created.GetUID(), read.GetUID())
	require.Equal(t, created.GetProjectID(), read.GetProjectID())
	require.Equal(t, created.GetNotificationTarget().UID, read.GetNotificationTarget().UID)
	require.Equal(t, created.GetMatchLabels(), read.GetMatchLabels())
	require.Equal(t, created.GetResendIntervalMinutes(), read.GetResendIntervalMinutes())

	// List
	list, err := api.List(ctx, id, NotificationRoutingsListParams{})
	require.NoError(t, err)
	require.NotNil(t, list)
	require.NotEmpty(t, list)

	// Update
	newInterval := 60
	updateParams := NotificationRoutingUpdateParams{
		ResendIntervalMinutes: &newInterval,
	}
	updated, err := api.Update(ctx, id, rid, updateParams)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, newInterval, updated.GetResendIntervalMinutes().Or(0))

	// Reorder
	orders := []v1.NotificationRoutingOrderRequest{
		{NotificationRoutingUID: rid, Order: 1},
	}
	err = api.Reorder(ctx, id, orders)
	require.NoError(t, err)
}

func TestNotificationRoutingIntegratedWithEmptyMatchLabels(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)
	api := NewNotificationRoutingOp(client)
	ctx := t.Context()
	project := WithAlertProject(t, client, ctx)
	createdTarget := WithNotificationTarget(t, client, ctx, project.GetID())
	targetID := createdTarget.GetUID()
	id := fmt.Sprintf("%d", project.GetID())

	createParams := NotificationRoutingCreateParams{
		NotificationTargetUID: targetID,
		MatchLabels:           []v1.MatchLabelsItem{},
		ResendIntervalMinutes: new(30),
	}
	created, err := api.Create(ctx, id, createParams)
	require.NoError(t, err)
	require.NotNil(t, created)
	rid := created.GetUID()

	newInterval := 60
	updateParams := NotificationRoutingUpdateParams{
		MatchLabels:           []v1.MatchLabelsItem{},
		ResendIntervalMinutes: &newInterval,
	}
	updated, err := api.Update(ctx, id, rid, updateParams)
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, newInterval, updated.GetResendIntervalMinutes().Or(0))

	testutil.Cleanup(t, func(c context.Context) {
		err := api.Delete(c, id, rid)
		require.NoError(t, err)
	})
}
