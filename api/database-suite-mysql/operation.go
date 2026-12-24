// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type OperationAPI interface {
	List(ctx context.Context, serviceSRN srn.SRN) ([]v1.Operation, error)
	Read(ctx context.Context, operationSRN srn.SRN) (*v1.Operation, error)
}

var _ OperationAPI = (*operationOp)(nil)

type operationOp struct {
	client *v1.Client
}

func NewOperationOp(client *v1.Client) OperationAPI {
	return &operationOp{client: client}
}

func (op *operationOp) List(ctx context.Context, serviceSRN srn.SRN) ([]v1.Operation, error) {
	const method = "Operation.List"
	res, err := op.client.ListOperations(ctx, v1.ListOperationsParams{ResourceID: v1.ResourceId(serviceSRN.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.OperationListResponse); ok {
		return r.Items, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *operationOp) Read(ctx context.Context, operationSRN srn.SRN) (*v1.Operation, error) {
	const method = "Operation.Read"
	res, err := op.client.ReadOperation(ctx, v1.ReadOperationParams{ResourceID: v1.ResourceId(operationSRN.ID)})
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.Operation); ok {
		return r, nil
	}
	return nil, newGeneratedAPIError(method, res)
}
