// Copyright 2026- The sacloud/apprun-dedicated-api-go authors
// SPDX-License-Identifier: Apache-2.0

package autoscalinggroup_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/autoscalinggroup"
	"github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/service_class"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	apprun_test "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v interface{ Encode(*jx.Encoder) }, s ...int) (assert *require.Assertions, api AutoScalingGroupAPI) {
	cid := v1.ClusterID(uuid.New())
	assert = require.New(t)
	c, e := apprun_test.NewTestClient(t, v, s...)
	assert.NoError(e)
	api = NewAutoScalingGroupOp(c, cid)

	return
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		next := v1.AutoScalingGroupID(uuid.New())
		var expected v1.ListAutoScalingGroupsResponse
		expected.SetFake()
		expected.NextCursor.SetTo(next)
		expected.SetAutoScalingGroups(make([]v1.ReadAutoScalingGroup, 3))
		for i := 0; i < len(expected.GetAutoScalingGroups()); i++ {
			expected.AutoScalingGroups[i] = apprun_test.FakeAutoScalingGroup()
		}
		assert, api := setup(t, &expected)

		actual, cursor, err := api.List(t.Context(), 10, nil)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.NotNil(cursor)
		assert.Equal(expected.GetAutoScalingGroups(), actual)
	})

	t.Run("403", func(t *testing.T) {
		expected := apprun_test.Fake403Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		actual, cursor, err := api.List(t.Context(), 0, nil)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Nil(cursor)
		assert.False(saclient.IsNotFoundError(err))
	})
}

func TestCreate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.CreateAutoScalingGroupResponse
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Create(t.Context(), CreateParams{
			Name:                   "test-asg",
			Zone:                   "is1a",
			NameServers:            []v1.Ipv4{"133.242.0.3"},
			WorkerServiceClassPath: "/is1a/server/1/core-2-2",
			MinNodes:               1,
			MaxNodes:               3,
			Interfaces: []NodeInterface{{
				InterfaceIndex: 0,
				Upstream:       "shared",
				IpPool:         []v1.IpRange{},
				NetmaskLen:     new(int16(24)),
				DefaultGateway: new("192.168.1.1"),
				PacketFilterID: new("filter-id"),
				ConnectsToLB:   true,
			}},
		})

		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(expected.GetAutoScalingGroup(), *actual)
	})

	t.Run("400", func(t *testing.T) {
		expected := apprun_test.Fake400Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		actual, err := api.Create(t.Context(), CreateParams{
			Name:                   "test-asg",
			WorkerServiceClassPath: "/is1a/server/1/core-2-2",
			MinNodes:               1,
			MaxNodes:               3,
			Interfaces: []NodeInterface{{
				InterfaceIndex: 0,
				Upstream:       "shared",
			}},
		})

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.False(saclient.IsNotFoundError(err))
	})
}

func TestRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadAutoScalingGroupResponse
		fake := apprun_test.FakeAutoScalingGroup()
		id := fake.AutoScalingGroupID
		expected.SetAutoScalingGroup(fake)

		assert, api := setup(t, &expected)

		actual, err := api.Read(t.Context(), id)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(id, actual.AutoScalingGroupID)
	})

	t.Run("404", func(t *testing.T) {
		var expected v1.Error
		expected.SetFake()
		expected.SetStatus(http.StatusNotFound)
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		id := v1.AutoScalingGroupID(uuid.New())
		actual, err := api.Read(t.Context(), id)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		id := v1.AutoScalingGroupID(uuid.New())
		err := api.Delete(t.Context(), id)

		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var expected v1.Error
		expected.SetFake()
		expected.SetStatus(http.StatusNotFound)
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		id := v1.AutoScalingGroupID(uuid.New())
		err := api.Delete(t.Context(), id)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestIntegrated(t *testing.T) {
	assert, client := apprun_test.IntegratedClient(t)
	cid, deleter := apprun_test.IntegratedCluster(t.Context(), assert, client)
	super.Cleanup(t, deleter)

	api := NewAutoScalingGroupOp(client, cid)
	assert.NotNil(api)

	svc := service_class.NewServiceClassOp(client)
	assert.NotNil(svc)

	t.Run("Create", func(t *testing.T) {
		asgID, deleter := apprun_test.IntegratedAsg(t.Context(), assert, client, cid)
		// worker node drain takes minutes; the default 5.5s grace is far too short
		super.Cleanup(t, deleter, 10*time.Minute)

		t.Run("List", func(t *testing.T) {
			list := apprun_test.RepeatedList(func(cursor *v1.AutoScalingGroupID) (res []v1.ReadAutoScalingGroup, next *v1.AutoScalingGroupID) {
				res, next, err := api.List(t.Context(), 10, cursor)
				assert.NoError(err)
				return
			})
			assert.NotEmpty(list)
		})

		t.Run("Read", func(t *testing.T) {
			actual, err := api.Read(t.Context(), asgID)
			assert.NoError(err)
			assert.NotNil(actual)
			assert.Equal(asgID, actual.AutoScalingGroupID)
		})
	})
}
