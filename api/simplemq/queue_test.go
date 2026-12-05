// Copyright 2022-2025 The sacloud/simplemq-api-go Authors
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

package simplemq_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/simplemq"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq/apis/v1/queue"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func queueOp(t *testing.T, v any, s ...int) simplemq.QueueAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplemq.NewQueueOp(MockedQueueClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplemq.NewQueueOp(MockedQueueClient(t, rv.Interface(), s...))
}

// fixFakeSettings clamps the faker-generated Settings values into the ranges
// accepted by the generated response validator.
func fixFakeSettings(s *queue.Settings) {
	s.VisibilityTimeoutSeconds = queue.VisibilityTimeoutSeconds(5)
	s.ExpireSeconds = queue.ExpireSeconds(60)
}

func TestQueueOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.ListQueuesOK
		expected.SetFake()
		expected.SetCommonServiceItems([]queue.CommonServiceItem{fakeQueueItem})

		res, err := queueOp(t, expected).List(t.Context())

		require.NoError(t, err)
		assert.Equal(t, expected.CommonServiceItems, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.ReadQueueOK
		expected.SetFake()
		expected.SetCommonServiceItem(fakeQueueItem)

		actual, err := queueOp(t, expected).Read(t.Context(), testQueueID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected.CommonServiceItem, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func TestQueueOp_Create(t *testing.T) {
	request := queue.CreateQueueRequest{
		CommonServiceItem: queue.CreateQueueRequestCommonServiceItem{
			Name:        testQueueName,
			Description: queue.NewOptString("SDK-Test-Queueの概要"),
		},
	}

	t.Run("200", func(t *testing.T) {
		var expected queue.CreateQueueCreated
		expected.SetFake()
		expected.SetCommonServiceItem(fakeQueueItem)

		actual, err := queueOp(t, expected, http.StatusCreated).Create(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected.CommonServiceItem, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_Config(t *testing.T) {
	request := queue.ConfigQueueRequest{
		CommonServiceItem: queue.ConfigQueueRequestCommonServiceItem{
			Description: queue.NewOptString("SDK-Test-Queueの概要を変更"),
			Settings: queue.Settings{
				VisibilityTimeoutSeconds: 99,
				ExpireSeconds:            86400,
			},
			Tags: []string{"tag1", "tag2"},
		},
	}

	t.Run("200", func(t *testing.T) {
		var expected queue.UpdateQueueOK
		expected.SetFake()
		expected.SetCommonServiceItem(fakeQueueItem)

		actual, err := queueOp(t, expected).Config(t.Context(), testQueueID, request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected.CommonServiceItem, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).Config(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.DeleteQueueOK
		expected.SetFake()
		fixFakeSettings(&expected.CommonServiceItem.Settings)

		err := queueOp(t, expected).Delete(t.Context(), testQueueID)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := queueOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_CountMessages(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.ReadMessageCountOK
		expected.SetFake()

		count, err := queueOp(t, expected).CountMessages(t.Context(), testQueueID)

		require.NoError(t, err)
		assert.Equal(t, expected.SimpleMQ.Count, count)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).CountMessages(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_RotateAPIKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.RotateAPIKeyOK
		expected.SetFake()

		actual, err := queueOp(t, expected).RotateAPIKey(t.Context(), testQueueID)

		require.NoError(t, err)
		assert.Equal(t, expected.SimpleMQ.Apikey, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := queueOp(t, fakeBadRequest, http.StatusBadRequest).RotateAPIKey(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueOp_ClearMessages(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected queue.ClearQueueOK
		expected.SetFake()

		err := queueOp(t, expected).ClearMessages(t.Context(), testQueueID)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := queueOp(t, fakeBadRequest, http.StatusBadRequest).ClearMessages(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestQueueAPI(t *testing.T) {
	ctx, queueAPI := queueAPISetup(t)

	// CreateQueue
	resCreate, err := queueAPI.Create(ctx, queue.CreateQueueRequest{
		CommonServiceItem: queue.CreateQueueRequestCommonServiceItem{
			Name:        testQueueName,
			Description: queue.NewOptString("SDK-Test-Queueの概要"),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, testQueueName, resCreate.Status.QueueName)

	queueID := simplemq.GetQueueID(resCreate)

	// ListQueues
	resList, err := queueAPI.List(ctx)
	assert.NoError(t, err)
	found := false
	for _, q := range resList {
		if queueID == simplemq.GetQueueID(&q) {
			found = true
			assert.Equal(t, testQueueName, resCreate.Status.QueueName)
		}
	}
	assert.True(t, found, "Created queue not found in list")

	// ConfigQueue
	resConfig, err := queueAPI.Config(ctx, queueID, queue.ConfigQueueRequest{
		CommonServiceItem: queue.ConfigQueueRequestCommonServiceItem{
			Description: queue.NewOptString("SDK-Test-Queueの概要を変更"),
			Settings: queue.Settings{
				VisibilityTimeoutSeconds: 99,
				ExpireSeconds:            resCreate.Settings.ExpireSeconds,
			},
			Tags: []string{"tag1", "tag2"},
			Icon: queue.NewOptNilConfigQueueRequestCommonServiceItemIcon(queue.ConfigQueueRequestCommonServiceItemIcon{
				ID: queue.NewOptConfigQueueRequestCommonServiceItemIconID(queue.NewStringConfigQueueRequestCommonServiceItemIconID("112901627751")),
			}),
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, queue.VisibilityTimeoutSeconds(99), resConfig.Settings.VisibilityTimeoutSeconds)

	// ReadQueue
	resRead, err := queueAPI.Read(ctx, queueID)
	assert.NoError(t, err)
	assert.Equal(t, "SDK-Test-Queueの概要を変更", resRead.Description.Value)

	// GetMessageCount
	resMessageCount, err := queueAPI.CountMessages(ctx, queueID)
	assert.NoError(t, err)
	assert.Equal(t, 0, resMessageCount)

	// RotateAPIKey
	_, err = queueAPI.RotateAPIKey(ctx, queueID)
	assert.NoError(t, err)

	// ClearQueue
	err = queueAPI.ClearMessages(ctx, queueID)
	assert.NoError(t, err)

	// DeleteQueue
	err = queueAPI.Delete(ctx, queueID)
	require.NoError(t, err)
}
