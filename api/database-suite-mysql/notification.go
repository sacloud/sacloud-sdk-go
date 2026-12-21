// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"context"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

type NotificationAPI interface {
	List(ctx context.Context, params NotificationsListParams) ([]v1.Notification, error)
}

type NotificationsListParams struct {
	ServiceSRN srn.SRN
	Limit      *int
}

var _ NotificationAPI = (*notificationOp)(nil)

type notificationOp struct {
	client *v1.Client
}

func NewNotificationOp(client *v1.Client) NotificationAPI {
	return &notificationOp{client: client}
}

func (op *notificationOp) List(ctx context.Context, params NotificationsListParams) ([]v1.Notification, error) {
	const method = "Notification.List"
	apiParams := v1.ListNotificationsParams{ResourceID: v1.ResourceId(params.ServiceSRN.ID)}
	if params.Limit != nil {
		apiParams.Limit = v1.NewOptInt(*params.Limit)
	}
	res, err := op.client.ListNotifications(ctx, apiParams)
	if err != nil {
		return nil, NewAPIError(method, 0, err)
	}
	if r, ok := res.(*v1.NotificationListResponse); ok {
		return r.Items, nil
	}
	return nil, newGeneratedAPIError(method, res)
}
