// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type DatabaseServiceAPI interface {
	List(ctx context.Context) ([]v1.DbService, error)
	Create(ctx context.Context, req v1.ProvisionRequest) (*v1.ProvisionResponse, error)
	Read(ctx context.Context, s srn.SRN) (*v1.DbService, error)
	PatchConfig(ctx context.Context, s srn.SRN, req v1.ConfigChangeRequest) (*v1.ConfigChangeAcceptResponse, error)
	UpdatePassword(ctx context.Context, s srn.SRN, req v1.PasswordChangeRequest) (*v1.AsyncAcceptResponse, error)
	Start(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error)
	Stop(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error)
	Delete(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error)
}

var _ DatabaseServiceAPI = (*databaseServiceOp)(nil)

type databaseServiceOp struct {
	client *v1.Client
}

func NewDatabaseServiceOp(client *v1.Client) DatabaseServiceAPI {
	return &databaseServiceOp{client: client}
}

func (op *databaseServiceOp) List(ctx context.Context) ([]v1.DbService, error) {
	const method = "DatabaseService.List"
	res, err := op.client.ListDbServices(ctx)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.DbServiceListResponse); ok {
		return r.Items, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) Create(ctx context.Context, req v1.ProvisionRequest) (*v1.ProvisionResponse, error) {
	const method = "DatabaseService.Create"
	res, err := op.client.CreateDbService(ctx, &req)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ProvisionResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) Read(ctx context.Context, s srn.SRN) (*v1.DbService, error) {
	const method = "DatabaseService.Read"
	res, err := op.client.ReadDbService(ctx, v1.ReadDbServiceParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.DbService); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) PatchConfig(ctx context.Context, s srn.SRN, req v1.ConfigChangeRequest) (*v1.ConfigChangeAcceptResponse, error) {
	const method = "DatabaseService.PatchConfig"
	res, err := op.client.PatchDbServiceConfig(ctx, &req, v1.PatchDbServiceConfigParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.ConfigChangeAcceptResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) UpdatePassword(ctx context.Context, s srn.SRN, req v1.PasswordChangeRequest) (*v1.AsyncAcceptResponse, error) {
	const method = "DatabaseService.UpdatePassword"
	res, err := op.client.UpdateUserPassword(ctx, &req, v1.UpdateUserPasswordParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.AsyncAcceptResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) Start(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error) {
	const method = "DatabaseService.Start"
	res, err := op.client.StartDbService(ctx, v1.StartDbServiceParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.AsyncAcceptResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) Stop(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error) {
	const method = "DatabaseService.Stop"
	res, err := op.client.StopDbService(ctx, v1.StopDbServiceParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.AsyncAcceptResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *databaseServiceOp) Delete(ctx context.Context, s srn.SRN) (*v1.AsyncAcceptResponse, error) {
	const method = "DatabaseService.Delete"
	res, err := op.client.DeleteDbService(ctx, v1.DeleteDbServiceParams{ResourceID: v1.ResourceId(s.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.AsyncAcceptResponse); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}
