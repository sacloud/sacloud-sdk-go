// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg_test

import (
	"net/http"
	"testing"

	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serviceRouteOp(t *testing.T, v any, status ...int) seg.ServiceRouteAPI {
	return seg.NewServiceRouteOp(MockedClient(t, v, status...))
}

func fakeServiceRoute() *v1.ReadServiceRoute {
	var item v1.ReadServiceRoute
	item.SetFake()
	item.Name = "route"
	return &item
}

func fakeServiceRouteSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1:sakura.networking-suite-seg.service-route:1234567891")
}

func TestNewServiceRouteOp(t *testing.T) {
	require.NotNil(t, seg.NewServiceRouteOp(MockedClient(t, nil)))
}

func TestServiceRouteList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.ListServiceRoutesResponse
		body.SetFake()
		body.Items = []v1.ReadServiceRoute{*fakeServiceRoute()}
		expected := jsonify(t, body.Items)

		res, err := serviceRouteOp(t, &body).List(t.Context(), v1.ListServiceRoutesParams{})

		require.NoError(t, err)
		require.NotEmpty(t, res.Items)
		assert.Equal(t, expected, res.Items)
	})

	t.Run("400", func(t *testing.T) {
		_, err := serviceRouteOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListServiceRoutesParams{})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "ServiceRoute.List")
	})
}

func TestServiceRouteCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var body v1.CreateServiceRouteResponse
		body.SetFake()
		body.ServiceRoute = *fakeServiceRoute()
		expected := jsonify(t, body.ServiceRoute)

		req := v1.CreateServiceRoute{}
		req.SetFake()

		res, err := serviceRouteOp(t, &body, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateServiceRoute{}
		req.SetFake()

		_, err := serviceRouteOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "ServiceRoute.Create")
	})
}

func TestServiceRouteRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.GetServiceRouteResponse
		body.SetFake()
		body.ServiceRoute = *fakeServiceRoute()
		expected := jsonify(t, body.ServiceRoute)

		res, err := serviceRouteOp(t, &body).Read(t.Context(), fakeServiceRouteSRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("404", func(t *testing.T) {
		_, err := serviceRouteOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), fakeServiceRouteSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "ServiceRoute.Read")
	})
}

func TestServiceRouteUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.UpdateServiceRouteResponse
		body.SetFake()
		body.ServiceRoute = *fakeServiceRoute()
		expected := jsonify(t, body.ServiceRoute)

		req := v1.UpdateServiceRoute{}
		req.SetFake()

		res, err := serviceRouteOp(t, &body).Update(t.Context(), fakeServiceRouteSRN(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateServiceRoute{}
		req.SetFake()

		_, err := serviceRouteOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakeServiceRouteSRN(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "ServiceRoute.Update")
	})
}

func TestServiceRouteDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := serviceRouteOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeServiceRouteSRN())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := serviceRouteOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeServiceRouteSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "ServiceRoute.Delete")
	})
}
