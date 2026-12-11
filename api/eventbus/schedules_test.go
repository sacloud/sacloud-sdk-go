package eventbus_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	eventbus "github.com/sacloud/sacloud-sdk-go/api/eventbus"
	v1 "github.com/sacloud/sacloud-sdk-go/api/eventbus/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewScheduleOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusAccepted)
	op := eventbus.NewScheduleOp(c)
	require.NotNil(t, op)
}

func schedOp(t *testing.T, v any, s ...int) eventbus.ScheduleAPI {
	return eventbus.NewScheduleOp(MockedClient(t, &v, s...))
}

func fakeScheduleItem() v1.CommonServiceItem {
	var item v1.CommonServiceItem
	item.SetFake()
	item.Provider.Class = v1.ProviderClassEventbusschedule
	item.Settings = schedSettings
	item.Tags = []string{"tag1", "tag2"}
	return truncateTime(item)
}

func TestScheduleList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeScheduleItem())

		res, err := schedOp(t, listResponse(expected)).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, expected, res[0])
	})

	t.Run("400", func(t *testing.T) {
		_, err := schedOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestScheduleRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeScheduleItem())

		actual, err := schedOp(t, readResponse(expected)).Read(t.Context(), expected.ID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := schedOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := schedOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestScheduleCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		expected := jsonify(t, fakeScheduleItem())

		actual, err := schedOp(t, createResponse(expected), http.StatusCreated).Create(t.Context(), createRequest(schedSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := schedOp(t, fakeBadRequest(), http.StatusBadRequest).
			Create(t.Context(), createRequest(schedSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as Schedule", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := schedOp(t, nil).Create(t.Context(), createRequest(pcSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as Schedule")
	})
}

func TestScheduleUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeScheduleItem())

		actual, err := schedOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, updateRequest(schedSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := schedOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), "", updateRequest(schedSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as Schedule", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := schedOp(t, nil).Update(t.Context(), "", updateRequest(pcSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as Schedule")
	})

	t.Run("unset settings", func(t *testing.T) {
		expected := jsonify(t, fakeScheduleItem())

		actual, err := schedOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, v1.UpdateCommonServiceItemRequest{})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})
}

func TestScheduleDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := schedOp(t, deleteResponse(jsonify(t, fakeScheduleItem()))).Delete(t.Context(), "")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := schedOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestScheduleAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	pcOp := eventbus.NewProcessConfigurationOp(client)
	schedOp := eventbus.NewScheduleOp(client)
	groupId := os.Getenv("SAKURA_SIMPLE_NOTIFICATION_GROUP_ID")

	pc, err := pcOp.Create(ctx, v1.CreateCommonServiceItemRequest{
		CommonServiceItem: v1.CreateCommonServiceItemRequestCommonServiceItem{
			Name: "SDK Test", Description: v1.NewOptNilString("SDK Testの概要"), Tags: []string{"tag1", "tag2"},
			Settings: eventbus.CreateSimpleNotificationSettings(groupId, "メッセージ"),
		},
	})
	require.NoError(t, err)
	pcId := pc.ID
	testutil.Cleanup(t, func(c context.Context) {
		err = pcOp.Delete(c, pcId)
		assert.NoError(t, err)
	})

	resCreate, err := schedOp.Create(ctx, v1.CreateCommonServiceItemRequest{
		CommonServiceItem: v1.CreateCommonServiceItemRequestCommonServiceItem{
			Name: "SDK Test", Description: v1.NewOptNilString("SDK Testの概要"),
			Settings: v1.NewScheduleSettingsSettings(v1.ScheduleSettings{
				ProcessConfigurationID: pcId,
				RecurringStep:          v1.NewOptInt(5),
				RecurringUnit:          v1.NewOptScheduleSettingsRecurringUnit(v1.ScheduleSettingsRecurringUnitMin),
				StartsAt:               v1.NewInt64ScheduleSettingsStartsAt(time.Now().UnixMilli()),
			}),
		},
	})
	require.NoError(t, err)
	schedId := resCreate.ID
	testutil.Cleanup(t, func(c context.Context) {
		err = schedOp.Delete(c, schedId)
		assert.NoError(t, err)
	})

	resList, err := schedOp.List(ctx)
	assert.NoError(t, err)
	found := false
	for _, sched := range resList {
		if sched.ID == resCreate.ID {
			found = true
			assert.Equal(t, "SDK Test", sched.Name)
			assert.Equal(t, v1.NewOptScheduleSettingsRecurringUnit(v1.ScheduleSettingsRecurringUnitMin), sched.Settings.ScheduleSettings.RecurringUnit)
		}
	}
	assert.True(t, found, "Created Schedule not found in list")

	_, err = schedOp.Update(ctx, schedId, v1.UpdateCommonServiceItemRequest{
		CommonServiceItem: v1.UpdateCommonServiceItemRequestCommonServiceItem{
			Name: v1.NewOptString("SDK Test 2"), Description: v1.NewOptNilString("SDK Test 2の概要"), Tags: []string{"tag1", "tag2"},
			Settings: v1.NewOptSettings(v1.NewScheduleSettingsSettings(v1.ScheduleSettings{
				ProcessConfigurationID: pcId,
				RecurringStep:          v1.NewOptInt(1),
				RecurringUnit:          v1.NewOptScheduleSettingsRecurringUnit(v1.ScheduleSettingsRecurringUnitHour),
				StartsAt:               v1.NewInt64ScheduleSettingsStartsAt(time.Now().UnixMilli()),
			})),
		},
	})
	assert.NoError(t, err)

	resRead, err := schedOp.Read(ctx, schedId)
	assert.NoError(t, err)
	assert.Equal(t, "SDK Test 2", resRead.Name)
	assert.Equal(t, v1.NewOptScheduleSettingsRecurringUnit(v1.ScheduleSettingsRecurringUnitHour), resRead.Settings.ScheduleSettings.RecurringUnit)
	assert.Equal(t, []string{"tag1", "tag2"}, resRead.Tags)
}
