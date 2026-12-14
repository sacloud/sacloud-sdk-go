// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"context"

	"github.com/google/uuid"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
)

type PlanAPI interface {
	List(ctx context.Context) ([]v1.Plan, error)
	Read(ctx context.Context, id uuid.UUID) (*v1.Plan, error)
}

var _ PlanAPI = (*PlanOp)(nil)

type PlanOp struct {
	*v1.Client
}

func NewPlanOp(client *v1.Client) PlanAPI {
	return &PlanOp{Client: client}
}

func (op *PlanOp) List(ctx context.Context) ([]v1.Plan, error) {
	res, err := op.Client.ListPlans(ctx)
	if err != nil {
		return nil, NewAPIError("Plan.List", err)
	}
	return res.Plans, nil
}

func (op *PlanOp) Read(ctx context.Context, id uuid.UUID) (*v1.Plan, error) {
	res, err := op.Client.GetPlan(ctx, v1.GetPlanParams{PlanID: id})
	if err != nil {
		return nil, NewAPIError("Plan.Read", err)
	}
	return &res.Plan, nil
}
