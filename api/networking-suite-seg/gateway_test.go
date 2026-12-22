// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg_test

import (
	"fmt"
	"net/http"
	"testing"

	ogen "github.com/ogen-go/ogen/validate"
	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gatewayOp(t *testing.T, v any, status ...int) seg.GatewayAPI {
	return seg.NewGatewayOp(MockedClient(t, v, status...))
}

func fakeGateway() *v1.ReadGateway {
	var item v1.ReadGateway
	item.SetFake()
	item.Name = "gateway"
	return &item
}

func fakeGatewaySRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1:sakura.networking-suite-seg.gateway:1234567890")
}

func TestNewGatewayOp(t *testing.T) {
	require.NotNil(t, seg.NewGatewayOp(MockedClient(t, nil)))
}

func TestGatewayList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.ListGatewaysResponse
		body.SetFake()
		body.Items = []v1.ReadGateway{*fakeGateway()}
		expected := jsonify(t, body.Items)

		res, err := gatewayOp(t, &body).List(t.Context(), v1.ListGatewaysParams{})

		require.NoError(t, err)
		require.NotEmpty(t, res.Items)
		assert.Equal(t, expected, res.Items)
	})

	t.Run("400", func(t *testing.T) {
		_, err := gatewayOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListGatewaysParams{})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "Gateway.List")
	})
}

func TestGatewayCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var body v1.CreateGatewayResponse
		body.SetFake()
		body.Gateway = *fakeGateway()
		expected := jsonify(t, body.Gateway)

		req := v1.CreateGateway{}
		req.SetFake()

		res, err := gatewayOp(t, &body, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateGateway{}
		req.SetFake()

		_, err := gatewayOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "Gateway.Create")
	})
}

func TestGatewayRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.GetGatewayResponse
		body.SetFake()
		body.Gateway = *fakeGateway()
		expected := jsonify(t, body.Gateway)

		res, err := gatewayOp(t, &body).Read(t.Context(), fakeGatewaySRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("404", func(t *testing.T) {
		_, err := gatewayOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), fakeGatewaySRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "Gateway.Read")
	})
}

func TestGatewayUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.UpdateGatewayResponse
		body.SetFake()
		body.Gateway = *fakeGateway()
		expected := jsonify(t, body.Gateway)

		req := v1.UpdateGateway{}
		req.SetFake()

		res, err := gatewayOp(t, &body).Update(t.Context(), fakeGatewaySRN(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateGateway{}
		req.SetFake()

		_, err := gatewayOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakeGatewaySRN(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "Gateway.Update")
	})
}

func TestGatewayDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := gatewayOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeGatewaySRN())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := gatewayOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeGatewaySRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "Gateway.Delete")
	})

	t.Run("501", func(t *testing.T) {
		err := gatewayOp(t, fakeBadRequest, http.StatusNotImplemented).Delete(t.Context(), fakeGatewaySRN())

		require.Error(t, err)
		assert.Equal(t, http.StatusNotImplemented, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "Gateway.Delete")
		var unexpected *ogen.UnexpectedStatusCodeError
		require.ErrorAs(t, err, &unexpected)
		assert.Equal(t, http.StatusNotImplemented, unexpected.StatusCode)
	})
}

func TestGatewayAdditionalProblemResponses(t *testing.T) {
	for _, status := range []int{499, http.StatusServiceUnavailable, http.StatusGatewayTimeout} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			body := map[string]any{
				"title": "failure", "status": status, "detail": "test detail",
				"code": fmt.Sprintf("NWSSEG-%d-0001", status),
			}
			err := gatewayOp(t, body, status).Delete(t.Context(), fakeGatewaySRN())
			require.Error(t, err)
			assert.Equal(t, status, saclient.StatusCodeOf(err))
			assert.ErrorContains(t, err, fmt.Sprintf("NWSSEG-%d-0001: failure: test detail", status))
		})
	}
}
