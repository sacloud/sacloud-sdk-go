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

func TestApikeyAPI(t *testing.T) {
	testutil.PreCheckAuthEnvs(t)

	ctx := context.Background()
	var theClient saclient.Client
	client, err := simpleai.NewClient(&theClient)
	require.NoError(t, err)

	plans, err := simpleai.NewPlanOp(client).List(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, plans, "no plans available")

	workspaceOp := simpleai.NewWorkspaceOp(client)
	workspace, err := workspaceOp.Create(ctx, &v1.CreateWorkspaceReq{
		PlanID: plans[0].ID,
		Name:   "sdk-apikey-test",
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		assert.NoError(t, workspaceOp.Delete(c, workspace.ID))
	})

	apikeyOp := simpleai.NewApikeyOp(client)
	name := "sdk-apikey-test"
	created, err := apikeyOp.Create(ctx, &v1.CreateWorkspaceApiKeyReq{
		Name: name,
		Tags: []string{"sdk-test"},
	}, workspace.ID)
	require.NoError(t, err)
	testutil.Cleanup(t, func(c context.Context) {
		err := apikeyOp.Delete(c, created.ID)
		if !saclient.IsNotFoundError(err) {
			assert.NoError(t, err)
		}
	})

	id := created.ID
	assert.NotEqual(t, uuid.Nil, id)
	assert.Equal(t, name, created.Name)
	assert.Equal(t, []string{"sdk-test"}, created.Tags)
	assert.NotEmpty(t, created.Secret)

	keys, err := apikeyOp.List(ctx, workspace.ID)
	require.NoError(t, err)
	found := false
	for _, key := range keys {
		if key.ID == id {
			found = true
			assert.Equal(t, name, key.Name)
		}
	}
	assert.True(t, found, "created API key not found in list")

	updatedName := name + "-updated"
	updated, err := apikeyOp.Update(ctx, id, &v1.UpdateApiKeyReq{
		Name: updatedName,
		Tags: []string{"sdk-test-updated"},
	})
	require.NoError(t, err)
	assert.Equal(t, id, updated.ID)
	assert.Equal(t, updatedName, updated.Name)
	assert.Equal(t, []string{"sdk-test-updated"}, updated.Tags)

	read, err := apikeyOp.Read(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, read.ID)
	assert.Equal(t, updatedName, read.Name)
	assert.Equal(t, []string{"sdk-test-updated"}, read.Tags)

	err = apikeyOp.Delete(ctx, id)
	require.NoError(t, err)
}
