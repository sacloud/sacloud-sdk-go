// Copyright 2026- The sacloud/apprun-dedicated-api-go authors
// SPDX-License-Identifier: Apache-2.0

package workernode_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/google/uuid"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	. "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/workernode"
	apprun_test "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v interface{ Encode(*jx.Encoder) }, s ...int) (assert *require.Assertions, api WorkerNodeAPI) {
	assert = require.New(t)
	c, e := apprun_test.NewTestClient(t, v, s...)
	assert.NoError(e)
	api = NewWorkerNodeOp(c, v1.ClusterID(uuid.New()), v1.AutoScalingGroupID(uuid.New()))

	return
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		next := v1.WorkerNodeID(uuid.New())
		var expected v1.ListWorkerNodesResponse
		expected.SetFake()
		expected.NextCursor.SetTo(next)
		expected.SetWorkerNodes(make([]v1.WorkerNodeSummary, 3))
		for i := 0; i < len(expected.GetWorkerNodes()); i++ {
			var node v1.WorkerNodeSummary
			node.SetFake()
			node.SetNetworkInterfaces([]v1.WorkerNodeNetworkInterface{})
			node.SetCreated(apprun_test.FakeTime())
			expected.WorkerNodes[i] = node
		}
		assert, api := setup(t, &expected)

		actual, cursor, err := api.List(t.Context(), 10, nil)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.NotNil(cursor)
		assert.Len(actual, 3)
		assert.Equal(expected.GetWorkerNodes(), actual)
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

func TestRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadWorkerNodeResponse
		var node v1.WorkerNode
		node.SetFake()
		id := node.GetWorkerNodeID()
		expected.SetWorkerNode(node)

		assert, api := setup(t, &expected)

		actual, err := api.Read(t.Context(), id)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(id, actual.WorkerNodeID)
	})

	t.Run("404", func(t *testing.T) {
		var expected v1.Error
		expected.SetFake()
		expected.SetStatus(http.StatusNotFound)
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		id := v1.WorkerNodeID(uuid.New())
		actual, err := api.Read(t.Context(), id)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		id := v1.WorkerNodeID(uuid.New())
		err := api.Update(t.Context(), id, true)

		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var expected v1.Error
		expected.SetFake()
		expected.SetStatus(http.StatusNotFound)
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		id := v1.WorkerNodeID(uuid.New())
		err := api.Update(t.Context(), id, false)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.True(saclient.IsNotFoundError(err))
	})
}

// There is no TestIntegrated()
// Worker Node Integration tests are included in AutoScalingGroupOp's TestIntegrated()
