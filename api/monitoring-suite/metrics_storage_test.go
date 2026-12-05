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
	"time"

	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/monitoring-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestMetricsStorageOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedMetricsStorageList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.MetricsStorage{TemplateMetricsStorage},
		}
		client := newTestClient(t, expected)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		tanks, err := api.List(ctx, MetricsStorageListParams{Count: nil, From: nil})
		require.NoError(t, err)
		require.NotNil(t, tanks)
		require.Equal(t, 1, len(tanks))

		tank := tanks[0]
		require.Equal(t, TemplateMetricsStorage.GetName(), tank.GetName())
		require.Equal(t, TemplateMetricsStorage.GetDescription(), tank.GetDescription())
		require.Equal(t, TemplateMetricsStorage.GetIsSystem(), tank.GetIsSystem())
		require.Equal(t, TemplateMetricsStorage.GetAccountID(), tank.GetAccountID())
		require.Equal(t, TemplateMetricsStorage.GetResourceID(), tank.GetResourceID())
		require.Equal(t, TemplateMetricsStorage.GetEndpoints(), tank.GetEndpoints())
		require.Equal(t, TemplateMetricsStorage.GetUsage(), tank.GetUsage())
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		tanks, err := api.List(ctx, MetricsStorageListParams{})
		require.Nil(t, tanks)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedMetricsStorage)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		actual, err := api.Read(ctx, "12345")
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateWrappedMetricsStorage.GetName(), actual.GetName())
		require.Equal(t, TemplateWrappedMetricsStorage.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateWrappedMetricsStorage.GetIsSystem(), actual.GetIsSystem())
		require.Equal(t, TemplateWrappedMetricsStorage.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateWrappedMetricsStorage.GetResourceID(), actual.GetResourceID())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Endpoints).GetAddress(), (&actual.Endpoints).GetAddress())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetMetricsRoutings(), (&actual.Usage).GetMetricsRoutings())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetAlertRules(), (&actual.Usage).GetAlertRules())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetLogMeasureRules(), (&actual.Usage).GetLogMeasureRules())
		require.Equal(t, TemplateWrappedMetricsStorage.GetTags(), actual.GetTags())
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse(404, "No MetricsStorage matches the given query.")
		client := newTestClient(t, expected, http.StatusNotFound)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		actual, err := api.Read(ctx, "99999")
		require.Nil(t, actual)
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "No MetricsStorage matches the given query.")
	})
}

func TestMetricsStorageOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		client := newTestClient(t, TemplateMetricsStorage, http.StatusCreated)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		createReq := MetricsStorageCreateParams{
			Name:        "created-tank",
			Description: new("Created metrics tank"),
			IsSystem:    false,
		}
		actual, err := api.Create(ctx, createReq)
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateMetricsStorage.GetName(), actual.GetName())
		require.Equal(t, TemplateMetricsStorage.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateMetricsStorage.GetIsSystem(), actual.GetIsSystem())
		require.Equal(t, TemplateMetricsStorage.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateMetricsStorage.GetResourceID(), actual.GetResourceID())
		require.Equal(t, (&TemplateMetricsStorage.Endpoints).GetAddress(), (&actual.Endpoints).GetAddress())
		require.Equal(t, (&TemplateMetricsStorage.Usage).GetMetricsRoutings(), (&actual.Usage).GetMetricsRoutings())
		require.Equal(t, (&TemplateMetricsStorage.Usage).GetAlertRules(), (&actual.Usage).GetAlertRules())
		require.Equal(t, (&TemplateMetricsStorage.Usage).GetLogMeasureRules(), (&actual.Usage).GetLogMeasureRules())
		require.Equal(t, TemplateMetricsStorage.GetTags(), actual.GetTags())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid request body.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		createReq := MetricsStorageCreateParams{
			Name:        "",
			Description: nil,
			IsSystem:    false,
		}
		actual, err := api.Create(ctx, createReq)
		require.Nil(t, actual)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body.")
	})
}

func TestMetricsStorageOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedMetricsStorage)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		updatedName := "updated-tank"
		actual, err := api.Update(ctx, "54321", MetricsStorageUpdateParams{&updatedName, nil})
		require.NoError(t, err)
		require.NotNil(t, actual)
		require.Equal(t, TemplateWrappedMetricsStorage.GetName(), actual.GetName())
		require.Equal(t, TemplateWrappedMetricsStorage.GetDescription(), actual.GetDescription())
		require.Equal(t, TemplateWrappedMetricsStorage.GetIsSystem(), actual.GetIsSystem())
		require.Equal(t, TemplateWrappedMetricsStorage.GetAccountID(), actual.GetAccountID())
		require.Equal(t, TemplateWrappedMetricsStorage.GetResourceID(), actual.GetResourceID())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Endpoints).GetAddress(), (&actual.Endpoints).GetAddress())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetMetricsRoutings(), (&actual.Usage).GetMetricsRoutings())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetAlertRules(), (&actual.Usage).GetAlertRules())
		require.Equal(t, (&TemplateWrappedMetricsStorage.Usage).GetLogMeasureRules(), (&actual.Usage).GetLogMeasureRules())
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid update parameters.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		actual, err := api.Update(ctx, "54321", MetricsStorageUpdateParams{})
		require.Nil(t, actual)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid update parameters.")
	})
}

func TestMetricsStorageOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "54321")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "Invalid delete request.")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		err := api.Delete(ctx, "0")
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid delete request.")
	})
}

func TestMetricsStorageOp_StatsDaily(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.MetricsStorageDailyUsageBody{
			Usages: []v1.MetricsStorageDailyUsage{TemplateMetricsStorageDailyUsage},
		}
		client := newTestClient(t, expected)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		endDate := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)

		result, err := api.ReadDailyStats(ctx, "12345", &startDate, &endDate)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result))
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "invalid parameter")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		endDate := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)

		result, err := api.ReadDailyStats(ctx, "0", &startDate, &endDate)
		require.Nil(t, result)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "invalid parameter")
	})
}

func TestMetricsStorageOp_StatsMonthly(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.MetricsStorageMonthlyUsageBody{
			Usages: []v1.MetricsStorageMonthlyUsage{TemplateMetricsStorageMonthlyUsage},
		}
		client := newTestClient(t, expected)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		result, err := api.ReadMonthlyStats(ctx, "12345", 2025)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, len(result))
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse(400, "invalid parameter, year must be between 1970 and 2100")
		client := newTestClient(t, expected, http.StatusBadRequest)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		result, err := api.ReadMonthlyStats(ctx, "99999", 1999)
		require.Nil(t, result)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "invalid parameter")
	})
}

// --- Access Key API tests ---

func TestMetricsStorageOp_ListKeys(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedMetricsStorageAccessKeyList{
			IsOk:    v1.NewOptBool(true),
			Count:   1,
			From:    0,
			Results: []v1.MetricsStorageAccessKey{TemplateMetricsStorageAccessKey},
		}
		client := newTestClient(t, expected)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		keys, err := api.ListKeys(ctx, "12345", nil, nil)
		require.NoError(t, err)
		require.NotNil(t, keys)
		require.Equal(t, 1, len(keys))
		require.Equal(t, TemplateMetricsStorageAccessKey.GetID(), keys[0].GetID())
		require.Contains(t, keys[0].GetDescription().Value, TemplateMetricsStorageAccessKey.GetDescription().Value)
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		keys, err := api.ListKeys(ctx, "12345", nil, nil)
		require.Nil(t, keys)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageOp_CreateKey(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedAccessKey, http.StatusCreated)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.CreateKey(ctx, "12345", nil)
		require.NoError(t, err)
		require.NotNil(t, key)
		require.Equal(t, TemplateWrappedAccessKey.GetID(), key.GetID())
		require.Contains(t, key.GetDescription().Value, TemplateWrappedAccessKey.GetDescription().Value)
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.CreateKey(ctx, "12345", nil)
		require.Nil(t, key)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageOp_ReadKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedAccessKey)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.ReadKey(ctx, "12345", uuid.New())
		require.NoError(t, err)
		require.NotNil(t, key)
		require.Equal(t, TemplateWrappedAccessKey.GetID(), key.GetID())
		require.Contains(t, key.GetDescription().Value, TemplateWrappedAccessKey.GetDescription().Value)
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.ReadKey(ctx, "12345", uuid.New())
		require.Nil(t, key)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageOp_UpdateKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		client := newTestClient(t, TemplateWrappedAccessKey)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.UpdateKey(ctx, "12345", uuid.New(), nil)
		require.NoError(t, err)
		require.NotNil(t, key)
		require.Equal(t, TemplateWrappedAccessKey.GetID(), key.GetID())
		require.Contains(t, key.GetDescription().Value, TemplateWrappedAccessKey.GetDescription().Value)
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		key, err := api.UpdateKey(ctx, "12345", uuid.New(), nil)
		require.Nil(t, key)
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageOp_DeleteKey(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		client := newTestClient(t, nil, http.StatusNoContent)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		err := api.DeleteKey(ctx, "12345", uuid.New())
		require.NoError(t, err)
	})

	t.Run("403", func(t *testing.T) {
		expected := newErrorResponse(403, "request not authorized")
		client := newTestClient(t, expected, http.StatusForbidden)
		api := NewMetricsStorageOp(client)
		ctx := t.Context()

		err := api.DeleteKey(ctx, "12345", uuid.New())
		require.Error(t, err)
		require.Equal(t, http.StatusForbidden, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "request not authorized")
	})
}

