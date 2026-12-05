// Copyright 2025- The sacloud/iam-api-go Authors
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

package folder_test

import (
	"context"
	"net/http"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/iam/apis/folder"
	v1 "github.com/sacloud/sacloud-sdk-go/api/iam/apis/v1"
	iam_test "github.com/sacloud/sacloud-sdk-go/api/iam/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v any, s ...int) (*require.Assertions, FolderAPI) {
	assert := require.New(t)
	client := iam_test.NewTestClient(t, v, s...)
	api := NewFolderOp(client)
	return assert, api
}

func TestNewFolderOp(t *testing.T) {
	assert, api := setup(t, make(map[string]any), http.StatusAccepted)
	assert.NotNil(api)
}

func TestCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var expected v1.Folder
		expected.SetFake()
		assert, api := setup(t, &expected, http.StatusCreated)

		actual, err := api.Create(t.Context(), CreateParams{Name: expected.GetName()})
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(expected.GetName(), actual.GetName())
	})

	t.Run("400", func(t *testing.T) {
		var res v1.Http400BadRequest
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusBadRequest)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Create(t.Context(), CreateParams{Name: "fake"})
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), expected)
	})
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListFoldersOK
		expected.SetFake()
		expected.SetItems(make([]v1.Folder, 1))
		expected.Items[0].SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.List(t.Context(), ListParams{})
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		params := ListParams{Page: new(int)}
		actual, err := api.List(t.Context(), params)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), expected)
	})
}

func TestGet(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.Folder
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Read(t.Context(), 123)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Read(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.Folder
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Update(t.Context(), 123, "name", nil)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var res v1.Http400BadRequest
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusBadRequest)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Update(t.Context(), 123, "name", nil)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), expected)
	})
}

func TestDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		err := api.Delete(t.Context(), 123)
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.Delete(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestMove(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		err := api.Move(t.Context(), []int{123}, nil)
		assert.NoError(err)
	})

	t.Run("400", func(t *testing.T) {
		var res v1.Http400BadRequest
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusBadRequest)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.Move(t.Context(), []int{123}, nil)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestIntegrated(t *testing.T) {
	assert, client := iam_test.IntegratedClient(t)
	op := NewFolderOp(client)

	name1 := super.RandomName("folder", 64, super.CharSetAlphaNum)
	folder1, err := op.Create(t.Context(), CreateParams{Name: name1})
	assert.NoError(err)
	assert.NotNil(folder1)
	assert.Equal(name1, folder1.GetName())
	super.Cleanup(t, func(ctx context.Context) {
		err := op.Delete(ctx, folder1.GetID())
		assert.NoError(err)
	})

	name2 := super.RandomName("folder", 64, super.CharSetAlphaNum)
	folder2, err := op.Create(t.Context(), CreateParams{Name: name2})
	assert.NoError(err)
	assert.NotNil(folder2)
	assert.Equal(name2, folder2.GetName())
	super.Cleanup(t, func(ctx context.Context) {
		err := op.Delete(ctx, folder2.GetID())
		assert.NoError(err)
	})

	list, err := op.List(t.Context(), ListParams{})
	assert.NoError(err)
	assert.NotEmpty(list.Items)

	readFolder, err := op.Read(t.Context(), folder1.GetID())
	assert.NoError(err)
	assert.NotNil(readFolder)
	assert.Equal(folder1, readFolder)

	updatedName := super.RandomName("folder-updated", 64, super.CharSetAlphaNum)
	updatedFolder, err := op.Update(t.Context(), folder1.GetID(), updatedName, nil)
	assert.NoError(err)
	assert.NotNil(updatedFolder)
	assert.Equal(updatedName, updatedFolder.GetName())

	super.Cleanup(t, func(ctx context.Context) {
		err = op.Move(ctx, []int{folder1.GetID()}, nil)
		assert.NoError(err)
	})
	err = op.Move(t.Context(), []int{folder1.GetID()}, new(folder2.GetID()))
	assert.NoError(err)
}
