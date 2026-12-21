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

func TestNotificationList(t *testing.T) {
	body := &v1.NotificationListResponse{Items: []v1.Notification{{
		NotificationSrn: "srnv1:sakura-is1:sakura.database-suite.mysql.notification:019a5566-7788-7999-8aaa-bbccddeeff02",
		ServiceSrn:      serviceSRN, Severity: "info", Category: "system", Title: "Started", Message: "Database started", CreatedAt: createdAt,
	}}}
	s := srn.MustParse(serviceSRN)

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath+"/notifications", nil, http.StatusOK, body)
		got, err := db.NewNotificationOp(client).List(t.Context(), db.NotificationsListParams{ServiceSRN: s})
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("200 with limit", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath+"/notifications?limit=2", nil, http.StatusOK, body)
		got, err := db.NewNotificationOp(client).List(t.Context(), db.NotificationsListParams{ServiceSRN: s, Limit: new(2)})
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("404", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, servicePath+"/notifications", nil, http.StatusNotFound, fakeNotFound)
		got, err := db.NewNotificationOp(client).List(t.Context(), db.NotificationsListParams{ServiceSRN: s})
		require.Nil(t, got)
		assertAPIError(t, err, "Notification.List", http.StatusNotFound, fakeNotFound)
	})
}
