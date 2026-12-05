// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuite_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sacloud/sacloud-sdk-go/api/iaas"
	"github.com/sacloud/sacloud-sdk-go/api/iaas/types"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

func TestNewSubnetsOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := networkingsuite.NewSubnetsOp(c)
	require.NotNil(t, op)
}

func subnetOp(t *testing.T, v any, s ...int) networkingsuite.SubnetsAPI {
	return networkingsuite.NewSubnetsOp(MockedClient(t, &v, s...))
}

func fakeSubnet() *v1.ReadSubnet {
	var item v1.ReadSubnet
	item.SetFake()
	return &item
}

func fakeSubnetSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1c:sakura.networking-suite.subnet:2345678901")
}

func TestSubnetList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetListResponse
		resBody.SetFake()
		resBody.Subnets = []v1.ReadSubnet{*fakeSubnet()}
		expected := jsonify(t, resBody.Subnets)

		res, err := subnetOp(t, &resBody).List(t.Context(), fakeSubnetGroupSRN())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		// the generated decoder for listSubnets only accepts 200
		_, err := subnetOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), fakeSubnetGroupSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code: 400")
	})
}

func TestSubnetRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetResponse
		resBody.SetFake()
		resBody.Subnet = *fakeSubnet()
		expected := jsonify(t, resBody.Subnet)

		res, err := subnetOp(t, &resBody).Read(t.Context(), fakeSubnetSRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := subnetOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), fakeSubnetSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := subnetOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), fakeSubnetSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v1.CreatedSubnetResponse
		resBody.SetFake()
		resBody.Subnet = *fakeSubnet()
		expected := jsonify(t, resBody.Subnet)

		req := v1.CreateSubnet{}
		req.SetFake()

		res, err := subnetOp(t, &resBody, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateSubnet{}
		req.SetFake()

		_, err := subnetOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetResponse
		resBody.SetFake()
		resBody.Subnet = *fakeSubnet()
		expected := jsonify(t, resBody.Subnet)

		req := v1.UpdateSubnet{}
		req.SetFake()

		res, err := subnetOp(t, &resBody).Update(t.Context(), fakeSubnetSRN(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateSubnet{}
		req.SetFake()

		_, err := subnetOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakeSubnetSRN(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subnetOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeSubnetSRN())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subnetOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeSubnetSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetAPI(t *testing.T) {
	client := IntegratedClient(t)

	ctx := t.Context()
	subnetGroupsOp := networkingsuite.NewSubnetGroupsOp(client)

	zone := getZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))
	sg, err := subnetGroupsOp.Create(ctx, v1.CreateSubnetGroup{
		Name:                 "subnet group from go",
		Description:          "subnet group from go client",
		IPv4AddressRangeCIDR: "192.168.0.0/24",
		Region:               v1.Region{Code: zone[:len(zone)-1]},
	})
	require.NoError(t, err)
	assert.Equal(t, "subnet group from go", sg.Name)

	sgs, err := srn.Parse(sg.SRN)
	require.NoError(t, err)

	defer func() {
		err := subnetGroupsOp.Delete(ctx, sgs)
		if err != nil {
			t.Fatalf("unexpected error on delete: %v", err)
		}
	}()

	subnetOp := networkingsuite.NewSubnetsOp(client)

	subnet, err := subnetOp.Create(ctx, v1.CreateSubnet{
		Name:                 "subnet from go",
		Description:          "subnet from go client",
		IPv4AddressRangeCIDR: "192.168.0.0/28",
		SubnetGroup:          v1.SakuraResourceNameRef{SRN: sg.SRN},
		Zone:                 v1.Zone{Code: zone},
	})
	require.NoError(t, err)

	ss, err := srn.Parse(subnet.SRN)
	require.NoError(t, err)

	defer func() {
		err := subnetOp.Delete(ctx, ss)
		if err != nil {
			t.Fatalf("unexpected error on subnet delete: %v", err)
		}
	}()

	resList, err := subnetOp.List(ctx, sgs)
	assert.NoError(t, err)

	found := false
	for _, s := range resList {
		if s.SRN == subnet.SRN {
			require.Equal(t, "subnet from go client", s.Description)
			found = true
		}
	}
	assert.True(t, found, "created subnet not found in list")

	_, err = subnetOp.Update(ctx, ss, v1.UpdateSubnet{
		Name:        "subnet from go 2",
		Description: "subnet from go client 2",
	})
	assert.NoError(t, err)

	resRead, err := subnetOp.Read(ctx, ss)
	assert.NoError(t, err)
	assert.Equal(t, "subnet from go 2", resRead.Name)
	assert.Equal(t, "subnet from go client 2", resRead.Description)
}

func TestInterfaceConnectionAPI(t *testing.T) {
	if !testutil.IsAccTest() {
		t.Skip("set TESTACC=1 to run the acceptance test")
	}

	client := IntegratedClient(t)
	endpointConfig, err := theClient.EndpointConfig()
	require.NoError(t, err)

	ctx := t.Context()
	networkingSuiteEndpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE")
	if networkingSuiteEndpoint == "" {
		networkingSuiteEndpoint = endpointConfig.Endpoints["networking_suite"]
	}
	zone := endpointConfig.Zone
	if networkingSuiteEndpoint != "" {
		zone = getZone(t, networkingSuiteEndpoint)
	}
	if zone == "" {
		zone = getZone(t, "")
	}

	iaasClient := iaas.NewClientFromSaclient(&theClient)
	serverOp := iaas.NewServerOp(iaasClient)
	server, err := serverOp.Create(ctx, zone, &iaas.ServerCreateRequest{
		CPU:        1,
		MemoryMB:   1024,
		Generation: types.PlanGenerations.G100,
		ConnectedSwitches: []*iaas.ConnectedSwitch{
			nil,
		},
		Name: testutil.RandomName("networking-suite-", 8, testutil.CharSetAlphaNum),
	})
	require.NoError(t, err)
	serverID := server.ID
	testutil.Cleanup(t, func(c context.Context) {
		if err := serverOp.Delete(c, zone, serverID); err != nil {
			t.Errorf("failed to delete test server: %v", err)
		}
	})

	server, err = serverOp.Read(ctx, zone, serverID)
	require.NoError(t, err)
	require.NotEmpty(t, server.Interfaces)
	interfaceID := server.Interfaces[0].ID
	require.False(t, interfaceID.IsEmpty())
	_, err = iaas.NewInterfaceOp(iaasClient).Read(ctx, zone, interfaceID)
	require.NoError(t, err)

	interfaceSRN := srn.SRN{
		Version:  1,
		Location: "sakura-" + zone,
		Resource: "sakura.iaas.interface",
		ID:       interfaceID.String(),
	}
	require.NoError(t, interfaceSRN.Validate())

	subnetGroupsOp := networkingsuite.NewSubnetGroupsOp(client)
	sg, err := subnetGroupsOp.Create(ctx, v1.CreateSubnetGroup{
		Name:                 "for InterfaceConnection",
		Description:          "for InterfaceConnection test",
		IPv4AddressRangeCIDR: "192.168.0.0/24",
		Region:               v1.Region{Code: zone[:len(zone)-1]},
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		err := subnetGroupsOp.Delete(c, srn.MustParse(sg.SRN))
		if err != nil {
			t.Fatalf("unexpected error on delete: %v", err)
		}
	})

	subnetOp := networkingsuite.NewSubnetsOp(client)
	subnet, err := subnetOp.Create(ctx, v1.CreateSubnet{
		Name:                 "for InterfaceConnection",
		Description:          "for InterfaceConnection test",
		IPv4AddressRangeCIDR: "192.168.0.0/28",
		SubnetGroup:          v1.SakuraResourceNameRef{SRN: sg.SRN},
		Zone:                 v1.Zone{Code: zone},
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		err := subnetOp.Delete(c, srn.MustParse(subnet.SRN))
		if err != nil {
			t.Fatalf("unexpected error on subnet delete: %v", err)
		}
	})

	ip := "192.168.0.10"
	icOp := networkingsuite.NewInterfaceConnectionOp(client)
	ic, err := icOp.Create(ctx, networkingsuite.CreateInterfaceConnectionParams{
		InterfaceSRN: interfaceSRN,
		SubnetSRN:    srn.MustParse(subnet.SRN),
		IPAddress:    &ip,
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		err = icOp.Delete(c, srn.MustParse(ic.SRN))
		if err != nil {
			t.Fatalf("unexpected error on interface connection delete: %v", err)
		}
	})

	connectionSRN, err := srn.Parse(ic.SRN)
	require.NoError(t, err)

	server, err = serverOp.Read(ctx, zone, serverID)
	require.NoError(t, err)
	var connectedInterface *iaas.InterfaceView
	for _, iface := range server.Interfaces {
		if iface.ID == interfaceID {
			connectedInterface = iface
			break
		}
	}
	require.NotNil(t, connectedInterface, "created NIC should be present in the server response")
	require.Equal(t, types.StringID(connectionSRN.ID), connectedInterface.NetworkingSuiteInterfaceConnectionID)
}
