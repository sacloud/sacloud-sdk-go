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
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/sacloud/sacloud-sdk-go/api/simplemq"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq/apis/v1/message"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq/apis/v1/queue"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func messageOp(t *testing.T, v any, s ...int) simplemq.MessageAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplemq.NewMessageOp(MockedMessageClient(t, nil, s...), testQueueName)
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplemq.NewMessageOp(MockedMessageClient(t, rv.Interface(), s...), testQueueName)
}

func TestMessageOp_Send(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected message.SendMessageOK
		expected.SetFake()
		// the faker generates IDs shorter than the schema's minimum length
		expected.Message.ID = message.MessageId("0193b878-1b25-7775-87f5-9c698206a7e7")

		actual, err := messageOp(t, expected).Send(t.Context(), "HelloSimpleMQ")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected.Message, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := messageOp(t, fakeMessageBadRequest, http.StatusBadRequest).Send(t.Context(), "")

		require.Error(t, err)
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestMessageOp_Receive(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected message.ReceiveMessageOK
		expected.SetFake()
		expected.SetMessages(make([]message.Message, 1))
		expected.Messages[0].SetFake()
		expected.Messages[0].ID = message.MessageId("0193b878-1b25-7775-87f5-9c698206a7e7")

		res, err := messageOp(t, expected).Receive(t.Context())

		require.NoError(t, err)
		assert.Equal(t, expected.Messages, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := messageOp(t, fakeMessageBadRequest, http.StatusBadRequest).Receive(t.Context())

		require.Error(t, err)
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestMessageOp_ExtendTimeout(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected message.ExtendMessageTimeoutOK
		expected.SetFake()
		expected.Message.ID = message.MessageId("0193b878-1b25-7775-87f5-9c698206a7e7")

		actual, err := messageOp(t, expected).ExtendTimeout(t.Context(), string(expected.Message.ID))

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected.Message, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := messageOp(t, fakeMessageBadRequest, http.StatusBadRequest).ExtendTimeout(t.Context(), "")

		require.Error(t, err)
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestMessageOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected message.DeleteMessageOK
		expected.SetFake()

		err := messageOp(t, expected).Delete(t.Context(), "0193b878-1b25-7775-87f5-9c698206a7e7")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := messageOp(t, fakeMessageBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestMessageAPI(t *testing.T) {
	ctx, queueAPI, messageAPI := messageAPISetup(t)

	resCreate, err := queueAPI.Create(ctx, queue.CreateQueueRequest{
		CommonServiceItem: queue.CreateQueueRequestCommonServiceItem{
			Name: testQueueName,
		},
	})
	require.NoError(t, err)
	queueID := simplemq.GetQueueID(resCreate)
	testutil.Cleanup(t, func(c context.Context) {
		err := queueAPI.Delete(c, queueID)
		if err != nil {
			t.Errorf("unexpected error on cleanup: %v", err)
		}
		t.Log("QueueAPI.Delete succeeded on cleanup")
	})

	// SendMessage
	resSend, err := messageAPI.Send(ctx, "HelloSimpleMQ")
	assert.NoError(t, err)
	assert.Equal(t, message.MessageContent("HelloSimpleMQ"), resSend.Content)

	// ReceiveMessage
	resReceive, err := messageAPI.Receive(ctx)
	assert.NoError(t, err)
	assert.NotEmpty(t, resReceive)
	assert.Equal(t, message.MessageContent("HelloSimpleMQ"), resReceive[0].Content)
	messageID := string(resReceive[0].ID)

	// ExtendMessageTimeout
	resExtend, err := messageAPI.ExtendTimeout(ctx, messageID)
	assert.NoError(t, err)
	timeBefore := time.UnixMilli(resReceive[0].VisibilityTimeoutAt)
	timeExtended := time.UnixMilli(resExtend.VisibilityTimeoutAt)
	assert.True(t, timeExtended.After(timeBefore))

	// DeleteMessage
	err = messageAPI.Delete(ctx, messageID)
	require.NoError(t, err)
}
