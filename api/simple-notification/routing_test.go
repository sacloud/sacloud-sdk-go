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

func routingOp(t *testing.T, v any, s ...int) simplenotification.RoutingAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return simplenotification.NewRoutingOp(MockedClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return simplenotification.NewRoutingOp(MockedClient(t, rv.Interface(), s...))
}

func TestRoutingOp_List(t *testing.T) {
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

		res, err := routingOp(t, expected).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, &expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestRoutingOp_Create(t *testing.T) {
	request := v1.PostCommonServiceItemRequest{
		CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
			Name:        "test-routing-1",
			Description: "test-routing-description",
			Tags:        []string{"test"},
			Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
				CommonServiceItemRoutingSettings: v1.CommonServiceItemRoutingSettings{
					MatchLabels: []v1.CommonServiceItemRoutingSettingsMatchLabelsItem{
						{Name: "environment", Value: "test"},
					},
					SourceID:      "112700051235",
					TargetGroupID: "112700051234",
					PriorityRank:  1,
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

		actual, err := routingOp(t, expected, http.StatusCreated).Create(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestRoutingOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadCommonServiceItemOK
		expected.SetFake()
		expected.CommonServiceItem.SetCreatedAt(utcnow)
		expected.CommonServiceItem.SetModifiedAt(utcnow)
		expected.CommonServiceItem.SetTags(make([]string, 0))
		expected.CommonServiceItem.SetIcon(nilIcon)

		actual, err := routingOp(t, expected).Read(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "badidea")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func TestRoutingOp_Update(t *testing.T) {
	request := v1.PutCommonServiceItemRequest{
		CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
			Name: "updated-routing",
			Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
				Set: true,
				Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
					Type: v1.CommonServiceItemRoutingSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemRoutingSettings: v1.CommonServiceItemRoutingSettings{
						MatchLabels: []v1.CommonServiceItemRoutingSettingsMatchLabelsItem{
							{Name: "environment", Value: "test"},
						},
						SourceID:      "112700051235",
						TargetGroupID: "112700051234",
						PriorityRank:  1,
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

		actual, err := routingOp(t, expected).Update(t.Context(), "112700051234", request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestRoutingOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.DeleteCommonServiceItemOK
		expected.SetFake()

		err := routingOp(t, expected).Delete(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := routingOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestRoutingOp_Reorder(t *testing.T) {
	request := v1.ReorderNotificationRoutingRequest{
		Orders: []v1.ReorderNotificationRoutingRequestOrdersItem{
			{RoutingID: "112700051234", PriorityRank: 1},
		},
	}

	t.Run("202", func(t *testing.T) {
		var expected v1.ReorderNotificationRoutingAccepted
		expected.SetFake()

		actual, err := routingOp(t, expected, http.StatusAccepted).Reorder(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).Reorder(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestRoutingOp_ListSource(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListNotificationSourcesResponse
		expected.SetFake()
		expected.SetSources(make([]v1.ListNotificationSourcesResponseSourcesItem, 0))

		actual, err := routingOp(t, expected).ListSource(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routingOp(t, fakeBadRequest, http.StatusBadRequest).ListSource(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func routingAPISetup(t *testing.T) (ctx context.Context, api simplenotification.RoutingAPI) {
	ctx = t.Context()
	client := IntegratedClient(t)
	api = simplenotification.NewRoutingOp(client)

	return ctx, api
}

func TestRoutingOp(t *testing.T) {
	ctx, routingAPI := routingAPISetup(t)
	id := "" // set created routing ID
	routingName := "test-routing-1"
	description := "test-routing-description"
	tags := []string{"test"}
	testLabel := os.Getenv("SAKURA_ROUTING_TEST_LABEL")
	testLabelValue := os.Getenv("SAKURA_ROUTING_TEST_LABELVAL")
	testSourceID := os.Getenv("SAKURA_ROUTING_TEST_SOURCEID")
	testTargetGroupID := os.Getenv("SAKURA_ROUTING_TEST_TARGETGROUPID")
	setting := v1.CommonServiceItemRoutingSettings{
		MatchLabels: []v1.CommonServiceItemRoutingSettingsMatchLabelsItem{
			{Name: testLabel, Value: testLabelValue},
		},
		SourceID:      testSourceID,
		TargetGroupID: testTargetGroupID,
		// Although it is necessary to set PriorityRank,
		// PriorityRank is determined from the routing information set on the service side.
		// If you set PriorityRank, use Reorder API to change the order after creation.
		PriorityRank: 1,
	}
	result := t.Run("Create", func(t *testing.T) {
		request := v1.PostCommonServiceItemRequest{
			CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
				Name:        routingName,
				Description: description,
				Tags:        tags,
				Icon: v1.NilCommonServiceItemIcon{
					Null: false,
					Value: v1.CommonServiceItemIcon{
						ID: "112901627732", // debian icon ID
					},
				},
				Provider: v1.PostCommonServiceItemRequestCommonServiceItemProvider{
					Class: v1.PostCommonServiceItemRequestCommonServiceItemProviderClassSaknoticerouting,
				},
				Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
					Type:                             v1.CommonServiceItemRoutingSettingsPostCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemRoutingSettings: setting,
				},
			},
		}
		resp, err := routingAPI.Create(ctx, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.Create response: %+v", resp)
		id = resp.CommonServiceItem.ID
	})
	testutil.Cleanup(t, func(c context.Context) {
		if id != "" {
			err := routingAPI.Delete(c, id)
			if err != nil {
				t.Fatalf("unexpected error on cleanup: %v", err)
			}
			t.Log("RoutingOp.Delete succeeded on cleanup")
		}
	})

	if !result {
		t.Fatal("skipping rest of tests due to Create failure")
	}

	t.Run("List", func(t *testing.T) {
		resp, err := routingAPI.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.List response: %+v", resp)
	})
	t.Run("Read", func(t *testing.T) {
		resp, err := routingAPI.Read(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.Read response: %+v", resp)
	})
	t.Run("Update", func(t *testing.T) {
		routingNameUpdate := "updated-routing"
		descriptionUpdate := "updated-description"
		tagsUpdate := []string{"updated"}
		updateSetting := v1.CommonServiceItemRoutingSettings{
			MatchLabels: []v1.CommonServiceItemRoutingSettingsMatchLabelsItem{
				{Name: testLabel, Value: "sdk-test-updated"},
			},
			SourceID:      testSourceID,
			TargetGroupID: testTargetGroupID,
			// Although it is necessary to set PriorityRank,
			// PriorityRank can't be updated, so not set here (if want to update, use Reorder API)
			PriorityRank: 1,
		}
		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        routingNameUpdate,
				Description: descriptionUpdate,
				Tags:        tagsUpdate,
				Icon: v1.NilCommonServiceItemIcon{
					Null: true,
				},
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: true,
					Value: v1.PutCommonServiceItemRequestCommonServiceItemSettings{
						Type:                             v1.CommonServiceItemRoutingSettingsPutCommonServiceItemRequestCommonServiceItemSettings,
						CommonServiceItemRoutingSettings: updateSetting,
					},
				},
			},
		}
		resp, err := routingAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, routingNameUpdate, resp.CommonServiceItem.Name, "routing name should be updated")
		require.Equal(t, descriptionUpdate, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdate, resp.CommonServiceItem.Tags, "tags should be updated")
		require.True(t, resp.CommonServiceItem.Settings.IsCommonServiceItemRoutingSettings())
		actualSetting := resp.CommonServiceItem.Settings.CommonServiceItemRoutingSettings
		require.Equal(t, updateSetting.MatchLabels, actualSetting.MatchLabels)
		require.Equal(t, updateSetting.SourceID, actualSetting.SourceID)
		require.Equal(t, updateSetting.TargetGroupID, actualSetting.TargetGroupID)
		read, err := routingAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, resp.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("RoutingOp.Update response: %+v", resp)
	})
	t.Run("UpdateWithoutSetting", func(t *testing.T) {
		routingNameUpdateWithoutSetting := "updated-routing-withoutSetting"
		descriptionUpdateWithoutSetting := "updated-description-withoutSetting"
		tagsUpdateWithoutSetting := []string{"updated-withoutSetting"}
		before, err := routingAPI.Read(ctx, id)
		require.NoError(t, err)
		request := v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name:        routingNameUpdateWithoutSetting,
				Description: descriptionUpdateWithoutSetting,
				Tags:        tagsUpdateWithoutSetting,
				Icon: v1.NilCommonServiceItemIcon{
					Null: false,
					Value: v1.CommonServiceItemIcon{
						ID: "0", // erase icon
					},
				},
				Settings: v1.OptPutCommonServiceItemRequestCommonServiceItemSettings{
					Set: false,
				},
			},
		}
		resp, err := routingAPI.Update(ctx, id, request)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		require.Equal(t, routingNameUpdateWithoutSetting, resp.CommonServiceItem.Name, "routing name should be updated")
		require.Equal(t, descriptionUpdateWithoutSetting, resp.CommonServiceItem.Description, "description should be updated")
		require.Equal(t, tagsUpdateWithoutSetting, resp.CommonServiceItem.Tags, "tags should be updated")
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := routingAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
		t.Logf("RoutingOp.UpdateWithoutSetting response: %+v", resp)
	})
	t.Run("ClearTags", func(t *testing.T) {
		before, err := routingAPI.Read(ctx, id)
		require.NoError(t, err)
		require.NotEmpty(t, before.CommonServiceItem.Tags)
		resp, err := routingAPI.Update(ctx, id, v1.PutCommonServiceItemRequest{
			CommonServiceItem: v1.PutCommonServiceItemRequestCommonServiceItem{
				Name: before.CommonServiceItem.Name, Description: before.CommonServiceItem.Description,
				Tags: []string{}, Icon: before.CommonServiceItem.Icon,
			},
		})
		require.NoError(t, err)
		require.Empty(t, resp.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, resp.CommonServiceItem.Settings)
		read, err := routingAPI.Read(ctx, id)
		require.NoError(t, err)
		require.Empty(t, read.CommonServiceItem.Tags)
		require.Equal(t, before.CommonServiceItem.Settings, read.CommonServiceItem.Settings)
	})
	t.Run("Reorder", func(t *testing.T) {
		secondCreateRequest := v1.PostCommonServiceItemRequest{
			CommonServiceItem: v1.PostCommonServiceItemRequestCommonServiceItem{
				Name:        "test-routing-2",
				Description: "test-routing-description-2",
				Tags:        tags,
				Provider: v1.PostCommonServiceItemRequestCommonServiceItemProvider{
					Class: v1.PostCommonServiceItemRequestCommonServiceItemProviderClassSaknoticerouting,
				},
				Settings: v1.PostCommonServiceItemRequestCommonServiceItemSettings{
					Type:                             v1.CommonServiceItemRoutingSettingsPostCommonServiceItemRequestCommonServiceItemSettings,
					CommonServiceItemRoutingSettings: setting,
				},
			},
		}
		createResp, err := routingAPI.Create(ctx, secondCreateRequest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if createResp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.Create (for Reorder) response: %+v", createResp)
		defer func() {
			err := routingAPI.Delete(ctx, createResp.CommonServiceItem.ID)
			if err != nil {
				t.Fatalf("unexpected error on cleanup: %v", err)
			}
			t.Log("RoutingOp.Delete (for Reorder) succeeded on cleanup")
		}()
		firstPriorityRank := 3
		secondPriorityRank := 4
		reorderRequest := v1.ReorderNotificationRoutingRequest{
			Orders: []v1.ReorderNotificationRoutingRequestOrdersItem{
				{
					RoutingID:    id,
					PriorityRank: firstPriorityRank,
				},
				{
					RoutingID:    createResp.CommonServiceItem.ID,
					PriorityRank: secondPriorityRank,
				},
			},
		}
		resp, err := routingAPI.Reorder(ctx, reorderRequest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.Reorder response: %+v", resp)

		listResp, err := routingAPI.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if listResp == nil {
			t.Fatal("expected response but got nil")
		}
		var firstRouting, secondRouting *v1.CommonServiceItem
		for _, item := range listResp.CommonServiceItems {
			if item.ID == id {
				firstRouting = &item
			}
			if item.ID == createResp.CommonServiceItem.ID {
				secondRouting = &item
			}
		}
		if firstRouting == nil || secondRouting == nil {
			t.Fatal("could not find created routings in list response")
		}
		require.Equal(t, firstPriorityRank, firstRouting.Settings.CommonServiceItemRoutingSettings.PriorityRank, "first routing's priority rank should be updated")
		require.Equal(t, secondPriorityRank, secondRouting.Settings.CommonServiceItemRoutingSettings.PriorityRank, "second routing's priority rank should be updated")
	})
	t.Run("ListSource", func(t *testing.T) {
		resp, err := routingAPI.ListSource(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil {
			t.Fatal("expected response but got nil")
		}
		t.Logf("RoutingOp.ListSource response: %+v", resp)
	})

	t.Run("Delete", func(t *testing.T) {
		err := routingAPI.Delete(ctx, id)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		t.Log("RoutingOp.Delete succeeded")
		id = "" // prevent double delete in defer
	})
}
