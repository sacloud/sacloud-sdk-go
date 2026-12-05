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
	"os"
	"reflect"
	"testing"

	simplenotification "github.com/sacloud/sacloud-sdk-go/api/simple-notification"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-notification/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func destinationOp(t *testing.T, v any, s ...int) simplenotification.DestinationAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplenotification.NewDestinationOp(MockedClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplenotification.NewDestinationOp(MockedClient(t, rv.Interface(), s...))
}

func TestDestinationOp_List(t *testing.T) {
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

		res, err := destinationOp(t, expected).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, &expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestDestinationOp_Create(t *testing.T) {
	request := v1.PostCommonServiceItemRequest{
		CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
			Name:        "test-destination-1",
			Description: "test-destination-description",
			Tags:        []string{"test"},
			Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
				CommonServiceItemDestinationSettings: v1.CommonServiceItemDestinationSettings{
					Type:  v1.CommonServiceItemDestinationSettingsTypeEmail,
					Value: "test@example.com",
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

		actual, err := destinationOp(t, expected, http.StatusCreated).Create(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestDestinationOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadCommonServiceItemOK
		expected.SetFake()
		expected.CommonServiceItem.SetCreatedAt(utcnow)
		expected.CommonServiceItem.SetModifiedAt(utcnow)
		expected.CommonServiceItem.SetTags(make([]string, 0))
		expected.CommonServiceItem.SetIcon(nilIcon)

		actual, err := destinationOp(t, expected).Read(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func TestDestinationOp_Update(t *testing.T) {
	request := v1.PutCommonServiceItemRequest{
		CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
			Name: "updated-destination",
			Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
				Set: true,
				Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
					Type: v1.CommonServiceItemDestinationSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemDestinationSettings: v1.CommonServiceItemDestinationSettings{
						Type:  v1.CommonServiceItemDestinationSettingsTypeEmail,
						Value: "test@example.com",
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

		actual, err := destinationOp(t, expected).Update(t.Context(), "112700051234", request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestDestinationOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.DeleteCommonServiceItemOK
		expected.SetFake()

		err := destinationOp(t, expected).Delete(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestDestinationOp_ReadStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.CheckDestinationStatusResponse
		expected.SetFake()
		expected.NotificationStatus.SetFake()
		expected.NotificationStatus.SetModifiedAt(utcnow)

		actual, err := destinationOp(t, expected).ReadStatus(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := destinationOp(t, fakeBadRequest, http.StatusBadRequest).ReadStatus(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func destinationAPISetup(t *testing.T) (ctx context.Context, api simplenotification.DestinationAPI) {
	ctx = t.Context()
	client := IntegratedClient(t)
	api = simplenotification.NewDestinationOp(client)

	return ctx, api
}

func TestDestinationOp(t *testing.T) {
	ctx, destinationAPI := destinationAPISetup(t)
	id := ""
	destName := "test-destination-1"
	description := "test-destination-description"
	tags := []string{"test"}
	mailAddress := os.Getenv("SAKURA_DESTINATION_TEST_MAILADDRESS")
	setting := v1.CommonServiceItemDestinationSettings{
		Type:  v1.CommonServiceItemDestinationSettingsTypeEmail,
		Value: mailAddress,
	}
	result := t.Run("Create", func(t *testing.T) {
		request := v1.PostCommonServiceItemRequest{
			CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
				Name:        destName,
				Description: description,
				Tags:        tags,
				Icon: v1.NilCommonServiceItemIcon{
					Null: false,
					Value: v1.CommonServiceItemIcon{
						ID: "112901627732", // Debian icon ID
					},
				},
				Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
					CommonServiceItemDestinationSettings: setting,
				},
			},
		}
		resp, err := destinationAPI.Create(ctx, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("DestinationOp.Create response: %+v", resp)
		id = resp.CommonServiceItem.ID
	})
	testutil.Cleanup(t, func(c context.Context) {
		if id != "" {
			err := destinationAPI.Delete(c, id)
			if err != nil {
				t.Errorf("unexpected error on cleanup: %v", err)
			}
			t.Log("DestinationOp.Delete succeeded on cleanup")
		}
	})

	if !result {
		t.Fatal("skipping rest of tests due to Create failure")
	}

	t.Run("List", func(t *testing.T) {
		resp, err := destinationAPI.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("DestinationOp.List response: %+v", resp)
	})
	t.Run("Read", func(t *testing.T) {
		resp, err := destinationAPI.Read(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("DestinationOp.Read response: %+v", resp)
	})
	t.Run("Update", func(t *testing.T) {
		destNameUpdate := "updated-destination"
		descriptionUpdate := "updated-description"
		tagsUpdate := []string{"updated"}

		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        destNameUpdate,
				Description: descriptionUpdate,
				Tags:        tagsUpdate,
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: true,
					Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
						Type: v1.CommonServiceItemDestinationSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
						CommonServiceItemDestinationSettings: v1.CommonServiceItemDestinationSettings{
							Type:     v1.CommonServiceItemDestinationSettingsTypeEmail,
							Value:    mailAddress,
							Disabled: v1.NewOptBool(true),
						},
					},
				},
			},
		}
		resp, err := destinationAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, destNameUpdate, resp.CommonServiceItem.Name, "destination name should be updated")
		require.Equal(t, descriptionUpdate, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdate, resp.CommonServiceItem.Tags, "tags should be updated")
		require.True(t, resp.CommonServiceItem.Settings.IsCommonServiceItemDestinationSettings())
		actualSetting := resp.CommonServiceItem.Settings.CommonServiceItemDestinationSettings
		require.Equal(t, v1.CommonServiceItemDestinationSettingsTypeEmail, actualSetting.Type)
		require.Equal(t, mailAddress, actualSetting.Value)
		require.True(t, actualSetting.Disabled.Value)
		read, err := destinationAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, resp.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("DestinationOp.Update response: %+v", resp)
	})
	t.Run("UpdatewithoutSetting", func(t *testing.T) {
		destNameUpdateWithoutSetting := "updated-destination-withoutSetting"
		descriptionUpdateWithoutSetting := "updated-description-withoutSetting"
		tagsUpdateWithoutSetting := []string{"updated-withoutSetting"}
		before, err := destinationAPI.Read(ctx, id)
		require.NoError(t, err)

		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        destNameUpdateWithoutSetting,
				Description: descriptionUpdateWithoutSetting,
				Tags:        tagsUpdateWithoutSetting,
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: false,
				},
			},
		}
		resp, err := destinationAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, destNameUpdateWithoutSetting, resp.CommonServiceItem.Name, "destination name should be updated")
		require.Equal(t, descriptionUpdateWithoutSetting, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdateWithoutSetting, resp.CommonServiceItem.Tags, "tags should be updated")
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := destinationAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("DestinationOp.UpdatewithoutSetting response: %+v", resp)
	})
	t.Run("ClearTags", func(t *testing.T) {
		before, err := destinationAPI.Read(ctx, id)
		require.NoError(t, err)
		require.NotEmpty(t, before.CommonServiceItem.Tags)
		resp, err := destinationAPI.Update(ctx, id, v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name: before.CommonServiceItem.Name, Description: before.CommonServiceItem.Description,
				Tags: []string{}, Icon: before.CommonServiceItem.Icon,
			},
		})
		require.NoError(t, err)
		require.Empty(t, resp.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := destinationAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Empty(t, read.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
	})
	t.Run("ReadStatus", func(t *testing.T) {
		resp, err := destinationAPI.ReadStatus(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("DestinationOp.GetStatus response: %+v", resp)
	})
	t.Run("Delete", func(t *testing.T) {
		err := destinationAPI.Delete(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		t.Log("DestinationOp.Delete succeeded")
		id = "" // prevent double delete in defer
	})
}
