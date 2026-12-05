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

func TestNewProcessConfigurationOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusAccepted)
	op := eventbus.NewProcessConfigurationOp(c)
	require.NotNil(t, op)
}

func pcOp(t *testing.T, v any, s ...int) eventbus.ProcessConfigurationAPI {
	return eventbus.NewProcessConfigurationOp(MockedClient(t, &v, s...))
}

func fakePCItem() v1.CommonServiceItem {
	var item v1.CommonServiceItem
	item.SetFake()
	item.Tags = []string{"tag1", "tag2"}
	return truncateTime(item)
}

func fakeSecret() v1.SetSecretRequest {
	return v1.SetSecretRequest{
		Secret: v1.SetSecretRequestSecret{
			Type: v1.SacloudAPISecretSetSecretRequestSecret,
			SacloudAPISecret: v1.SacloudAPISecret{
				AccessToken:       "token",
				AccessTokenSecret: "secret",
			},
		},
	}
}

func TestProcessConfigurationList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakePCItem())

		res, err := pcOp(t, listResponse(expected)).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, expected, res[0])
	})

	t.Run("400", func(t *testing.T) {
		_, err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestProcessConfigurationRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakePCItem())

		actual, err := pcOp(t, readResponse(expected)).Read(t.Context(), expected.ID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := pcOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestProcessConfigurationCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		expected := jsonify(t, fakePCItem())

		actual, err := pcOp(t, createResponse(expected), http.StatusCreated).Create(t.Context(), createRequest(pcSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).
			Create(t.Context(), createRequest(pcSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as ProcessConfiguration", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := pcOp(t, nil).Create(t.Context(), createRequest(schedSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as ProcessConfiguration")
	})
}

func TestProcessConfigurationUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakePCItem())

		actual, err := pcOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, updateRequest(pcSettings))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), "", updateRequest(pcSettings))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("invalid settings as ProcessConfiguration", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := pcOp(t, nil).
			Update(t.Context(), "", updateRequest(schedSettings))

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "invalid settings as ProcessConfiguration")
	})

	t.Run("unset settings", func(t *testing.T) {
		expected := jsonify(t, fakePCItem())

		actual, err := pcOp(t, updateResponse(expected)).Update(t.Context(), expected.ID, v1.UpdateCommonServiceItemRequest{})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})
}

func TestProcessConfigurationUpdateSecret(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := pcOp(t, map[string]any{}).UpdateSecret(t.Context(), "", fakeSecret())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).
			UpdateSecret(t.Context(), "", fakeSecret())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestProcessConfigurationDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := pcOp(t, deleteResponse(jsonify(t, fakePCItem()))).Delete(t.Context(), "")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := pcOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestProcessConfigurationAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	pcOp := eventbus.NewProcessConfigurationOp(client)
	groupId := os.Getenv("SAKURA_SIMPLE_NOTIFICATION_GROUP_ID")

	resCreate, err := pcOp.Create(ctx, v1.CreateCommonServiceItemRequest{
		CommonServiceItem: v1.CreateCommonServiceItemRequestCommonServiceItem{
			Name: "SDK Test", Description: v1.NewOptNilString("SDK Testの概要"), Tags: []string{"test"},
			Settings: eventbus.CreateSimpleNotificationSettings(groupId, "メッセージ"),
		},
	})
	require.NoError(t, err)
	pcId := resCreate.ID

	testutil.Cleanup(t, func(c context.Context) {
		err = pcOp.Delete(c, pcId)
		require.NoError(t, err)
	})

	resList, err := pcOp.List(ctx)
	assert.NoError(t, err)
	found := false
	for _, pc := range resList {
		if pc.ID == resCreate.ID {
			found = true
			assert.Equal(t, "SDK Test", pc.Name)
			assert.Equal(t, []string{"test"}, pc.Tags)
		}
	}
	assert.True(t, found, "Created ProcessConfiguration not found in list")

	_, err = pcOp.Update(ctx, pcId, v1.UpdateCommonServiceItemRequest{
		CommonServiceItem: v1.UpdateCommonServiceItemRequestCommonServiceItem{
			Name: v1.NewOptString("SDK Test 2"), Description: v1.NewOptNilString("SDK Test 2の概要"), Tags: []string{"test2"},
			Settings: v1.NewOptSettings(eventbus.CreateSimpleNotificationSettings(groupId, "メッセージ2")),
		},
	})
	assert.NoError(t, err)

	resRead, err := pcOp.Read(ctx, pcId)
	assert.NoError(t, err)
	assert.Equal(t, "SDK Test 2", resRead.Name)
	assert.Equal(t, []string{"test2"}, resRead.Tags)

	err = pcOp.UpdateSecret(ctx, pcId, v1.SetSecretRequest{
		Secret: v1.NewSacloudAPISecretSetSecretRequestSecret(v1.SacloudAPISecret{
			AccessToken:       os.Getenv("SAKURA_ACCESS_TOKEN"),
			AccessTokenSecret: os.Getenv("SAKURA_ACCESS_TOKEN_SECRET"),
		}),
	})
	assert.NoError(t, err)
}
