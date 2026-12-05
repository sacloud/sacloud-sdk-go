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

func TestNewSiteStatusOp(t *testing.T) {
	_, site := MockedClients(t, nil)
	op := objectstorage.NewSiteStatusOp(site)
	require.NotNil(t, op)
}

func siteStatusOp(t *testing.T, v any, s ...int) objectstorage.SiteStatusAPI {
	_, site := MockedClients(t, &v, s...)
	return objectstorage.NewSiteStatusOp(site)
}

func TestSiteStatusRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Status
		resBody.SetFake()
		// the generated faker leaves this field with a value whose precision
		// doesn't survive the JSON round-trip, so fix it up here.
		resBody.Data.StartedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		expected := jsonify(t, resBody.Data)

		res, err := siteStatusOp(t, &resBody).Read(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := siteStatusOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := siteStatusOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSiteStatusReadQuota(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.Quota
		resBody.SetFake()
		expected := jsonify(t, resBody.Data)

		res, err := siteStatusOp(t, &resBody).ReadQuota(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := siteStatusOp(t, fakeBadRequest, http.StatusBadRequest).ReadQuota(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSiteStatusReadBucketMetering(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.ListBucketMeteringOK
		resBody.SetFake()
		var item v2.BucketBillingItem
		item.SetFake()
		// the generated faker leaves this field with a value that doesn't pass
		// validation, so fix it up here.
		item.YearMonth = v2.YearMonth("2026-01")
		resBody.Data = []v2.BucketBillingItem{item}
		expected := jsonify(t, resBody.Data)

		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

		res, err := siteStatusOp(t, &resBody).ReadBucketMetering(t.Context(), fakeBucketName(), from, to)

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

		_, err := siteStatusOp(t, fakeBadRequest, http.StatusBadRequest).ReadBucketMetering(t.Context(), fakeBucketName(), from, to)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
