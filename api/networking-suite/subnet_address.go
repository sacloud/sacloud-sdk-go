// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuite

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/into"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type AddressesAPI interface {
	List(ctx context.Context, params AddressesListParams) ([]v1.Address, error)
	Create(ctx context.Context, params AddressCreateParams) (*v1.Address, error)
	Read(ctx context.Context, addr srn.SRN) (*v1.Address, error)
	Delete(ctx context.Context, addr srn.SRN) error
}

var _ AddressesAPI = (*addressesOp)(nil)

type addressesOp struct {
	client *v1.Client
}

func NewAddressesOp(client *v1.Client) AddressesAPI {
	return &addressesOp{client: client}
}

type AddressesListParams struct {
	SubnetSRN              srn.SRN
	InterfaceConnectionSRN *srn.SRN
}

type AddressCreateParams struct {
	SubnetSRN srn.SRN
	IPAddress *string
}

func (op *addressesOp) List(ctx context.Context, params AddressesListParams) ([]v1.Address, error) {
	var icParam v1.OptString
	if params.InterfaceConnectionSRN != nil {
		icParam.SetTo(params.InterfaceConnectionSRN.String())
	}
	res, err := errorFromDecodedResponse[v1.AddressListResponse]("Addresses.List", func() (any, error) {
		return op.client.ListAddresses(ctx, v1.ListAddressesParams{
			SubnetSRN:              params.SubnetSRN.String(),
			InterfaceConnectionSRN: icParam,
		})
	})
	if err != nil {
		return nil, err
	}

	return res.GetAddresses(), nil
}

func (op *addressesOp) Create(ctx context.Context, params AddressCreateParams) (*v1.Address, error) {
	res, err := errorFromDecodedResponse[v1.CreatedSubnetAddressResponse]("Addresses.Create", func() (any, error) {
		return op.client.CreateAddress(ctx, &v1.CreateAddress{
			AddressType: v1.CreateAddressAddressTypeSERVICEENDPOINTGATEWAYADDRESS,
			IPVersion:   v1.CreateAddressIPVersionIPv4,
			IPAddress:   into.Opt[v1.OptString](params.IPAddress),
			Subnet:      v1.SakuraResourceNameRef{SRN: params.SubnetSRN.String()},
		})
	})

	if err != nil {
		return nil, err
	}

	return new(res.GetAddress()), nil
}

func (op *addressesOp) Read(ctx context.Context, addr srn.SRN) (*v1.Address, error) {
	res, err := errorFromDecodedResponse[v1.AddressResponse]("Addresses.Read", func() (any, error) { return op.client.ReadAddress(ctx, v1.ReadAddressParams{Addressid: addr.ID}) })
	if err != nil {
		return nil, err
	}

	return new(res.GetAddress()), nil
}

func (op *addressesOp) Delete(ctx context.Context, addr srn.SRN) error {
	return errorFromDecodedResponseE[v1.DeleteAddressNoContent]("Addresses.Delete", func() (any, error) {
		return op.client.DeleteAddress(ctx, v1.DeleteAddressParams{Addressid: addr.ID})
	})
}
