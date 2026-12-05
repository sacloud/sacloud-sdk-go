// Copyright 2025- The sacloud/kms-api-go authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apigw_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	apigw "github.com/sacloud/sacloud-sdk-go/api/apigw"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apigw/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGroupOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewGroupOp(c)
	require.NotNil(t, op)
}

func grpOp(t *testing.T, v any, s ...int) apigw.GroupAPI {
	return apigw.NewGroupOp(MockedClient(t, &v, s...))
}

func fakeGroup() *v1.Group {
	var item v1.Group
	item.SetFake()
	item.Tags = v1.Tags{"tag1", "tag2"}
	return &item
}

func TestGroupList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetGroupsOK
		resBody.SetFake()
		resBody.Apigw.Groups = []v1.Group{*fakeGroup()}
		expected := jsonify(t, resBody.Apigw.Groups)

		res, err := grpOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := grpOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestGroupCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var group v1.Group
		group = *fakeGroup()
		resBody := v1.AddGroupCreated{Apigw: v1.AddGroupCreatedApigw{Group: v1.NewOptGroup(group)}}
		expected := jsonify(t, resBody.Apigw.Group.Value)

		actual, err := grpOp(t, &resBody, http.StatusCreated).Create(t.Context(), &v1.Group{Name: v1.NewOptName("test-group")})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := grpOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), &v1.Group{Name: v1.NewOptName("test-group")})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestGroupRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var group v1.Group
		group = *fakeGroup()
		resBody := v1.GetGroupOK{Apigw: v1.GetGroupOKApigw{Group: v1.NewOptGroup(group)}}
		expected := jsonify(t, resBody.Apigw.Group.Value)

		actual, err := grpOp(t, &resBody).Read(t.Context(), uuid.New())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := grpOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := grpOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestGroupUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := grpOp(t, nil, http.StatusNoContent).Update(t.Context(), fakeGroup(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := grpOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), fakeGroup(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestGroupDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := grpOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := grpOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestGroupAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	groupOp := apigw.NewGroupOp(client)

	orig, err := groupOp.Create(ctx, &v1.Group{Name: v1.NewOptName("test-group"), Tags: []string{"Test"}})
	require.NoError(t, err)

	testutil.Cleanup(t, func(ctx context.Context) {
		err = groupOp.Delete(ctx, orig.ID.Value)
		assert.NoError(t, err)
	})

	err = groupOp.Update(ctx, &v1.Group{Name: v1.NewOptName("test-group-updated"), Tags: []string{"SDK"}}, orig.ID.Value)
	assert.NoError(t, err)

	got, err := groupOp.Read(ctx, orig.ID.Value)
	assert.NoError(t, err)
	assert.Equal(t, orig.ID.Value, got.ID.Value)
	assert.Equal(t, v1.Name("test-group-updated"), got.Name.Value)

	groups, err := groupOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(groups), 0)
}
