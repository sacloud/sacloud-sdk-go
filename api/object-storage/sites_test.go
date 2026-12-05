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

func TestNewSiteOp(t *testing.T) {
	fed, _ := MockedClients(t, nil)
	op := objectstorage.NewSiteOp(fed)
	require.NotNil(t, op)
}

func TestNewSiteWithPlansOp(t *testing.T) {
	fed, site := MockedClients(t, nil)
	op := objectstorage.NewSiteWithPlansOp(fed, site)
	require.NotNil(t, op)
}

func siteOp(t *testing.T, v any, s ...int) objectstorage.SiteAPI {
	fed, site := MockedClients(t, &v, s...)
	return objectstorage.NewSiteWithPlansOp(fed, site)
}

// fakeCluster returns a fake v2.ClusterResponseBody whose fields pass
// validation.
func fakeCluster() *v2.ClusterResponseBody {
	var item v2.ClusterResponseBody
	item.SetFake()
	// the generated faker leaves these fields with values that don't pass
	// validation, so fix them up here.
	item.APIZone = []string{"is1a"}
	item.StorageZone = []string{"is1a"}
	return &item
}

func TestSiteList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerListClustersResponse
		resBody.SetFake()
		resBody.Data = []v2.ClusterResponseBody{*fakeCluster()}
		expected := jsonify(t, resBody.Data)

		res, err := siteOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := siteOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSiteRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.HandlerReadClusterResponse
		resBody.SetFake()
		resBody.Data = *fakeCluster()
		expected := jsonify(t, resBody.Data)

		res, err := siteOp(t, &resBody).Read(t.Context(), fakeSiteID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("401", func(t *testing.T) {
		_, err := siteOp(t, fakeBadRequest, http.StatusUnauthorized).Read(t.Context(), fakeSiteID())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := siteOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), fakeSiteID())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSiteListPlans(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v2.ListPlansOK
		resBody.SetFake()
		var item v2.PlanItem
		item.SetFake()
		resBody.Data = []v2.PlanItem{item}
		expected := jsonify(t, resBody.Data)

		res, err := siteOp(t, &resBody).ListPlans(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := siteOp(t, fakeBadRequest, http.StatusBadRequest).ListPlans(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
