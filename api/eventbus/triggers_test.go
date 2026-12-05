package eventbus_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	eventbus "github.com/sacloud/sacloud-sdk-go/api/eventbus"
	v1 "github.com/sacloud/sacloud-sdk-go/api/eventbus/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTriggerOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusAccepted)
	op := eventbus.NewTriggerOp(c)
	require.NotNil(t, op)
}

func trigOp(t *testing.T, v any, s ...int) eventbus.TriggerAPI {
	return eventbus.NewTriggerOp(MockedClient(t, &v, s...))
}

func fakeTriggerItem() v1.CommonServiceItem {
	var item v1.CommonServiceItem
	item.SetFake()
	item.Provider.Class = v1.ProviderClassEventbustrigger
	item.Settings = trigSettings
	item.Tags = []string{"tag1", "tag2"}
	return truncateTime(item)
}

func TestTriggerList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeTriggerItem())

		res, err := trigOp(t, listResponse(expected)).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, expected, res[0])
	})

	t.Run("400", func(t *testing.T) {
		_, err := trigOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestTriggerRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeTriggerItem())

		actual, err := trigOp(t, readResponse(expected)).Read(t.Context(), expected.ID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := trigOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := trigOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestTriggerCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		expected := jsonify(t, fakeTriggerItem())

		actual, err := trigOp(t, createResponse(expected), http.StatusCreated).Create(t.Context(), createRequest(trigSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := trigOp(t, fakeBadRequest(), http.StatusBadRequest).
			Create(t.Context(), createRequest(trigSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as Trigger", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := trigOp(t, nil).Create(t.Context(), createRequest(pcSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as Trigger")
	})
}

func TestTriggerUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeTriggerItem())

		actual, err := trigOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, updateRequest(trigSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := trigOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), "", updateRequest(trigSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as Trigger", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := trigOp(t, nil).Update(t.Context(), "", updateRequest(pcSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as Trigger")
	})

	t.Run("unset settings", func(t *testing.T) {
		expected := jsonify(t, fakeTriggerItem())

		actual, err := trigOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, v1.UpdateCommonServiceItemRequest{})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})
}

func TestTriggerDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := trigOp(t, deleteResponse(jsonify(t, fakeTriggerItem()))).Delete(t.Context(), "")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := trigOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestTriggerAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	pcOp := eventbus.NewProcessConfigurationOp(client)
	triggerOp := eventbus.NewTriggerOp(client)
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

	resCreate, err := triggerOp.Create(ctx, v1.CreateCommonServiceItemRequest{
		CommonServiceItem: v1.CreateCommonServiceItemRequestCommonServiceItem{
			Name: "SDK Test", Description: v1.NewOptNilString("SDK Testの概要"),
			Settings: v1.NewTriggerSettingsSettings(v1.TriggerSettings{
				ProcessConfigurationID: pcId,
				Source:                 "//eventbus.sakura.ad.jp/test",
				Types:                  v1.NewOptNilStringArray([]string{"test.instance.created"}),
				Conditions: v1.NewOptNilTriggerSettingsConditionsItemArray([]v1.TriggerSettingsConditionsItem{
					v1.NewTriggerConditionEqTriggerSettingsConditionsItem(v1.TriggerConditionEq{
						Key:    "key1",
						Op:     v1.TriggerConditionEqOpEq,
						Values: []string{"value1"},
					}),
				}),
			}),
		},
	})
	require.NoError(t, err)
	triggerId := resCreate.ID
	testutil.Cleanup(t, func(c context.Context) {
		err = triggerOp.Delete(c, triggerId)
		assert.NoError(t, err)
	})

	resList, err := triggerOp.List(ctx)
	assert.NoError(t, err)
	found := false
	for _, trigger := range resList {
		if trigger.ID == resCreate.ID {
			found = true
			assert.Equal(t, "SDK Test", trigger.Name)
			assert.Equal(t, "//eventbus.sakura.ad.jp/test", trigger.Settings.TriggerSettings.Source)
			assert.Equal(t, []string{"test.instance.created"}, trigger.Settings.TriggerSettings.Types.Value)
			assert.Equal(t, []v1.TriggerSettingsConditionsItem{
				v1.NewTriggerConditionEqTriggerSettingsConditionsItem(v1.TriggerConditionEq{
					Key:    "key1",
					Op:     v1.TriggerConditionEqOpEq,
					Values: []string{"value1"},
				}),
			}, trigger.Settings.TriggerSettings.Conditions.Value)
		}
	}
	assert.True(t, found, "Created Trigger not found in list")

	_, err = triggerOp.Update(ctx, triggerId, v1.UpdateCommonServiceItemRequest{
		CommonServiceItem: v1.UpdateCommonServiceItemRequestCommonServiceItem{
			Name: v1.NewOptString("SDK Test 2"), Description: v1.NewOptNilString("SDK Test 2の概要"), Tags: []string{"tag1", "tag2"},
			Settings: v1.NewOptSettings(v1.NewTriggerSettingsSettings(v1.TriggerSettings{
				ProcessConfigurationID: pcId,
				Source:                 "//eventbus.sakura.ad.jp/test-updated",
			})),
		},
	})
	assert.NoError(t, err)

	resRead, err := triggerOp.Read(ctx, triggerId)
	assert.NoError(t, err)
	assert.Equal(t, "SDK Test 2", resRead.Name)
	assert.Equal(t, "//eventbus.sakura.ad.jp/test-updated", resRead.Settings.TriggerSettings.Source)
	assert.Equal(t, ([]string)(nil), resRead.Settings.TriggerSettings.Types.Value)
	assert.Equal(t, ([]v1.TriggerSettingsConditionsItem)(nil), resRead.Settings.TriggerSettings.Conditions.Value)
	assert.Equal(t, []string{"tag1", "tag2"}, resRead.Tags)
}
