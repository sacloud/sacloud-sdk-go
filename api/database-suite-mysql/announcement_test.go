// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql_test

import (
	"net/http"
	"testing"

	db "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/stretchr/testify/require"
)

func TestAnnouncementList(t *testing.T) {
	body := &v1.AnnouncementListResponse{Items: []v1.Announcement{{
		AnnouncementSrn: "srnv1:sakura-is1:sakura.database-suite.mysql.announcement:019a5566-7788-7999-8aaa-bbccddeeff03",
		Severity:        "info", Category: "system", Title: "Maintenance", Message: "Scheduled maintenance", CreatedAt: createdAt,
	}}}

	t.Run("200", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/announcements", nil, http.StatusOK, body)
		got, err := db.NewAnnouncementOp(client).List(t.Context(), db.AnnouncementsListParams{})
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("200 with limit", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/announcements?limit=2", nil, http.StatusOK, body)
		got, err := db.NewAnnouncementOp(client).List(t.Context(), db.AnnouncementsListParams{Limit: new(2)})
		require.NoError(t, err)
		require.Equal(t, body.Items, got)
	})

	t.Run("400", func(t *testing.T) {
		client := MockedClient(t, http.MethodGet, "/announcements", nil, http.StatusBadRequest, fakeBadRequest)
		got, err := db.NewAnnouncementOp(client).List(t.Context(), db.AnnouncementsListParams{})
		require.Nil(t, got)
		assertAPIError(t, err, "Announcement.List", http.StatusBadRequest, fakeBadRequest)
	})
}

func TestAnnouncementAPI(t *testing.T) {
	op := db.NewAnnouncementOp(IntegratedClient(t))
	items, err := op.List(t.Context(), db.AnnouncementsListParams{Limit: new(2)})
	require.NoError(t, err)
	require.LessOrEqual(t, len(items), 2)
}
