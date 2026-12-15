// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkspaceAPI(t *testing.T) {
	testutil.PreCheckAuthEnvs(t)

	ctx := context.Background()
	var theClient saclient.Client
	client, err := simpleai.NewClient(&theClient)
	require.NoError(t, err)

	plans, err := simpleai.NewPlanOp(client).List(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, plans, "no plans available")
	planID := plans[0].ID

	workspaceOp := simpleai.NewWorkspaceOp(client)

	name := "sdk-workspace-test"
	created, err := workspaceOp.Create(ctx, &v1.CreateWorkspaceReq{PlanID: planID, Name: name})
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		err := workspaceOp.Delete(c, created.ID)
		if !saclient.IsNotFoundError(err) {
			assert.NoError(t, err)
		}
	})

	id := created.ID
	assert.NotEqual(t, uuid.Nil, id)
	assert.Equal(t, name, created.Name)
	assert.Equal(t, planID, created.Plan.ID)

	workspaces, err := workspaceOp.List(ctx)
	require.NoError(t, err)
	found := false
	for _, workspace := range workspaces {
		if workspace.ID == id {
			found = true
			assert.Equal(t, name, workspace.Name)
		}
	}
	assert.True(t, found, "created workspace not found in list")

	updatedName := name + "-updated"
	updated, err := workspaceOp.Update(ctx, id, &v1.UpdateWorkspaceReq{Name: updatedName})
	require.NoError(t, err)
	assert.Equal(t, id, updated.ID)
	assert.Equal(t, updatedName, updated.Name)

	read, err := workspaceOp.Read(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, read.ID)
	assert.Equal(t, updatedName, read.Name)

	err = workspaceOp.Delete(ctx, id)
	require.NoError(t, err)
}
