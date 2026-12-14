// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"context"

	"github.com/google/uuid"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
)

type WorkspaceAPI interface {
	List(ctx context.Context) ([]v1.Workspace, error)
	Create(ctx context.Context, request *v1.CreateWorkspaceReq) (*v1.Workspace, error)
	Read(ctx context.Context, id uuid.UUID) (*v1.Workspace, error)
	Update(ctx context.Context, id uuid.UUID, request *v1.UpdateWorkspaceReq) (*v1.Workspace, error)
	UpdatePlan(ctx context.Context, id, planID uuid.UUID) (*v1.Workspace, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var _ WorkspaceAPI = (*WorkspaceOp)(nil)

type WorkspaceOp struct {
	*v1.Client
}

func NewWorkspaceOp(client *v1.Client) WorkspaceAPI {
	return &WorkspaceOp{Client: client}
}

func (op *WorkspaceOp) List(ctx context.Context) ([]v1.Workspace, error) {
	res, err := op.Client.ListWorkspaces(ctx)
	if err != nil {
		return nil, NewAPIError("Workspace.List", err)
	}
	return res.Workspaces, nil
}

func (op *WorkspaceOp) Create(ctx context.Context, request *v1.CreateWorkspaceReq) (*v1.Workspace, error) {
	res, err := op.Client.CreateWorkspace(ctx, request)
	if err != nil {
		return nil, NewAPIError("Workspace.Create", err)
	}
	return &res.Workspace, nil
}

func (op *WorkspaceOp) Read(ctx context.Context, id uuid.UUID) (*v1.Workspace, error) {
	res, err := op.Client.GetWorkspace(ctx, v1.GetWorkspaceParams{WorkspaceID: id})
	if err != nil {
		return nil, NewAPIError("Workspace.Read", err)
	}
	return &res.Workspace, nil
}

func (op *WorkspaceOp) Update(ctx context.Context, id uuid.UUID, request *v1.UpdateWorkspaceReq) (*v1.Workspace, error) {
	res, err := op.Client.UpdateWorkspace(ctx, request, v1.UpdateWorkspaceParams{WorkspaceID: id})
	if err != nil {
		return nil, NewAPIError("Workspace.Update", err)
	}
	return &res.Workspace, nil
}

func (op *WorkspaceOp) UpdatePlan(ctx context.Context, id, planID uuid.UUID) (*v1.Workspace, error) {
	res, err := op.Client.UpdateWorkspacePlan(ctx, &v1.UpdateWorkspacePlanReq{PlanID: planID}, v1.UpdateWorkspacePlanParams{WorkspaceID: id})
	if err != nil {
		return nil, NewAPIError("Workspace.UpdatePlan", err)
	}
	return &res.Workspace, nil
}

func (op *WorkspaceOp) Delete(ctx context.Context, id uuid.UUID) error {
	if err := op.Client.DeleteWorkspace(ctx, v1.DeleteWorkspaceParams{WorkspaceID: id}); err != nil {
		return NewAPIError("Workspace.Delete", err)
	}
	return nil
}
