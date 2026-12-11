// Copyright 2026- The sacloud/simplemq-api-go Authors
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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq/apis/v1/message"
	"github.com/sacloud/sacloud-sdk-go/api/simplemq/apis/v1/queue"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

func mocker(t *testing.T, v any, s int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(s)
		if s == http.StatusNoContent {
			return
		}
		if v == nil {
			return
		}

		var b []byte
		if enc, ok := v.(interface{ Encode(*jx.Encoder) }); ok {
			// use the ogen-generated encoder so that fake values round-trip
			// through the generated decoder
			e := &jx.Encoder{}
			enc.Encode(e)
			b = e.Bytes()
		} else {
			var err error
			b, err = json.Marshal(v)
			require.NoError(t, err)
		}

		_, err := w.Write(b)
		require.NoError(t, err)
	}
}

func MockedQueueClient(t *testing.T, v any, s ...int) *queue.Client {
	s = append(s, http.StatusOK)

	sv := httptest.NewServer(mocker(t, v, s[0]))
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(
		saclient.WithTestServer(sv),
		saclient.WithForceAutomaticAuthentication(),
	)
	require.NoError(t, e)

	c, e := simplemq.NewQueueClientWithApiUrl(sv.URL, sa)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return c
}

func MockedMessageClient(t *testing.T, v any, s ...int) *message.Client {
	s = append(s, http.StatusOK)

	sv := httptest.NewServer(mocker(t, v, s[0]))
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv))
	require.NoError(t, e)

	c, e := simplemq.NewMessageClientWithApiUrl(sv.URL, "test-api-key", sa)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return c
}

func queueAPISetup(t *testing.T) (context.Context, simplemq.QueueAPI) {
	testutil.PreCheckEnvsFunc("SAKURA_ACCESS_TOKEN", "SAKURA_ACCESS_TOKEN_SECRET")(t)

	ctx := t.Context()
	client, err := simplemq.NewQueueClient(&theClient)
	require.NoError(t, err)

	return ctx, simplemq.NewQueueOp(client)
}

func messageAPISetup(t *testing.T) (context.Context, simplemq.QueueAPI, simplemq.MessageAPI) {
	testutil.PreCheckEnvsFunc("SAKURA_ACCESS_TOKEN", "SAKURA_ACCESS_TOKEN_SECRET")(t)

	ctx := t.Context()
	qClient, err := simplemq.NewQueueClient(&theClient)
	require.NoError(t, err)
	queueAPI := simplemq.NewQueueOp(qClient)

	// create a queue first, then rotate *its* API key; rotating a key of a
	// hardcoded queue ID would 404 on accounts that don't happen to own it,
	// and the key wouldn't work for the queue we test with anyway.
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

	apiKey, err := queueAPI.RotateAPIKey(ctx, queueID)
	require.NoError(t, err)

	client, err := simplemq.NewMessageClient(apiKey, &theClient)
	require.NoError(t, err)

	return ctx, queueAPI, simplemq.NewMessageOp(client, testQueueName)
}

const (
	// testQueueID is used only by mocked (httptest-based) tests, where any ID works.
	testQueueID = "112700051234"

	testQueueName = "SDK-Test-Queue"
)

// fakeBadRequest is a queue API-shaped error response body.
var fakeBadRequest = map[string]any{
	"is_fatal":   true,
	"status":     "400 Bad Request",
	"error_code": "bad_request",
	"error_msg":  "bad request",
}

// fakeMessageBadRequest is a message API-shaped error response body.
var fakeMessageBadRequest = map[string]any{
	"code":    400,
	"message": "bad request",
}

var fakeQueueItem = func() queue.CommonServiceItem {
	var utcnow = time.Now().UTC().Truncate(time.Second)

	var settings queue.Settings
	settings.SetFake()
	settings.VisibilityTimeoutSeconds = queue.VisibilityTimeoutSeconds(5)
	settings.ExpireSeconds = queue.ExpireSeconds(60)

	var item queue.CommonServiceItem
	item.SetFake()
	item.SetCreatedAt(utcnow)
	item.SetModifiedAt(utcnow)
	item.SetSettings(settings)
	item.SetTags(make([]string, 0))

	return item
}()
