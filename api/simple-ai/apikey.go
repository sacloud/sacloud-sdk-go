// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"context"

	"github.com/google/uuid"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
)

type ApikeyAPI interface {
	List(ctx context.Context, workspaceID uuid.UUID) ([]v1.ApiKey, error)
	Create(ctx context.Context, req *v1.CreateWorkspaceApiKeyReq, workspaceID uuid.UUID) (*v1.CreateWorkspaceApiKeyCreatedAPIKey, error)
	Read(ctx context.Context, id uuid.UUID) (*v1.ApiKey, error)
	Update(ctx context.Context, id uuid.UUID, req *v1.UpdateApiKeyReq) (*v1.ApiKey, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var _ ApikeyAPI = (*ApikeyOp)(nil)

type ApikeyOp struct {
	*v1.Client
}

func NewApikeyOp(client *v1.Client) ApikeyAPI {
	return &ApikeyOp{Client: client}
}

func (op *ApikeyOp) List(ctx context.Context, workspaceID uuid.UUID) ([]v1.ApiKey, error) {
	res, err := op.Client.ListWorkspaceApiKeys(ctx, v1.ListWorkspaceApiKeysParams{WorkspaceID: workspaceID})
	if err != nil {
		return nil, NewAPIError("Apikey.List", err)
	}
	return res.APIKeys, nil
}

func (op *ApikeyOp) Create(ctx context.Context, req *v1.CreateWorkspaceApiKeyReq, workspaceID uuid.UUID) (*v1.CreateWorkspaceApiKeyCreatedAPIKey, error) {
	res, err := op.Client.CreateWorkspaceApiKey(ctx, req, v1.CreateWorkspaceApiKeyParams{WorkspaceID: workspaceID})
	if err != nil {
		return nil, NewAPIError("Apikey.Create", err)
	}
	return &res.APIKey, nil
}

func (op *ApikeyOp) Read(ctx context.Context, id uuid.UUID) (*v1.ApiKey, error) {
	res, err := op.Client.GetApiKey(ctx, v1.GetApiKeyParams{APIKeyID: id})
	if err != nil {
		return nil, NewAPIError("Apikey.Read", err)
	}
	return &res.APIKey, nil
}

func (op *ApikeyOp) Update(ctx context.Context, id uuid.UUID, req *v1.UpdateApiKeyReq) (*v1.ApiKey, error) {
	res, err := op.Client.UpdateApiKey(ctx, req, v1.UpdateApiKeyParams{APIKeyID: id})
	if err != nil {
		return nil, NewAPIError("Apikey.Update", err)
	}
	return &res.APIKey, nil
}

func (op *ApikeyOp) Delete(ctx context.Context, id uuid.UUID) error {
	if err := op.Client.DeleteApiKey(ctx, v1.DeleteApiKeyParams{APIKeyID: id}); err != nil {
		return NewAPIError("Apikey.Delete", err)
	}
	return nil
}
