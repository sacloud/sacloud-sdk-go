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
	"fmt"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	simplenotification "github.com/sacloud/sacloud-sdk-go/api/simple-notification"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-notification/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func groupOp(t *testing.T, v any, s ...int) simplenotification.GroupAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplenotification.NewGroupOp(MockedClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplenotification.NewGroupOp(MockedClient(t, rv.Interface(), s...))
}

func TestGroupOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var item v1.CommonServiceItem
		item.SetFake()
		item.SetCreatedAt(utcnow)
		item.SetModifiedAt(utcnow)
		item.SetTags(make([]string, 0))
		item.SetIcon(nilIcon)

		var expected v1.ListCommonServiceItemsResponse
		expected.SetFake()
		expected.SetCommonServiceItems([]v1.CommonServiceItem{item})

		res, err := groupOp(t, expected).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, &expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestGroupOp_Create(t *testing.T) {
	request := v1.PostCommonServiceItemRequest{
		CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
			Name:        "test-group-1",
			Description: "test-group-description",
			Tags:        []string{"test"},
			Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
				CommonServiceItemGroupSettings: v1.CommonServiceItemGroupSettings{
					Destinations: []string{"112700051234"},
				},
			},
		},
	}

	t.Run("201", func(t *testing.T) {
		var expected v1.CreateCommonServiceItemCreated
		expected.SetFake()
		expected.CommonServiceItem.SetCreatedAt(utcnow)
		expected.CommonServiceItem.SetModifiedAt(utcnow)
		expected.CommonServiceItem.SetTags(make([]string, 0))
		expected.CommonServiceItem.SetIcon(nilIcon)

		actual, err := groupOp(t, expected, http.StatusCreated).Create(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestGroupOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadCommonServiceItemOK
		expected.SetFake()
		expected.CommonServiceItem.SetCreatedAt(utcnow)
		expected.CommonServiceItem.SetModifiedAt(utcnow)
		expected.CommonServiceItem.SetTags(make([]string, 0))
		expected.CommonServiceItem.SetIcon(nilIcon)

		actual, err := groupOp(t, expected).Read(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func TestGroupOp_Update(t *testing.T) {
	request := v1.PutCommonServiceItemRequest{
		CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
			Name: "updated-group",
			Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
				Set: true,
				Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
					Type: v1.CommonServiceItemGroupSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemGroupSettings: v1.CommonServiceItemGroupSettings{
						Destinations: []string{"112700051234"},
					},
				},
			},
		},
	}

	t.Run("200", func(t *testing.T) {
		var expected v1.UpdateCommonServiceItemOK
		expected.SetFake()
		expected.CommonServiceItem.SetCreatedAt(utcnow)
		expected.CommonServiceItem.SetModifiedAt(utcnow)
		expected.CommonServiceItem.SetTags(make([]string, 0))
		expected.CommonServiceItem.SetIcon(nilIcon)

		actual, err := groupOp(t, expected).Update(t.Context(), "112700051234", request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestGroupOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.DeleteCommonServiceItemOK
		expected.SetFake()

		err := groupOp(t, expected).Delete(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := groupOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestGroupOp_SendMessage(t *testing.T) {
	request := v1.SendNotificationRequest{Message: "test message"}

	t.Run("202", func(t *testing.T) {
		var expected v1.SendNotificationResponse
		expected.SetFake()

		actual, err := groupOp(t, expected, http.StatusAccepted).SendMessage(t.Context(), "112700051234", request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := groupOp(t, fakeBadRequest, http.StatusBadRequest).SendMessage(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func groupAPISetup(t *testing.T) (ctx context.Context, api simplenotification.GroupAPI, history simplenotification.HistoryAPI) {
	ctx = t.Context()
	client := IntegratedClient(t)
	api = simplenotification.NewGroupOp(client)
	history = simplenotification.NewHistoryOp(client)

	return ctx, api, history
}

func TestGroupOp(t *testing.T) {
	ctx, groupAPI, historyAPI := groupAPISetup(t)

	id := "" // set your pre-created group ID here
	groupname := "test-group-1"
	description := "test-group-description"
	tags := []string{"test"}
	destinationID := os.Getenv("SAKURA_DESTINATION_TEST_ID")

	result := t.Run("Create", func(t *testing.T) {
		request := v1.PostCommonServiceItemRequest{
			CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
				Name:        groupname,
				Description: description,
				Tags:        tags,
				Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
					Type: v1.CommonServiceItemGroupSettingsPostCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemGroupSettings: v1.CommonServiceItemGroupSettings{
						Destinations: []string{destinationID},
						Disabled:     v1.NewOptBool(true),
					},
				},
			},
		}
		resp, err := groupAPI.Create(ctx, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("GroupOp.Create response: %+v", resp)
		id = resp.CommonServiceItem.ID
	})
	testutil.Cleanup(t, func(c context.Context) {
		if id != "" {
			err := groupAPI.Delete(c, id)
			assert.NoError(t, err)
			if err == nil {
				t.Log("GroupOp.Delete succeeded on cleanup")
			}
		}
	})

	if !result {
		t.Fatal("skipping rest of tests due to Create failure")
	}

	t.Run("List", func(t *testing.T) {
		resp, err := groupAPI.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("GroupOp.List response: %+v", resp)
	})
	t.Run("Read", func(t *testing.T) {
		resp, err := groupAPI.Read(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("GroupOp.Read response: %+v", resp)
	})
	t.Run("Update", func(t *testing.T) {
		groupnameUpdate := "updated-group"
		descriptionUpdate := "updated-description"
		tagsUpdate := []string{"updated"}
		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        groupnameUpdate,
				Description: descriptionUpdate,
				Tags:        tagsUpdate,
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: true,
					Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
						Type: v1.CommonServiceItemGroupSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
						CommonServiceItemGroupSettings: v1.CommonServiceItemGroupSettings{
							Destinations: []string{destinationID},
							Disabled:     v1.NewOptBool(false),
						},
					},
				},
			},
		}
		resp, err := groupAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, groupnameUpdate, resp.CommonServiceItem.Name, "group name should be updated")
		require.Equal(t, descriptionUpdate, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdate, resp.CommonServiceItem.Tags, "tags should be updated")
		require.True(t, resp.CommonServiceItem.Settings.IsCommonServiceItemGroupSettings())
		actualSetting := resp.CommonServiceItem.Settings.CommonServiceItemGroupSettings
		require.Equal(t, []string{destinationID}, actualSetting.Destinations)
		require.False(t, actualSetting.Disabled.Value)
		read, err := groupAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, resp.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("GroupOp.Update response: %+v", resp)
	})
	t.Run("UpdatewithoutSetting", func(t *testing.T) {
		groupnameUpdatewithoutSetting := "updated-group-withoutSetting"
		descriptionUpdatewithoutSetting := "updated-description-withoutSetting"
		tagsUpdatewithoutSetting := []string{"updated-withoutSetting"}
		before, err := groupAPI.Read(ctx, id)
		require.NoError(t, err)

		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        groupnameUpdatewithoutSetting,
				Description: descriptionUpdatewithoutSetting,
				Tags:        tagsUpdatewithoutSetting,
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: false,
				},
			},
		}
		resp, err := groupAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, groupnameUpdatewithoutSetting, resp.CommonServiceItem.Name, "group name should be updated")
		require.Equal(t, descriptionUpdatewithoutSetting, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdatewithoutSetting, resp.CommonServiceItem.Tags, "tags should be updated")
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := groupAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("GroupOp.UpdatewithoutSetting response: %+v", resp)
	})
	t.Run("ClearTags", func(t *testing.T) {
		before, err := groupAPI.Read(ctx, id)
		require.NoError(t, err)
		require.NotEmpty(t, before.CommonServiceItem.Tags)
		resp, err := groupAPI.Update(ctx, id, v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name: before.CommonServiceItem.Name, Description: before.CommonServiceItem.Description,
				Tags: []string{}, Icon: before.CommonServiceItem.Icon,
			},
		})
		require.NoError(t, err)
		require.Empty(t, resp.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := groupAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Empty(t, read.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
	})
	t.Run("SendMessage", func(t *testing.T) {
		request := v1.SendNotificationRequest{
			Message: testutil.RandomName("test message from GroupOp.SendMessage-", 16, testutil.CharSetAlphaNum),
		}

		resp, err := groupAPI.SendMessage(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("GroupOp.SendMessage response: %+v", resp)
		require.True(t, resp.IsOk, "notification must be accepted")
		waitCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		require.NoError(t, waitForNotification(waitCtx, historyAPI, id, destinationID, request.Message, time.Second))
	})
	t.Run("Delete", func(t *testing.T) {
		err := groupAPI.Delete(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		t.Log("GroupOp.Delete succeeded")
		id = "" // prevent double delete in defer
	})
}

func waitForNotification(ctx context.Context, history simplenotification.HistoryAPI, groupID, destinationID, message string, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		res, err := history.List(ctx)
		if err != nil {
			return fmt.Errorf("read notification history while waiting for delivery: %w", err)
		}
		found := false
		pending := false
		var failure error
		for _, item := range res.NotificationHistories {
			if item.Message.Body != message {
				continue
			}
			for _, status := range item.Statuses {
				if status.GroupID != groupID || status.DestinationID != destinationID {
					continue
				}
				found = true
				switch status.Status {
				case v1.NotificationStatusStatus0, v1.NotificationStatusStatus1:
					pending = true
				case v1.NotificationStatusStatus2:
				case v1.NotificationStatusStatus3, v1.NotificationStatusStatus9:
					failure = fmt.Errorf("notification did not send: status %d: %s", status.Status, status.ErrorInfo)
				default:
					return fmt.Errorf("unexpected notification status %d", status.Status)
				}
			}
		}
		if found && !pending {
			return failure
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for notification to finish (history found: %t): %w", found, ctx.Err())
		case <-ticker.C:
		}
	}
}
