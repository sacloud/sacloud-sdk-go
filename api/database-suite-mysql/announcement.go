// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
)

type AnnouncementAPI interface {
	List(ctx context.Context, params AnnouncementsListParams) ([]v1.Announcement, error)
}

type AnnouncementsListParams struct {
	Limit *int
}

var _ AnnouncementAPI = (*announcementOp)(nil)

type announcementOp struct {
	client *v1.Client
}

func NewAnnouncementOp(client *v1.Client) AnnouncementAPI {
	return &announcementOp{client: client}
}

func (op *announcementOp) List(ctx context.Context, params AnnouncementsListParams) ([]v1.Announcement, error) {
	const method = "Announcement.List"
	apiParams := v1.ListAnnouncementsParams{}
	if params.Limit != nil {
		apiParams.Limit = v1.NewOptInt(*params.Limit)
	}
	res, err := op.client.ListAnnouncements(ctx, apiParams)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.AnnouncementListResponse); ok {
		return r.Items, nil
	}
	return nil, newGeneratedAPIError(method, res)
}
