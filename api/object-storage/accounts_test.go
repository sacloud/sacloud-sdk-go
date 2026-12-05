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

func TestNewAccountOp(t *testing.T) {
	_, site := MockedClients(t, nil)
	op := objectstorage.NewAccountOp(site)
	require.NotNil(t, op)
}

func accountOp(t *testing.T, v any, s ...int) objectstorage.AccountAPI {
	_, site := MockedClients(t, &v, s...)
	return objectstorage.NewAccountOp(site)
}

func TestAccountCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.Account
		resBody.SetFake()
		// the generated faker leaves this field with a value that doesn't
		// pass validation, so fix it up here.
		resBody.Data.ResourceID = v2.ResourceID(fakeKeyID())
		expected := jsonify(t, resBody.Data)

		res, err := accountOp(t, &resBody, http.StatusCreated).Create(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Account
		resBody.SetFake()
		resBody.Data.ResourceID = v2.ResourceID(fakeKeyID())
		expected := jsonify(t, resBody.Data)

		res, err := accountOp(t, &resBody).Read(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := accountOp(t, nil, http.StatusNoContent).Delete(t.Context())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := accountOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountListAccessKeys(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.AccountKeys
		resBody.SetFake()
		var item v2.AccountKeysDataItem
		item.SetFake()
		item.ID = v2.AccessKeyID(fakeKeyID())
		resBody.Data = []v2.AccountKeysDataItem{item}
		expected := jsonify(t, resBody.Data)

		res, err := accountOp(t, &resBody).ListAccessKeys(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusBadRequest).ListAccessKeys(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountCreateAccessKey(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.AccountKey
		resBody.SetFake()
		resBody.Data.ID = v2.AccessKeyID(fakeKeyID())
		expected := jsonify(t, resBody.Data)

		res, err := accountOp(t, &resBody, http.StatusCreated).CreateAccessKey(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusBadRequest).CreateAccessKey(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountReadAccessKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.ReadAccountKey
		resBody.SetFake()
		resBody.Data.ID = v2.AccessKeyID(fakeKeyID())
		expected := jsonify(t, resBody.Data)

		res, err := accountOp(t, &resBody).ReadAccessKey(t.Context(), fakeKeyID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := accountOp(t, fakeBadRequest, http.StatusBadRequest).ReadAccessKey(t.Context(), fakeKeyID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAccountDeleteAccessKey(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := accountOp(t, nil, http.StatusNoContent).DeleteAccessKey(t.Context(), fakeKeyID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := accountOp(t, fakeBadRequest, http.StatusBadRequest).DeleteAccessKey(t.Context(), fakeKeyID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
