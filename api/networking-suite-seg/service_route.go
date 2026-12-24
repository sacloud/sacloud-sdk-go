// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type ServiceRouteAPI interface {
	List(ctx context.Context, params v1.ListServiceRoutesParams) (*v1.ListServiceRoutesResponse, error)
	ListServiceAccessProfiles(ctx context.Context, params v1.ListServiceAccessProfilesParams) (*v1.ListServiceAccessProfilesResponse, error)
	Create(ctx context.Context, req v1.CreateServiceRoute) (*v1.ReadServiceRoute, error)
	Read(ctx context.Context, s srn.SRN) (*v1.ReadServiceRoute, error)
	Update(ctx context.Context, s srn.SRN, req v1.UpdateServiceRoute) (*v1.ReadServiceRoute, error)
	Delete(ctx context.Context, s srn.SRN) error
}

var _ ServiceRouteAPI = (*serviceRouteOp)(nil)

type serviceRouteOp struct {
	client *v1.Client
}

func NewServiceRouteOp(client *v1.Client) ServiceRouteAPI {
	return &serviceRouteOp{client: client}
}

func (op *serviceRouteOp) List(ctx context.Context, params v1.ListServiceRoutesParams) (*v1.ListServiceRoutesResponse, error) {
	const method = "ServiceRoute.List"
	res, err := op.client.ListServiceRoutes(ctx, params)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ListServiceRoutesResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *serviceRouteOp) ListServiceAccessProfiles(ctx context.Context, params v1.ListServiceAccessProfilesParams) (*v1.ListServiceAccessProfilesResponse, error) {
	const method = "ServiceRoute.ListServiceAccessProfiles"
	res, err := op.client.ListServiceAccessProfiles(ctx, params)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ListServiceAccessProfilesResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *serviceRouteOp) Create(ctx context.Context, req v1.CreateServiceRoute) (*v1.ReadServiceRoute, error) {
	const method = "ServiceRoute.Create"
	res, err := op.client.CreateServiceRoute(ctx, &req)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.CreateServiceRouteResponse); ok {
		return &r.ServiceRoute, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *serviceRouteOp) Read(ctx context.Context, s srn.SRN) (*v1.ReadServiceRoute, error) {
	const method = "ServiceRoute.Read"
	res, err := op.client.ReadServiceRoute(ctx, v1.ReadServiceRouteParams{ServiceRouteID: s.ID})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.GetServiceRouteResponse); ok {
		return &r.ServiceRoute, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *serviceRouteOp) Update(ctx context.Context, s srn.SRN, req v1.UpdateServiceRoute) (*v1.ReadServiceRoute, error) {
	const method = "ServiceRoute.Update"
	res, err := op.client.UpdateServiceRoute(ctx, &req, v1.UpdateServiceRouteParams{ServiceRouteID: s.ID})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.UpdateServiceRouteResponse); ok {
		return &r.ServiceRoute, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *serviceRouteOp) Delete(ctx context.Context, s srn.SRN) error {
	const method = "ServiceRoute.Delete"
	res, err := op.client.DeleteServiceRoute(ctx, v1.DeleteServiceRouteParams{ServiceRouteID: s.ID})
	if err != nil {
		return NewAPIError(method, 0, err)
	}
	if _, ok := res.(*v1.DeleteServiceRouteNoContent); ok {
		return nil
	}
	return newGeneratedAPIError(method, res)
}
