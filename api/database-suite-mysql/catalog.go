// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
)

type CatalogAPI interface {
	ListDbVersions(ctx context.Context) ([]v1.DbVersionCatalogEntry, error)
	ListInstanceTypes(ctx context.Context) ([]v1.InstanceTypeCatalogEntry, error)
}

var _ CatalogAPI = (*catalogOp)(nil)

type catalogOp struct {
	client *v1.Client
}

func NewCatalogOp(client *v1.Client) CatalogAPI {
	return &catalogOp{client: client}
}

func (op *catalogOp) ListDbVersions(ctx context.Context) ([]v1.DbVersionCatalogEntry, error) {
	const method = "Catalog.ListDbVersions"
	res, err := op.client.ListDbVersions(ctx)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.DbVersionCatalogResponse); ok {
		return r.Catalog, nil
	}
	return nil, newGeneratedAPIError(method, res)
}

func (op *catalogOp) ListInstanceTypes(ctx context.Context) ([]v1.InstanceTypeCatalogEntry, error) {
	const method = "Catalog.ListInstanceTypes"
	res, err := op.client.ListInstanceTypes(ctx)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.InstanceTypeCatalogResponse); ok {
		return r.Items, nil
	}
	return nil, newGeneratedAPIError(method, res)
}
