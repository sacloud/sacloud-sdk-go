// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql_test

import (
	"context"
	"crypto/rand"
	"slices"
	"testing"
	"time"

	db "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/require"
)

func TestDatabaseServiceAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	services := db.NewDatabaseServiceOp(client)
	operations := db.NewOperationOp(client)
	catalog := db.NewCatalogOp(client)

	versions, err := catalog.ListDbVersions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, versions)
	require.NotEmpty(t, versions[0].Versions)

	types, err := catalog.ListInstanceTypes(ctx)
	require.NoError(t, err)
	var instance v1.InstanceTypeCatalogEntry
	for _, item := range types {
		if item.Status == "available" && (instance.InstanceType == "" || item.CPU < instance.CPU) {
			instance = item
		}
	}
	require.NotEmpty(t, instance.InstanceType, "no available instance type")

	name := "sdk-test-" + rand.Text()
	created, err := services.Create(ctx, v1.ProvisionRequest{
		Name: name,
		Db: v1.ProvisionDatabase{
			EngineVersion: versions[0].Versions[0].Version,
			InstanceType:  instance.InstanceType,
			Topology:      v1.ProvisionDatabaseTopologySingle,
			User:          "dbuser",
			Password:      v1.DbPassword(rand.Text()),
		},
		Backup: v1.ProvisionBackup{
			Enabled: false,
		},
		Maintenance: v1.ProvisionMaintenance{
			DayOfWeek: "mon", StartTime: "03:00",
		},
	})
	require.NoError(t, err)
	t.Logf("created database service: %s", created.ServiceSrn)

	s, err := srn.Parse(string(created.ServiceSrn))
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		c, cancel := context.WithTimeout(c, 30*time.Minute)
		defer cancel()

		for {
			service, err := services.Read(c, s)
			require.NoError(t, err)

			switch service.State {
			case v1.DbServiceStateOperating, v1.DbServiceStateMaintaining:
				select {
				case <-c.Done():
					t.Fatalf("waiting to clean up %s: %v", s, c.Err())
				case <-time.After(5 * time.Second):
					continue
				}
			case v1.DbServiceStateRunning:
				stopped, err := services.Stop(c, s)
				require.NoError(t, err)
				waitOperation(t, c, operations, stopped.OperationSrn)
			case v1.DbServiceStateStopped, v1.DbServiceStateFailed:
				// Only stopped or failed services can be deleted.
			default:
				t.Fatalf("unexpected state for %s: %s", s, service.State)
			}
			deleted, err := services.Delete(c, s)
			require.NoError(t, err)
			waitOperation(t, c, operations, deleted.OperationSrn)
			return
		}
	}, 30*time.Minute)

	waitOperation(t, ctx, operations, created.OperationSrn)
	items, err := services.List(ctx)
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(items, func(item v1.DbService) bool {
		return item.ServiceSrn == created.ServiceSrn && item.Name == name
	}))

	history, err := operations.List(ctx, s)
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(history, func(item v1.Operation) bool {
		return item.OperationSrn == created.OperationSrn && item.Operation == "provision"
	}))

	notifications, err := db.NewNotificationOp(client).List(ctx, db.NotificationsListParams{ServiceSRN: s, Limit: new(2)})
	require.NoError(t, err)
	require.LessOrEqual(t, len(notifications), 2)
	for _, notification := range notifications {
		require.Equal(t, created.ServiceSrn, notification.ServiceSrn)
	}

	updated, err := services.PatchConfig(ctx, s, v1.ConfigChangeRequest{Name: v1.NewOptString(name + "-updated")})
	require.NoError(t, err)
	if updated.OperationSrn != "" {
		waitOperation(t, ctx, operations, v1.SRN(updated.OperationSrn))
	}

	service, err := services.Read(ctx, s)
	require.NoError(t, err)
	require.Equal(t, name+"-updated", service.Name)

	changed, err := services.UpdatePassword(ctx, s, v1.PasswordChangeRequest{Password: v1.DbPassword(rand.Text())})
	require.NoError(t, err)
	waitOperation(t, ctx, operations, changed.OperationSrn)

	stopped, err := services.Stop(ctx, s)
	require.NoError(t, err)
	waitOperation(t, ctx, operations, stopped.OperationSrn)

	service, err = services.Read(ctx, s)
	require.NoError(t, err)
	require.Equal(t, v1.DbServiceStateStopped, service.State)

	started, err := services.Start(ctx, s)
	require.NoError(t, err)

	waitOperation(t, ctx, operations, started.OperationSrn)
	service, err = services.Read(ctx, s)
	require.NoError(t, err)
	require.Equal(t, v1.DbServiceStateRunning, service.State)
}

func waitOperation(t *testing.T, ctx context.Context, operations db.OperationAPI, id v1.SRN) {
	t.Helper()

	s, err := srn.Parse(string(id))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()

	for {
		op, err := operations.Read(ctx, s)
		require.NoError(t, err)
		require.Equal(t, id, op.OperationSrn)

		switch op.State {
		case "succeeded":
			return
		case "accepted", "running":
			select {
			case <-ctx.Done():
				t.Fatalf("waiting for %s: %v", id, ctx.Err())
			case <-time.After(5 * time.Second):
			}
		default:
			t.Fatalf("operation %s: %s: %+v", id, op.State, op.Error)
		}
	}
}
