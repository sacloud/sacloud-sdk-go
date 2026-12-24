// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type GatewayAPI interface {
	List(ctx context.Context, params v1.ListGatewaysParams) (*v1.ListGatewaysResponse, error)
	Create(ctx context.Context, req v1.CreateGateway) (*v1.ReadGateway, error)
	Read(ctx context.Context, s srn.SRN) (*v1.ReadGateway, error)
	Update(ctx context.Context, s srn.SRN, req v1.UpdateGateway) (*v1.ReadGateway, error)
	Delete(ctx context.Context, s srn.SRN) error
}

var _ GatewayAPI = (*gatewayOp)(nil)

type gatewayOp struct {
	client *v1.Client
}

func NewGatewayOp(client *v1.Client) GatewayAPI {
	return &gatewayOp{client: client}
}

func (op *gatewayOp) List(ctx context.Context, params v1.ListGatewaysParams) (*v1.ListGatewaysResponse, error) {
	const method = "Gateway.List"
	res, err := op.client.ListGateways(ctx, params)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ListGatewaysResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *gatewayOp) Create(ctx context.Context, req v1.CreateGateway) (*v1.ReadGateway, error) {
	const method = "Gateway.Create"
	res, err := op.client.CreateGateway(ctx, &req)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.CreateGatewayResponse); ok {
		return &r.Gateway, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *gatewayOp) Read(ctx context.Context, s srn.SRN) (*v1.ReadGateway, error) {
	const method = "Gateway.Read"
	res, err := op.client.ReadGateway(ctx, v1.ReadGatewayParams{GatewayID: s.ID})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.GetGatewayResponse); ok {
		return &r.Gateway, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *gatewayOp) Update(ctx context.Context, s srn.SRN, req v1.UpdateGateway) (*v1.ReadGateway, error) {
	const method = "Gateway.Update"
	res, err := op.client.UpdateGateway(ctx, &req, v1.UpdateGatewayParams{GatewayID: s.ID})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.UpdateGatewayResponse); ok {
		return &r.Gateway, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *gatewayOp) Delete(ctx context.Context, s srn.SRN) error {
	const method = "Gateway.Delete"
	res, err := op.client.DeleteGateway(ctx, v1.DeleteGatewayParams{GatewayID: s.ID})
	if err != nil {
		return NewAPIError(method, 0, err)
	}
	if _, ok := res.(*v1.DeleteGatewayNoContent); ok {
		return nil
	}
	return newGeneratedAPIError(method, res)
}
