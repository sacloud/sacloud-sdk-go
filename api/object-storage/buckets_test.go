// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package objectstorage_test

import (
	"net/http"
	"testing"
	"time"

	objectstorage "github.com/sacloud/sacloud-sdk-go/api/object-storage"
	v2 "github.com/sacloud/sacloud-sdk-go/api/object-storage/apis/v2"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBucketOp(t *testing.T) {
	fed, site := MockedClients(t, nil)
	op := objectstorage.NewBucketOp(fed, site)
	require.NotNil(t, op)
}

func TestNewBucketExtraOp(t *testing.T) {
	fed, site := MockedClients(t, nil)
	op := objectstorage.NewBucketExtraOp(site, fed, fakeBucketName())
	require.NotNil(t, op)
}

func bucketOp(t *testing.T, v any, s ...int) objectstorage.BucketAPI {
	fed, site := MockedClients(t, &v, s...)
	return objectstorage.NewBucketOp(fed, site)
}

func bucketExtraOp(t *testing.T, v any, s ...int) objectstorage.BucketExtraAPI {
	fed, site := MockedClients(t, &v, s...)
	return objectstorage.NewBucketExtraOp(site, fed, fakeBucketName())
}

func TestBucketList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerListBucketsResponse
		resBody.SetFake()
		var item v2.BucketListResponseBody
		item.SetFake()
		item.ResourceID = v2.ResourceID(fakeKeyID())
		resBody.Data = []v2.BucketListResponseBody{item}
		expected := jsonify(t, resBody.Data)

		res, err := bucketOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.HandlerCreateBucketResponse
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := bucketOp(t, &resBody, http.StatusCreated).Create(t.Context(), &objectstorage.BucketCreateParams{
			Bucket: fakeBucketName(),
			SiteId: fakeSiteID(),
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), &objectstorage.BucketCreateParams{
			Bucket: fakeBucketName(),
			SiteId: fakeSiteID(),
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := bucketOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeBucketName())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := bucketOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeBucketName())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraReadEncryption(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.ReadBucketEncryptionOK
		resBody.SetFake()
		resBody.Data.KmsKeyID = v2.ResourceID(fakeKeyID())
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody).ReadEncryption(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("401", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusUnauthorized).ReadEncryption(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraEnableEncryption(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.UpdateBucketEncryptionOK
		resBody.SetFake()
		resBody.Data.KmsKeyID = v2.ResourceID(fakeKeyID())

		err := bucketExtraOp(t, &resBody).EnableEncryption(t.Context(), fakeKeyID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := bucketExtraOp(t, fakeBadRequest, http.StatusBadRequest).EnableEncryption(t.Context(), fakeKeyID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraDisableEncryption(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := bucketExtraOp(t, nil, http.StatusNoContent).DisableEncryption(t.Context())

		require.NoError(t, err)
	})

	t.Run("401", func(t *testing.T) {
		err := bucketExtraOp(t, fakeBadRequest, http.StatusUnauthorized).DisableEncryption(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraReadReplication(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerReadBucketReplicationResponse
		resBody.SetFake()
		// the generated faker leaves these fields with values that don't
		// survive the JSON round-trip, so fix them up here.
		resBody.Data.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody).ReadReplication(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("401", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusUnauthorized).ReadReplication(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraEnableReplication(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v2.HandlerCreateBucketReplicationResponse
		resBody.SetFake()
		// the generated faker leaves these fields with values that don't
		// survive the JSON round-trip, so fix them up here.
		resBody.Data.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody, http.StatusCreated).EnableReplication(t.Context(), fakeBucketName())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusBadRequest).EnableReplication(t.Context(), fakeBucketName())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraDisableReplication(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := bucketExtraOp(t, nil, http.StatusNoContent).DisableReplication(t.Context())

		require.NoError(t, err)
	})

	t.Run("401", func(t *testing.T) {
		err := bucketExtraOp(t, fakeBadRequest, http.StatusUnauthorized).DisableReplication(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraReadPenalty(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.BucketPenalty
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody).ReadPenalty(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusBadRequest).ReadPenalty(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraReadUsage(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.BucketUsage
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody).ReadUsage(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusBadRequest).ReadUsage(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBucketExtraReadQuota(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.BucketQuota
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := bucketExtraOp(t, &resBody).ReadQuota(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := bucketExtraOp(t, fakeBadRequest, http.StatusBadRequest).ReadQuota(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
