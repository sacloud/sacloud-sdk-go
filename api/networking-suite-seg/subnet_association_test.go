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

func subnetAssociationOp(t *testing.T, v any, status ...int) seg.SubnetAssociationAPI {
	return seg.NewSubnetAssociationOp(MockedClient(t, v, status...))
}

func fakeSubnetAssociation() *v1.ReadSubnetAssociation {
	var item v1.ReadSubnetAssociation
	item.SetFake()
	item.Name = "association"
	item.ActiveServiceRoutes = []v1.ReadServiceRoute{}
	return &item
}

func fakeSubnetAssociationSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1:sakura.networking-suite-seg.subnet-association:1234567892")
}

func TestNewSubnetAssociationOp(t *testing.T) {
	require.NotNil(t, seg.NewSubnetAssociationOp(MockedClient(t, nil)))
}

func TestSubnetAssociationList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.ListSubnetAssociationsResponse
		body.SetFake()
		body.Items = []v1.ReadSubnetAssociation{*fakeSubnetAssociation()}
		expected := jsonify(t, body.Items)

		res, err := subnetAssociationOp(t, &body).List(t.Context(), v1.ListSubnetAssociationsParams{})

		require.NoError(t, err)
		require.NotEmpty(t, res.Items)
		assert.Equal(t, expected, res.Items)
	})

	t.Run("400", func(t *testing.T) {
		_, err := subnetAssociationOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListSubnetAssociationsParams{})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "SubnetAssociation.List")
	})
}

func TestSubnetAssociationCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var body v1.CreateSubnetAssociationResponse
		body.SetFake()
		body.SubnetAssociation = *fakeSubnetAssociation()
		expected := jsonify(t, body.SubnetAssociation)

		req := v1.CreateSubnetAssociation{}
		req.SetFake()

		res, err := subnetAssociationOp(t, &body, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateSubnetAssociation{}
		req.SetFake()

		_, err := subnetAssociationOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "SubnetAssociation.Create")
	})
}

func TestSubnetAssociationRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var body v1.GetSubnetAssociationResponse
		body.SetFake()
		body.SubnetAssociation = *fakeSubnetAssociation()
		expected := jsonify(t, body.SubnetAssociation)

		res, err := subnetAssociationOp(t, &body).Read(t.Context(), fakeSubnetAssociationSRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("404", func(t *testing.T) {
		_, err := subnetAssociationOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), fakeSubnetAssociationSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "SubnetAssociation.Read")
	})
}

func TestSubnetAssociationDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subnetAssociationOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeSubnetAssociationSRN())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subnetAssociationOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeSubnetAssociationSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "SubnetAssociation.Delete")
	})
}
