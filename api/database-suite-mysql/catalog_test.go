// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql_test

import (
	"net/http"
	"slices"
	"testing"

	db "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/stretchr/testify/require"
)

func TestCatalogAPI(t *testing.T) {
	op := db.NewCatalogOp(IntegratedClient(t))
	versions, err := op.ListDbVersions(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, versions)
	for _, entry := range versions {
		require.NotEmpty(t, entry.Versions)
	}

	types, err := op.ListInstanceTypes(t.Context())
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(types, func(item v1.InstanceTypeCatalogEntry) bool {
		return item.Status == "available"
	}))
}

func TestCatalogListDbVersions(t *testing.T) {
	body := &v1.DbVersionCatalogResponse{Catalog: []v1.DbVersionCatalogEntry{
		{Versions: []v1.DbVersion{{Version: "8.0"}, {Version: "8.4"}}},
	}}

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/catalog/db-versions", nil, http.StatusOK, body)
		got, err := db.NewCatalogOp(client).ListDbVersions(t.Context())
		require.NoError(t, err)
		require.Equal(t, body.Catalog, got)
	})

	t.Run("403", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/catalog/db-versions", nil, http.StatusForbidden, fakeForbidden)
		got, err := db.NewCatalogOp(client).ListDbVersions(t.Context())
		require.Nil(t, got)
		assertAPIError(t, err, "Catalog.ListDbVersions", http.StatusForbidden, fakeForbidden)
	})
}

func TestCatalogListInstanceTypes(t *testing.T) {
	body := &v1.InstanceTypeCatalogResponse{Items: []v1.InstanceTypeCatalogEntry{
		{InstanceType: "2core_4gb_100gb", CPU: 2, MemoryGB: 4, DiskGB: 100, Status: "available"},
	}}

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/catalog/instance-types", nil, http.StatusOK, body)
		got, err := db.NewCatalogOp(client).ListInstanceTypes(t.Context())
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("403", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/catalog/instance-types", nil, http.StatusForbidden, fakeForbidden)
		got, err := db.NewCatalogOp(client).ListInstanceTypes(t.Context())
		require.Nil(t, got)
		assertAPIError(t, err, "Catalog.ListInstanceTypes", http.StatusForbidden, fakeForbidden)
	})
}
