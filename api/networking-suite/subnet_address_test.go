// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuite_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAddressesOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := networkingsuite.NewAddressesOp(c)
	require.NotNil(t, op)
}

func addressOp(t *testing.T, v any, s ...int) networkingsuite.AddressesAPI {
	return networkingsuite.NewAddressesOp(MockedClient(t, &v, s...))
}

func fakeAddress() *v1.Address {
	var item v1.Address
	item.SetFake()
	return &item
}

func fakeAddressSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1c:sakura.networking-suite.address:3456789012")
}

func TestAddressList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.AddressListResponse
		resBody.SetFake()
		resBody.Addresses = []v1.Address{*fakeAddress()}
		expected := jsonify(t, resBody.Addresses)

		params := networkingsuite.AddressesListParams{
			SubnetSRN: fakeSubnetSRN(),
		}

		res, err := addressOp(t, &resBody).List(t.Context(), params)

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("200 with interface connection", func(t *testing.T) {
		var resBody v1.AddressListResponse
		resBody.SetFake()
		resBody.Addresses = []v1.Address{*fakeAddress()}
		expected := jsonify(t, resBody.Addresses)

		icSRN := fakeAddressSRN()
		params := networkingsuite.AddressesListParams{
			SubnetSRN:              fakeSubnetSRN(),
			InterfaceConnectionSRN: &icSRN,
		}

		res, err := addressOp(t, &resBody).List(t.Context(), params)

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		params := networkingsuite.AddressesListParams{
			SubnetSRN: fakeSubnetSRN(),
		}

		// the generated decoder for listAddresses only accepts 200
		_, err := addressOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), params)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code: 400")
	})
}

func TestAddressRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.AddressResponse
		resBody.SetFake()
		resBody.Address = *fakeAddress()
		expected := jsonify(t, resBody.Address)

		res, err := addressOp(t, &resBody).Read(t.Context(), fakeAddressSRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := addressOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), fakeAddressSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := addressOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), fakeAddressSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestAddressesAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	zone := getZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))

	subnetGroupsOp := networkingsuite.NewSubnetGroupsOp(client)
	subnetGroup, err := subnetGroupsOp.Create(ctx, v1.CreateSubnetGroup{
		Name:                 testutil.RandomName("address-test-", 8, testutil.CharSetAlphaNum),
		Description:          "networking-suite address test",
		IPv4AddressRangeCIDR: "192.168.10.0/24",
		Region:               v1.Region{Code: zone[:len(zone)-1]},
	})
	require.NoError(t, err)
	subnetGroupSRN, err := srn.Parse(subnetGroup.SRN)
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		if err := subnetGroupsOp.Delete(c, subnetGroupSRN); err != nil {
			t.Errorf("failed to delete test subnet group: %v", err)
		}
	})

	subnetsOp := networkingsuite.NewSubnetsOp(client)
	subnet, err := subnetsOp.Create(ctx, v1.CreateSubnet{
		Name:                 testutil.RandomName("address-test-", 8, testutil.CharSetAlphaNum),
		Description:          "networking-suite address test",
		IPv4AddressRangeCIDR: "192.168.10.0/28",
		SubnetGroup:          v1.SakuraResourceNameRef{SRN: subnetGroup.SRN},
		Zone:                 v1.Zone{Code: zone},
	})
	require.NoError(t, err)
	subnetSRN, err := srn.Parse(subnet.SRN)
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		if err := subnetsOp.Delete(c, subnetSRN); err != nil {
			t.Errorf("failed to delete test subnet: %v", err)
		}
	})

	addrOp := networkingsuite.NewAddressesOp(client)
	address, err := addrOp.Create(ctx, networkingsuite.AddressCreateParams{SubnetSRN: subnetSRN})
	require.NoError(t, err)
	assert.Equal(t, "SERVICE_ENDPOINT_GATEWAY_ADDRESS", address.AddressType)
	assert.Equal(t, "IPv4", address.IPVersion)
	assert.NotEmpty(t, address.IPAddress)
	assert.Equal(t, subnet.SRN, address.Subnet.SRN)

	sa := "192.168.10.12"
	specifiedAddress, err := addrOp.Create(ctx, networkingsuite.AddressCreateParams{
		SubnetSRN: subnetSRN,
		IPAddress: &sa,
	})
	require.NoError(t, err)
	assert.Equal(t, "SERVICE_ENDPOINT_GATEWAY_ADDRESS", specifiedAddress.AddressType)
	assert.Equal(t, "IPv4", specifiedAddress.IPVersion)
	assert.Equal(t, sa, specifiedAddress.IPAddress)
	assert.Equal(t, subnet.SRN, specifiedAddress.Subnet.SRN)

	addressSRN := srn.MustParse(address.SRN)

	testutil.Cleanup(t, func(c context.Context) {
		if err := addrOp.Delete(c, addressSRN); err != nil {
			t.Errorf("failed to delete test address: %v", err)
		}
		if err := addrOp.Delete(c, srn.MustParse(specifiedAddress.SRN)); err != nil {
			t.Errorf("failed to delete test specified address: %v", err)
		}
	})

	read, err := addrOp.Read(ctx, addressSRN)
	require.NoError(t, err)
	assert.Equal(t, address.SRN, read.SRN)

	list, err := addrOp.List(ctx, networkingsuite.AddressesListParams{SubnetSRN: subnetSRN})
	require.NoError(t, err)
	require.Len(t, list, 2)
	found := false
	for _, listedAddress := range list {
		if listedAddress.SRN == address.SRN {
			found = true
			break
		}
	}
	assert.True(t, found, "created address not found in list")
}
