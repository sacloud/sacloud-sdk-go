// users_test.go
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

func TestNewUserOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewUserOp(c)
	require.NotNil(t, op)
}

func userOp(t *testing.T, v any, s ...int) apigw.UserAPI {
	return apigw.NewUserOp(MockedClient(t, &v, s...))
}

func fakeUserDetail() *v1.UserDetail {
	var item v1.UserDetail
	item.SetFake()
	item.Name = "testuser"
	item.Tags = v1.Tags{"tag1", "tag2"}
	item.Groups = []v1.Group{}
	item.IpRestrictionConfig = v1.NewOptIpRestrictionConfig(v1.IpRestrictionConfig{
		Protocols:    v1.IpRestrictionConfigProtocolsHTTPS,
		RestrictedBy: v1.IpRestrictionConfigRestrictedByAllowIps,
		Ips:          []string{"192.0.2.1"},
	})
	return &item
}

func TestUserList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var user v1.User
		user.SetFake()
		user.Tags = v1.Tags{"tag1", "tag2"}
		resBody := v1.ListUsersOK{Apigw: v1.ListUsersOKApigw{Users: []v1.User{user}}}
		expected := jsonify(t, resBody.Apigw.Users)

		res, err := userOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var user v1.UserDetail
		user = *fakeUserDetail()
		resBody := v1.CreateUserCreated{Apigw: v1.CreateUserCreatedApigw{User: v1.NewOptUserDetail(user)}}
		expected := jsonify(t, resBody.Apigw.User.Value)

		actual, err := userOp(t, &resBody, http.StatusCreated).Create(t.Context(), &v1.UserDetail{Name: "testuser"})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), &v1.UserDetail{Name: "testuser"})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var user v1.UserDetail
		user = *fakeUserDetail()
		resBody := v1.ReadUserOK{Apigw: v1.ReadUserOKApigw{User: v1.NewOptUserDetail(user)}}
		expected := jsonify(t, resBody.Apigw.User.Value)

		actual, err := userOp(t, &resBody).Read(t.Context(), uuid.New())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := userOp(t, nil, http.StatusNoContent).Update(t.Context(), fakeUserDetail(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := userOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), fakeUserDetail(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := userOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := userOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestNewUserExtraOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewUserExtraOp(c, uuid.New())
	require.NotNil(t, op)
}

func userExtraOp(t *testing.T, v any, s ...int) apigw.UserExtraAPI {
	return apigw.NewUserExtraOp(MockedClient(t, &v, s...), uuid.New())
}

func TestUserExtraListGroup(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var groupDetail v1.UserGroupDetail
		groupDetail.SetFake()
		resBody := v1.ListUserGroupsOK{Apigw: v1.ListUserGroupsOKApigw{Groups: []v1.UserGroupDetail{groupDetail}}}
		expected := jsonify(t, resBody.Apigw.Groups)

		res, err := userExtraOp(t, &resBody).ListGroup(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := userExtraOp(t, fakeBadRequest(), http.StatusBadRequest).ListGroup(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserExtraUpdateGroup(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := userExtraOp(t, nil, http.StatusNoContent).UpdateGroup(t.Context(), "test-group", true)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := userExtraOp(t, fakeBadRequest(), http.StatusBadRequest).UpdateGroup(t.Context(), "test-group", true)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserExtraReadAuth(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.ReadUserAuthenticationOK
		resBody.SetFake()
		expected := jsonify(t, resBody.Apigw.UserAuthentication.Value)

		actual, err := userExtraOp(t, &resBody).ReadAuth(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := userExtraOp(t, fakeBadRequest(), http.StatusNotFound).ReadAuth(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserExtraUpdateAuth(t *testing.T) {
	req := v1.UserAuthentication{
		BasicAuth: v1.NewOptBasicAuth(v1.BasicAuth{UserName: "test-user", Password: v1.NewOptString("test-password")}),
	}

	t.Run("204", func(t *testing.T) {
		err := userExtraOp(t, nil, http.StatusNoContent).UpdateAuth(t.Context(), req)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := userExtraOp(t, fakeBadRequest(), http.StatusBadRequest).UpdateAuth(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	userOp := apigw.NewUserOp(client)

	// Create
	userReq := &v1.UserDetail{
		Name:     "testuser",
		CustomID: v1.NewOptString("testuser-custom-id"),
		Tags:     v1.Tags{"Test"},
	}
	createdUser, err := userOp.Create(ctx, userReq)
	require.NoError(t, err)

	testutil.Cleanup(t, func(ctx context.Context) {
		err = userOp.Delete(ctx, createdUser.ID.Value)
		assert.NoError(t, err)
	})

	gotUser, err := userOp.Read(ctx, createdUser.ID.Value)
	assert.NoError(t, err)
	assert.Equal(t, createdUser.ID.Value, gotUser.ID.Value)

	userReq.CustomID.SetTo("testuser-custom-id-updated")
	err = userOp.Update(ctx, userReq, createdUser.ID.Value)
	assert.NoError(t, err)

	users, err := userOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(users), 0)
	assert.Equal(t, "testuser-custom-id-updated", users[0].CustomID.Value)
}

func TestUserExtraAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()

	userOp := apigw.NewUserOp(client)
	createdUser, err := userOp.Create(ctx, &v1.UserDetail{
		Name:     "extrauser",
		CustomID: v1.NewOptString("extrauser-custom-id"),
		Tags:     v1.Tags{"Test"},
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = userOp.Delete(ctx, createdUser.ID.Value)
		assert.NoError(t, err)
	})

	groupOp := apigw.NewGroupOp(client)
	createdGroup, err := groupOp.Create(ctx, &v1.Group{
		Name: v1.Name("test-group"), Tags: []string{"Test"}})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = groupOp.Delete(ctx, createdGroup.ID.Value)
		assert.NoError(t, err)
	})

	userExtraOp := apigw.NewUserExtraOp(client, createdUser.ID.Value)

	// ListGroup: 登録した User が所属している Group の一覧を取得します。とドキュメントにあるが全て返ってくるので要確認
	/*
	   groups, err := userExtraOp.ListGroup(ctx)
	   fmt.Println(groups)
	   assert.NoError(t, err)
	   assert.Equal(t, 0, len(groups))
	*/

	err = userExtraOp.UpdateGroup(ctx, string(createdGroup.Name), true)
	assert.NoError(t, err)
	err = userExtraOp.UpdateGroup(ctx, createdGroup.ID.Value.String(), false)
	assert.NoError(t, err)

	err = userExtraOp.UpdateAuth(ctx, v1.UserAuthentication{
		BasicAuth: v1.NewOptBasicAuth(v1.BasicAuth{UserName: "test-user", Password: v1.NewOptString("test-password")}),
	})
	assert.NoError(t, err)

	gotAuth, err := userExtraOp.ReadAuth(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "test-user", gotAuth.BasicAuth.Value.UserName)
}
