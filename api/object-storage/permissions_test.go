// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package objectstorage_test

import (
	"net/http"
	"testing"

	objectstorage "github.com/sacloud/sacloud-sdk-go/api/object-storage"
	v2 "github.com/sacloud/sacloud-sdk-go/api/object-storage/apis/v2"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPermissionOp(t *testing.T) {
	_, site := MockedClients(t, nil)
	op := objectstorage.NewPermissionOp(site)
	require.NotNil(t, op)
}

func permissionOp(t *testing.T, v any, s ...int) objectstorage.PermissionsAPI {
	_, site := MockedClients(t, &v, s...)
	return objectstorage.NewPermissionOp(site)
}

func fakeControls() v2.BucketControlsBody {
	// the generated faker leaves this slice nil, which fails request
	// validation, so construct it manually here.
	return v2.BucketControlsBody{
		{
			BucketName: v2.BucketName(fakeBucketName()),
			CanRead:    v2.CanRead(true),
			CanWrite:   v2.CanWrite(true),
		},
	}
}

func TestPermissionList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Permissions
		resBody.SetFake()
		var item v2.PermissionsDataItem
		item.SetFake()
		resBody.Data = []v2.PermissionsDataItem{item}
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.Permission
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody, http.StatusCreated).Create(t.Context(), "test-permission", fakeControls())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), "test-permission", fakeControls())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Permission
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody).Read(t.Context(), fakePermissionID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), fakePermissionID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), fakePermissionID())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Permission
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody).Update(t.Context(), fakePermissionID(), "test-permission", fakeControls())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakePermissionID(), "test-permission", fakeControls())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := permissionOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakePermissionID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakePermissionID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionListAccessKeys(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerListPermissionKeysResponse
		resBody.SetFake()
		var item v2.PermissionKeyReadResponseBody
		item.SetFake()
		resBody.Data = []v2.PermissionKeyReadResponseBody{item}
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody).ListAccessKeys(t.Context(), fakePermissionID())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).ListAccessKeys(t.Context(), fakePermissionID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionCreateAccessKey(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.HandlerCreatePermissionKeyResponse
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody, http.StatusCreated).CreateAccessKey(t.Context(), fakePermissionID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).CreateAccessKey(t.Context(), fakePermissionID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionReadAccessKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerReadPermissionKeyResponse
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := permissionOp(t, &resBody).ReadAccessKey(t.Context(), fakePermissionID(), fakeKeyID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).ReadAccessKey(t.Context(), fakePermissionID(), fakeKeyID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPermissionDeleteAccessKey(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := permissionOp(t, nil, http.StatusNoContent).DeleteAccessKey(t.Context(), fakePermissionID(), fakeKeyID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := permissionOp(t, fakeBadRequest, http.StatusBadRequest).DeleteAccessKey(t.Context(), fakePermissionID(), fakeKeyID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
