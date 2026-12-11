// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package dedicatedstorage_test

import (
	"net/http"
	"testing"
	"time"

	dedicatedstorage "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage"
	v1 "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiskOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := dedicatedstorage.NewDiskOp(c)
	require.NotNil(t, op)
}

func diskOp(t *testing.T, v any, s ...int) dedicatedstorage.DiskAPI {
	return dedicatedstorage.NewDiskOp(MockedClient(t, &v, s...))
}

func fakeSnapshot() *v1.DiskSnapshot {
	var item v1.DiskSnapshot
	item.SetFake()
	// ogen decodes CreatedAt with second precision; align the fake with it.
	item.CreatedAt = item.CreatedAt.Truncate(time.Second)
	return &item
}

func TestDiskCreateSnapshot(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v1.DiskSnapshotResponse
		resBody.SetFake()
		resBody.DiskSnapshot = *fakeSnapshot()
		expected := jsonify(t, resBody.DiskSnapshot)

		req := v1.CreateSnapshotRequest{}
		req.SetFake()

		res, err := diskOp(t, &resBody, http.StatusCreated).CreateSnapshot(t.Context(), 1, &req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateSnapshotRequest{}
		req.SetFake()

		_, err := diskOp(t, fakeBadRequest, http.StatusBadRequest).CreateSnapshot(t.Context(), 1, &req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDiskListSnapshots(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DiskSnapshotsListResponse
		resBody.SetFake()
		resBody.DiskSnapshots = []v1.DiskSnapshot{*fakeSnapshot()}
		expected := jsonify(t, resBody.DiskSnapshots)

		res, err := diskOp(t, &resBody).ListSnapshots(t.Context(), 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, res.DiskSnapshots)
	})

	t.Run("400", func(t *testing.T) {
		_, err := diskOp(t, fakeBadRequest, http.StatusBadRequest).ListSnapshots(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDiskUpdateSnapshot(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DiskSnapshotResponse
		resBody.SetFake()
		resBody.DiskSnapshot = *fakeSnapshot()
		expected := jsonify(t, resBody.DiskSnapshot)

		req := v1.UpdateSnapshotRequest{}
		req.SetFake()

		res, err := diskOp(t, &resBody).UpdateSnapshot(t.Context(), 1, 2, &req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateSnapshotRequest{}
		req.SetFake()

		_, err := diskOp(t, fakeBadRequest, http.StatusBadRequest).UpdateSnapshot(t.Context(), 1, 2, &req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDiskDeleteSnapshot(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := diskOp(t, nil).DeleteSnapshot(t.Context(), 1, 2)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := diskOp(t, fakeBadRequest, http.StatusBadRequest).DeleteSnapshot(t.Context(), 1, 2)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDiskRestoreFromSnapshot(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		err := diskOp(t, nil, http.StatusAccepted).RestoreFromSnapshot(t.Context(), 1, 2)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := diskOp(t, fakeBadRequest, http.StatusBadRequest).RestoreFromSnapshot(t.Context(), 1, 2)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDiskExpand(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		req := v1.ExpandDiskRequest{}
		req.SetFake()

		err := diskOp(t, nil, http.StatusAccepted).Expand(t.Context(), 1, &req)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.ExpandDiskRequest{}
		req.SetFake()

		err := diskOp(t, fakeBadRequest, http.StatusBadRequest).Expand(t.Context(), 1, &req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
