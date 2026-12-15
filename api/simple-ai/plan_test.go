// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai_test

import (
	"context"
	"testing"

	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanAPI(t *testing.T) {
	testutil.PreCheckAuthEnvs(t)

	ctx := context.Background()
	var theClient saclient.Client
	client, err := simpleai.NewClient(&theClient)
	require.NoError(t, err)

	planOp := simpleai.NewPlanOp(client)
	plans, err := planOp.List(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, plans, "no plans available")

	plan, err := planOp.Read(ctx, plans[0].ID)
	require.NoError(t, err)
	require.NotNil(t, plan)
	assert.Equal(t, plans[0].ID, plan.ID)
	assert.Equal(t, plans[0].Name, plan.Name)
}
