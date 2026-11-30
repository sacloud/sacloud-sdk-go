// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package eventbus_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sacloud/sacloud-sdk-go/api/eventbus"
	v1 "github.com/sacloud/sacloud-sdk-go/api/eventbus/apis/v1"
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
		b, err := json.Marshal(v)
		require.NoError(t, err)
		_, err = w.Write(b)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, s ...int) (c *v1.Client) {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv))
	require.NoError(t, e)

	c, e = eventbus.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)
	testutil.PreCheckEnvsFunc("SAKURA_SIMPLE_NOTIFICATION_GROUP_ID")(t)

	client, err := eventbus.NewClient(&theClient)

	require.NoError(t, err)

	return client
}

func fakeBadRequest() map[string]any {
	return map[string]any{
		"is_fatal":   true,
		"status":     "400 bad request",
		"error_code": "400",
		"error_msg":  "bad request",
	}
}

var (
	pcSettings = v1.NewProcessConfigurationSettingsSettings(v1.ProcessConfigurationSettings{
		Destination: v1.ProcessConfigurationSettingsDestinationSimplenotification,
		Parameters:  "{}",
	})
	schedSettings = func() v1.Settings {
		var s v1.ScheduleSettings
		s.SetFake()
		s.StartsAt = v1.NewInt64ScheduleSettingsStartsAt(1730000000000)
		return v1.NewScheduleSettingsSettings(s)
	}()
	trigSettings = func() v1.Settings {
		var t v1.TriggerSettings
		t.SetFake()
		return v1.NewTriggerSettingsSettings(t)
	}()
)

func listResponse(items ...v1.CommonServiceItem) *v1.ListCommonServiceItemsOK {
	var r v1.ListCommonServiceItemsOK
	r.SetFake()
	r.SetCommonServiceItems(items)
	return &r
}

func readResponse(item v1.CommonServiceItem) *v1.ReadCommonServiceItemOK {
	var r v1.ReadCommonServiceItemOK
	r.SetFake()
	r.SetCommonServiceItem(item)
	return &r
}

func createResponse(item v1.CommonServiceItem) *v1.CreateCommonServiceItemCreated {
	var r v1.CreateCommonServiceItemCreated
	r.SetFake()
	r.SetCommonServiceItem(item)
	return &r
}

func updateResponse(item v1.CommonServiceItem) *v1.UpdateCommonServiceItemOK {
	var r v1.UpdateCommonServiceItemOK
	r.SetFake()
	r.SetCommonServiceItem(item)
	return &r
}

func deleteResponse(item v1.CommonServiceItem) *v1.DeleteCommonServiceItemOK {
	var r v1.DeleteCommonServiceItemOK
	r.SetFake()
	r.SetCommonServiceItem(item)
	return &r
}

// truncateTime strips sub-second precision from timestamps so that they
// survive a RFC3339 round-trip through the mocked HTTP layer.
func truncateTime(item v1.CommonServiceItem) v1.CommonServiceItem {
	item.CreatedAt = item.CreatedAt.Truncate(time.Second)
	item.ModifiedAt = item.ModifiedAt.Truncate(time.Second)
	return item
}

// jsonify round-trips the item through JSON so that it can be compared with
// decoded responses (e.g. timestamps lose their monotonic clock reading).
func jsonify(t *testing.T, item v1.CommonServiceItem) v1.CommonServiceItem {
	t.Helper()
	b, err := json.Marshal(item)
	require.NoError(t, err)
	var expected v1.CommonServiceItem
	require.NoError(t, json.Unmarshal(b, &expected))
	return expected
}

func createRequest(settings v1.Settings) v1.CreateCommonServiceItemRequest {
	return v1.CreateCommonServiceItemRequest{
		CommonServiceItem: v1.CreateCommonServiceItemRequestCommonServiceItem{
			Name:     "test item",
			Settings: settings,
			Tags:     []string{"tag1", "tag2"},
		},
	}
}

func updateRequest(settings v1.Settings) v1.UpdateCommonServiceItemRequest {
	return v1.UpdateCommonServiceItemRequest{
		CommonServiceItem: v1.UpdateCommonServiceItemRequestCommonServiceItem{
			Settings: v1.NewOptSettings(settings),
			Tags:     []string{"tag1", "tag2"},
		},
	}
}