func TestMetricsStorageIntegrated(t *testing.T) {
	client, err := IntegratedClient(t)
	require.NoError(t, err)
	api := NewMetricsStorageOp(client)
	ctx := t.Context()
	tmp := WithMetricsStorage(t, client, ctx)
	sid := fmt.Sprintf("%d", tmp.GetID())

	// Read
	read, err := api.Read(ctx, sid)
	require.NoError(t, err)
	require.NotNil(t, read)
	require.Equal(t, tmp.GetID(), read.GetID())
	require.Equal(t, tmp.GetName(), read.GetName())

	// Update
	updateReq := testutil.Random(128, testutil.CharSetAlphaNum)
	updated, err := api.Update(ctx, sid, MetricsStorageUpdateParams{nil, &updateReq})
	require.NoError(t, err)
	require.NotNil(t, updated)
	require.Equal(t, updateReq, updated.GetDescription().Or("failure"))

	// Create Key
	createdKey, err := api.CreateKey(ctx, sid, nil)
	require.NoError(t, err)
	require.NotNil(t, createdKey)
	require.NotZero(t, createdKey.GetUID())
	require.Empty(t, createdKey.GetDescription().Or("failure"))
	require.NotEmpty(t, createdKey.GetSecret())
	kid := createdKey.GetUID()

	// Read Key
	readKey, err := api.ReadKey(ctx, sid, kid)
	require.NoError(t, err)
	require.NotNil(t, readKey)
	require.Equal(t, createdKey.GetUID(), readKey.GetUID())

	// Update Key
	updatedDesc := testutil.Random(128, testutil.CharSetAlphaNum)
	updatedKey, err := api.UpdateKey(ctx, sid, kid, &updatedDesc)
	require.NoError(t, err)
	require.NotNil(t, updatedKey)
	require.Equal(t, createdKey.GetUID(), updatedKey.GetUID())
	require.Equal(t, updatedDesc, updatedKey.GetDescription().Or("failure"))

	// Delete Key
	testutil.Cleanup(t, func(c context.Context) {
		err = api.DeleteKey(c, sid, kid)
		require.NoError(t, err)
	})

	// List
	tanks, err := api.List(ctx, MetricsStorageListParams{Count: nil, From: nil})
	require.NoError(t, err)
	require.NotNil(t, tanks)
	require.NotEmpty(t, tanks)

	// ReadDailyStats
	now := time.Now()
	startDate := now.AddDate(0, 0, -30)
	endDate := now
	dailyStats, err := api.ReadDailyStats(ctx, sid, &startDate, &endDate)
	require.NoError(t, err)
	require.NotNil(t, dailyStats)
	// Note: May be empty for newly created resources, which is acceptable

	// ReadMonthlyStats
	currentYear := now.Year()
	monthlyStats, err := api.ReadMonthlyStats(ctx, sid, currentYear)
	require.NoError(t, err)
	require.NotNil(t, monthlyStats)
	// Note: May be empty for newly created resources, which is acceptable
}
