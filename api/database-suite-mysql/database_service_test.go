// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql_test

import (
	"net/http"
	"testing"

	db "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/require"
)

func fakeDatabaseService() v1.DbService {
	return v1.DbService{
		ServiceSrn: serviceSRN, Name: "example-db", State: "running",
		Db:          v1.DbServiceDatabase{Version: "8.4", InstanceType: "2core_4gb_100gb", Topology: "single", Port: 3306},
		Maintenance: v1.MaintenanceSummary{DayOfWeek: "mon", StartTime: "03:00"},
		CreatedAt:   createdAt,
	}
}

func TestDatabaseServiceList(t *testing.T) {
	body := &v1.DbServiceListResponse{Items: []v1.DbService{fakeDatabaseService()}}

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/database-services", nil, http.StatusOK, body)
		got, err := db.NewDatabaseServiceOp(client).List(t.Context())
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("403", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/database-services", nil, http.StatusForbidden, fakeForbidden)
		got, err := db.NewDatabaseServiceOp(client).List(t.Context())
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.List", http.StatusForbidden, fakeForbidden)
	})
}

func TestDatabaseServiceCreate(t *testing.T) {
	req := v1.ProvisionRequest{
		Name: "example-db",
		Db: v1.ProvisionDatabase{
			EngineVersion: "8.4", InstanceType: "2core_4gb_100gb", Topology: "single",
			User: "dbuser", Password: "test-password",
		},
		Backup:      v1.ProvisionBackup{Enabled: false},
		Maintenance: v1.ProvisionMaintenance{DayOfWeek: "mon", StartTime: "03:00"},
	}
	body := &v1.ProvisionResponse{ServiceSrn: serviceSRN, OperationSrn: operationSRN}

	t.Run("202", func(t *testing.T) {
		client := MockedClient(t, http.MethodPost, "/database-services", &req, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).Create(t.Context(), req)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("400", func(t *testing.T) {
		client := MockedClient(t, http.MethodPost, "/database-services", &req, http.StatusBadRequest, fakeBadRequest)
		got, err := db.NewDatabaseServiceOp(client).Create(t.Context(), req)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.Create", http.StatusBadRequest, fakeBadRequest)
	})
}

func TestDatabaseServiceRead(t *testing.T) {
	body := fakeDatabaseService()
	s := srn.MustParse(serviceSRN)

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath, nil, http.StatusOK, &body)
		got, err := db.NewDatabaseServiceOp(client).Read(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, &body, got)
	})

	t.Run("404", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath, nil, http.StatusNotFound, fakeNotFound)
		got, err := db.NewDatabaseServiceOp(client).Read(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.Read", http.StatusNotFound, fakeNotFound)
	})
}

func TestDatabaseServicePatchConfig(t *testing.T) {
	req := v1.ConfigChangeRequest{Name: v1.NewOptString("renamed"), DeletionProtection: v1.NewOptBool(false)}
	body := &v1.ConfigChangeAcceptResponse{OperationSrn: v1.ConfigChangeAcceptResponseOperationSrnEmpty}
	s := srn.MustParse(serviceSRN)

	t.Run("202", func(t *testing.T) {
		client := MockedClient(t, http.MethodPatch, servicePath+"/config", &req, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).PatchConfig(t.Context(), s, req)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("400", func(t *testing.T) {
		client := MockedClient(t, http.MethodPatch, servicePath+"/config", &req, http.StatusBadRequest, fakeBadRequest)
		got, err := db.NewDatabaseServiceOp(client).PatchConfig(t.Context(), s, req)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.PatchConfig", http.StatusBadRequest, fakeBadRequest)
	})
}

func TestDatabaseServiceUpdatePassword(t *testing.T) {
	req := v1.PasswordChangeRequest{Password: "new-test-password"}
	body := &v1.AsyncAcceptResponse{OperationSrn: operationSRN}
	s := srn.MustParse(serviceSRN)

	t.Run("202", func(t *testing.T) {
		client := MockedClient(t, http.MethodPut, servicePath+"/password", &req, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).UpdatePassword(t.Context(), s, req)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("400", func(t *testing.T) {
		client := MockedClient(t, http.MethodPut, servicePath+"/password", &req, http.StatusBadRequest, fakeBadRequest)
		got, err := db.NewDatabaseServiceOp(client).UpdatePassword(t.Context(), s, req)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.UpdatePassword", http.StatusBadRequest, fakeBadRequest)
	})
}

func TestDatabaseServiceStart(t *testing.T) {
	s := srn.MustParse(serviceSRN)

	t.Run("202", func(t *testing.T) {
		body := &v1.AsyncAcceptResponse{OperationSrn: operationSRN}
		client := MockedClient(t, http.MethodPost, servicePath+"/start", nil, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).Start(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("409", func(t *testing.T) {
		client := MockedClient(t, http.MethodPost, servicePath+"/start", nil, http.StatusConflict, fakeConflict)
		got, err := db.NewDatabaseServiceOp(client).Start(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.Start", http.StatusConflict, fakeConflict)
	})
}

func TestDatabaseServiceStop(t *testing.T) {
	s := srn.MustParse(serviceSRN)

	t.Run("202", func(t *testing.T) {
		body := &v1.AsyncAcceptResponse{OperationSrn: operationSRN}
		client := MockedClient(t, http.MethodPost, servicePath+"/stop", nil, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).Stop(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("409", func(t *testing.T) {
		client := MockedClient(t, http.MethodPost, servicePath+"/stop", nil, http.StatusConflict, fakeConflict)
		got, err := db.NewDatabaseServiceOp(client).Stop(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.Stop", http.StatusConflict, fakeConflict)
	})
}

func TestDatabaseServiceDelete(t *testing.T) {
	s := srn.MustParse(serviceSRN)

	t.Run("202", func(t *testing.T) {
		body := &v1.AsyncAcceptResponse{OperationSrn: operationSRN}
		client := MockedClient(t, http.MethodDelete, servicePath, nil, http.StatusAccepted, body)
		got, err := db.NewDatabaseServiceOp(client).Delete(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("409", func(t *testing.T) {
		client := MockedClient(t, http.MethodDelete, servicePath, nil, http.StatusConflict, fakeConflict)
		got, err := db.NewDatabaseServiceOp(client).Delete(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "DatabaseService.Delete", http.StatusConflict, fakeConflict)
	})
}
