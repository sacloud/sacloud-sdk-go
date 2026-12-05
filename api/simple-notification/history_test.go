// Copyright 2026- The sacloud/simple-notification-api-go Authors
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

package simplenotification_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	simplenotification "github.com/sacloud/sacloud-sdk-go/api/simple-notification"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-notification/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func historyOp(t *testing.T, v any, s ...int) simplenotification.HistoryAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplenotification.NewHistoryOp(MockedClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplenotification.NewHistoryOp(MockedClient(t, rv.Interface(), s...))
}

func TestHistoryOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListNotificationHistoriesResponse
		expected.SetFake()
		expected.SetNotificationHistories(make([]v1.NotificationHistory, 1))
		expected.NotificationHistories[0].SetFake()
		expected.NotificationHistories[0].SetReceivedAt(utcnow)
		expected.NotificationHistories[0].SetStatuses(make([]v1.NotificationStatus, 1))
		expected.NotificationHistories[0].Statuses[0].SetFake()
		expected.NotificationHistories[0].Statuses[0].SetGroupID("112700051234")
		expected.NotificationHistories[0].Statuses[0].SetDestinationID("112700051235")
		expected.NotificationHistories[0].Statuses[0].SetCreatedAt(utcnow)
		expected.NotificationHistories[0].Statuses[0].SetUpdatedAt(utcnow)

		res, err := historyOp(t, expected).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, &expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := historyOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestHistoryOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadNotificationHistoryResponse
		expected.SetFake()
		expected.NotificationHistory.SetReceivedAt(utcnow)
		expected.NotificationHistory.SetStatuses(make([]v1.NotificationStatus, 1))
		expected.NotificationHistory.Statuses[0].SetFake()
		expected.NotificationHistory.Statuses[0].SetGroupID("112700051234")
		expected.NotificationHistory.Statuses[0].SetDestinationID("112700051235")
		expected.NotificationHistory.Statuses[0].SetCreatedAt(utcnow)
		expected.NotificationHistory.Statuses[0].SetUpdatedAt(utcnow)

		actual, err := historyOp(t, expected).Read(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := historyOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := historyOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func historyAPISetup(t *testing.T) (ctx context.Context, api simplenotification.HistoryAPI) {
	ctx = t.Context()
	client := IntegratedClient(t)
	api = simplenotification.NewHistoryOp(client)

	return ctx, api
}

func TestHistoryOp(t *testing.T) {
	ctx, historyAPI := historyAPISetup(t)
	id := ""
	t.Run("List", func(t *testing.T) {
		resp, err := historyAPI.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("HistoryOp.List response: %+v", resp)
		if len(resp.NotificationHistories) == 0 {
			t.Skip("expected history 0. skipping Read test")
		} else {
			id = resp.NotificationHistories[0].RequestID
		}
	})
	t.Run("Read", func(t *testing.T) {
		if id == "" {
			t.Skip("no history found. skipping")
		}
		resp, err := historyAPI.Read(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("HistoryOp.Read response: %+v", resp)
	})
}
