// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type SubnetAssociationAPI interface {
	List(ctx context.Context, params v1.ListSubnetAssociationsParams) (*v1.ListSubnetAssociationsResponse, error)
	Create(ctx context.Context, req v1.CreateSubnetAssociation) (*v1.ReadSubnetAssociation, error)
	Read(ctx context.Context, s srn.SRN) (*v1.ReadSubnetAssociation, error)
	Delete(ctx context.Context, s srn.SRN) error
}

var _ SubnetAssociationAPI = (*subnetAssociationOp)(nil)

type subnetAssociationOp struct {
	client *v1.Client
}

func NewSubnetAssociationOp(client *v1.Client) SubnetAssociationAPI {
	return &subnetAssociationOp{client: client}
}

func (op *subnetAssociationOp) List(ctx context.Context, params v1.ListSubnetAssociationsParams) (*v1.ListSubnetAssociationsResponse, error) {
	const method = "SubnetAssociation.List"
	res, err := op.client.ListSubnetAssociations(ctx, params)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ListSubnetAssociationsResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *subnetAssociationOp) Create(ctx context.Context, req v1.CreateSubnetAssociation) (*v1.ReadSubnetAssociation, error) {
	const method = "SubnetAssociation.Create"
	res, err := op.client.CreateSubnetAssociation(ctx, &req)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.CreateSubnetAssociationResponse); ok {
		return &r.SubnetAssociation, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *subnetAssociationOp) Read(ctx context.Context, s srn.SRN) (*v1.ReadSubnetAssociation, error) {
	const method = "SubnetAssociation.Read"
	res, err := op.client.ReadSubnetAssociation(ctx, v1.ReadSubnetAssociationParams{SubnetAssociationID: s.ID})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.GetSubnetAssociationResponse); ok {
		return &r.SubnetAssociation, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *subnetAssociationOp) Delete(ctx context.Context, s srn.SRN) error {
	const method = "SubnetAssociation.Delete"
	res, err := op.client.DeleteSubnetAssociation(ctx, v1.DeleteSubnetAssociationParams{SubnetAssociationID: s.ID})
	if err != nil {
		return NewAPIError(method, 0, err)
	}
	if _, ok := res.(*v1.DeleteSubnetAssociationNoContent); ok {
		return nil
	}
	return newGeneratedAPIError(method, res)
}
