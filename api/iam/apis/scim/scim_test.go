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

package scim_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/iam/apis/scim"
	v1 "github.com/sacloud/sacloud-sdk-go/api/iam/apis/v1"
	iam_test "github.com/sacloud/sacloud-sdk-go/api/iam/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v any, s ...int) (*require.Assertions, ScimAPI) {
	assert := require.New(t)
	client := iam_test.NewTestClient(t, v, s...)
	api := NewScimOp(client)
	return assert, api
}

func TestNewScimOp(t *testing.T) {
	assert := require.New(t)
	client := iam_test.NewTestClient(t, nil, 200)
	api := NewScimOp(client)
	assert.NotNil(api)
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListScimConfigurationsOK
		expected.SetFake()
		// Itemsフィールドは空のスライスになるように調整
		expected.Items = []v1.ScimConfigurationBase{}
		assert, api := setup(t, &expected, 200)

		params := ListParams{
			Page:    new(1),
			PerPage: new(10),
		}
		actual, err := api.List(t.Context(), params)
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

		params := ListParams{
			Page:    new(1),
			PerPage: new(10),
		}
		actual, err := api.List(t.Context(), params)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.False(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestCreate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ScimConfiguration
		expected.SetFake()
		assert, api := setup(t, &expected, 201)

		params := CreateParams{
			Name: super.RandomName("scim", 32, super.CharSetAlphaNum),
		}
		actual, err := api.Create(t.Context(), params)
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

		params := CreateParams{
			Name: super.RandomName("scim", 32, super.CharSetAlphaNum),
		}
		actual, err := api.Create(t.Context(), params)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), expected)
	})
}

func TestGet(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ScimConfigurationBase
		expected.SetFake()
		assert, api := setup(t, &expected, 200)

		id := uuid.New().String()
		actual, err := api.Read(t.Context(), id)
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

		id := uuid.New().String()
		actual, err := api.Read(t.Context(), id)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ScimConfigurationBase
		expected.SetFake()
		assert, api := setup(t, &expected, 200)

		id := uuid.New().String()
		params := UpdateParams{
			Name: super.RandomName("scim", 32, super.CharSetAlphaNum),
		}
		actual, err := api.Update(t.Context(), id, params)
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

		id := uuid.New().String()
		params := UpdateParams{
			Name: super.RandomName("scim", 32, super.CharSetAlphaNum),
		}
		actual, err := api.Update(t.Context(), id, params)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), expected)
	})
}

func TestDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		assert, api := setup(t, nil, 204)

		id := uuid.New().String()
		err := api.Delete(t.Context(), id)
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		id := uuid.New().String()
		err := api.Delete(t.Context(), id)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.True(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestRegenerateToken(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.RegenerateScimConfigurationTokenOK
		expected.SetFake()
		assert, api := setup(t, &expected, 200)

		id := uuid.New().String()
		actual, err := api.RegenerateToken(t.Context(), id)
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

		id := uuid.New().String()
		actual, err := api.RegenerateToken(t.Context(), id)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestIntegrated(t *testing.T) {
	assert, client := iam_test.IntegratedClient(t)
	api := NewScimOp(client)

	// Create
	name := super.RandomName("scim", 32, super.CharSetAlphaNum)
	createParams := CreateParams{
		Name: name,
	}
	created, err := api.Create(t.Context(), createParams)
	assert.NoError(err)
	assert.NotNil(created)
	assert.Equal(name, created.GetName())

	super.Cleanup(t, func(ctx context.Context) {
		// Delete
		err = api.Delete(ctx, created.GetID().String())
		assert.NoError(err)
	})

	// Read
	read, err := api.Read(t.Context(), created.GetID().String())
	assert.NoError(err)
	assert.NotNil(read)
	assert.Equal(created.GetID(), read.GetID())
	assert.Equal(created.GetName(), read.GetName())
	assert.Equal(created.GetBaseURL(), read.GetBaseURL())
	assert.Equal(created.GetCreatedAt(), read.GetCreatedAt())
	assert.Equal(created.GetUpdatedAt(), read.GetUpdatedAt())

	// Update
	newName := super.RandomName("scim", 32, super.CharSetAlphaNum)
	updateParams := UpdateParams{
		Name: newName,
	}
	updated, err := api.Update(t.Context(), created.GetID().String(), updateParams)
	assert.NoError(err)
	assert.NotNil(updated)
	assert.Equal(newName, updated.GetName())

	// List
	list, err := api.List(t.Context(), ListParams{})
	assert.NoError(err)
	assert.NotNil(list)
	assert.GreaterOrEqual(len(list.GetItems()), 1)

	// RegenerateToken
	token, err := api.RegenerateToken(t.Context(), created.GetID().String())
	assert.NoError(err)
	assert.NotNil(token)
	assert.NotEmpty(token.GetSecretToken())
}
