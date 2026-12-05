// Copyright 2025- The sacloud/workflows-api-go Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package workflows_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/workflows"
	v1 "github.com/sacloud/sacloud-sdk-go/api/workflows/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func revisionOp(t *testing.T, response any, status ...int) workflows.RevisionAPI {
	t.Helper()
	return workflows.NewRevisionOp(MockedClient(t, response, status...))
}

func TestNewRevisionOp(t *testing.T) {
	require.NotNil(t, revisionOp(t, nil))
}

func TestRevisionCreate(t *testing.T) {
	request := v1.CreateRevisionReq{Runbook: sampleRunbook}

	t.Run("201", func(t *testing.T) {
		var response v1.CreateRevisionCreated
		response.SetFake()
		response.Revision.SetCreatedAt(localnow)
		response.Revision.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Revision)

		result, err := revisionOp(t, &response, http.StatusCreated).Create(t.Context(), "workflow-id", request)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := revisionOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), "workflow-id", request)
		assertBadRequest(t, err)
	})
}

func TestRevisionList(t *testing.T) {
	params := v1.ListRevisionsParams{ID: "workflow-id"}

	t.Run("200", func(t *testing.T) {
		var response v1.ListRevisionsOK
		response.SetFake()
		response.Revisions = []v1.ListRevisionsOKRevisionsItem{}
		expected := jsonify(t, response)

		result, err := revisionOp(t, &response).List(t.Context(), params)

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := revisionOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), params)
		assertBadRequest(t, err)
	})
}

func TestRevisionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ReadRevisionOK
		response.SetFake()
		response.Revision.SetCreatedAt(localnow)
		response.Revision.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Revision)

		result, err := revisionOp(t, &response).Read(t.Context(), "workflow-id", response.Revision.RevisionId)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := revisionOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "workflow-id", 1)
		assertBadRequest(t, err)
	})

	t.Run("404", func(t *testing.T) {
		_, err := revisionOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "workflow-id", 1)

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestRevisionUpdateAlias(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.UpdateRevisionAliasOK
		response.SetFake()
		response.Revision.SetCreatedAt(localnow)
		response.Revision.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Revision)

		result, err := revisionOp(t, &response).UpdateAlias(t.Context(), "workflow-id", response.Revision.RevisionId, v1.UpdateRevisionAliasReq{
			RevisionAlias: "updated-alias",
		})

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := revisionOp(t, fakeBadRequest, http.StatusBadRequest).UpdateAlias(t.Context(), "workflow-id", 1, v1.UpdateRevisionAliasReq{
			RevisionAlias: "updated-alias",
		})
		assertBadRequest(t, err)
	})
}

func TestRevisionDeleteAlias(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.DeleteRevisionAliasOK
		response.SetFake()
		err := revisionOp(t, &response, http.StatusOK).DeleteAlias(t.Context(), "workflow-id", 1)
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := revisionOp(t, fakeBadRequest, http.StatusBadRequest).DeleteAlias(t.Context(), "workflow-id", 1)
		assertBadRequest(t, err)
	})
}

func TestRevisionAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)
	workflowAPI := workflows.NewWorkflowOp(client)

	// setup
	workflow, err := workflowAPI.Create(ctx, v1.CreateWorkflowReq{
		Name:    "test-workflow",
		Runbook: sampleRunbook,
		Publish: false,
		Logging: false,
	})
	require.NoError(t, err)
	require.NotNil(t, workflow)
	testutil.Cleanup(t, func(c context.Context) {
		err := workflowAPI.Delete(c, workflow.ID)
		require.NoError(t, err)
	})

	revisionAPI := workflows.NewRevisionOp(client)

	// Create
	respCreate, err := revisionAPI.Create(ctx, workflow.ID, v1.CreateRevisionReq{
		Runbook:       sampleRunbook,
		RevisionAlias: v1.NewOptString("v1"),
	})
	require.NoError(t, err)
	require.NotNil(t, respCreate)
	assert.Equal(t, workflow.ID, respCreate.WorkflowId)
	assert.Equal(t, v1.NewOptString("v1"), respCreate.RevisionAlias)
	assert.Equal(t, sampleRunbook, respCreate.Runbook)

	// Read
	respRead, err := revisionAPI.Read(ctx, workflow.ID, respCreate.RevisionId)
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, workflow.ID, respRead.WorkflowId)
	assert.Equal(t, v1.NewOptString("v1"), respRead.RevisionAlias)

	// List
	respList, err := revisionAPI.List(ctx, v1.ListRevisionsParams{
		ID: workflow.ID,
	})
	require.NoError(t, err)
	found := false
	for _, revision := range respList.Revisions {
		if revision.RevisionId == respCreate.RevisionId {
			found = true
			assert.Equal(t, workflow.ID, revision.WorkflowId)
			assert.Equal(t, v1.NewOptString("v1"), revision.RevisionAlias)
			assert.Equal(t, respCreate.CreatedAt, revision.CreatedAt)
		}
	}
	assert.True(t, found, "Created Revision not found in list")

	// UpdateAlias
	respUpdate, err := revisionAPI.UpdateAlias(ctx, workflow.ID, respCreate.RevisionId, v1.UpdateRevisionAliasReq{
		RevisionAlias: "v2",
	})
	require.NoError(t, err)
	require.NotNil(t, respUpdate)
	assert.Equal(t, workflow.ID, respUpdate.WorkflowId)
	assert.Equal(t, v1.NewOptString("v2"), respUpdate.RevisionAlias)
	assert.Equal(t, respCreate.CreatedAt, respUpdate.CreatedAt)

	// DeleteAlias
	err = revisionAPI.DeleteAlias(ctx, workflow.ID, respCreate.RevisionId)
	require.NoError(t, err)
}
