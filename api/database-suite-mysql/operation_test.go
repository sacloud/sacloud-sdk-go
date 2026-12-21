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

func TestOperationList(t *testing.T) {
	body := &v1.OperationListResponse{Items: []v1.Operation{
		{OperationSrn: operationSRN, Operation: "start", State: "accepted"},
	}}
	s := srn.MustParse(serviceSRN)

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath+"/operations", nil, http.StatusOK, body)
		got, err := db.NewOperationOp(client).List(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("404", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath+"/operations", nil, http.StatusNotFound, fakeNotFound)
		got, err := db.NewOperationOp(client).List(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "Operation.List", http.StatusNotFound, fakeNotFound)
	})
}

func TestOperationRead(t *testing.T) {
	body := &v1.Operation{OperationSrn: operationSRN, Operation: "start", State: "accepted"}
	s := srn.MustParse(operationSRN)

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/operations/"+operationID, nil, http.StatusOK, body)
		got, err := db.NewOperationOp(client).Read(t.Context(), s)
		require.NoError(t, err)
		require.Equal(t, body, got)
	})

	t.Run("404", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/operations/"+operationID, nil, http.StatusNotFound, fakeNotFound)
		got, err := db.NewOperationOp(client).Read(t.Context(), s)
		require.Nil(t, got)
		assertAPIError(t, err, "Operation.Read", http.StatusNotFound, fakeNotFound)
	})
}
