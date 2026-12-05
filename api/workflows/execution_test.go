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
	"time"

	"github.com/sacloud/sacloud-sdk-go/api/workflows"
	v1 "github.com/sacloud/sacloud-sdk-go/api/workflows/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func executionOp(t *testing.T, response any, status ...int) workflows.ExecutionAPI {
	t.Helper()
	return workflows.NewExecutionOp(MockedClient(t, response, status...))
}

func TestNewExecutionOp(t *testing.T) {
	require.NotNil(t, executionOp(t, nil))
}

func TestExecutionCreate(t *testing.T) {
	request := v1.NewOptCreateExecutionReq(v1.CreateExecutionReq{Args: v1.NewOptString(`{"n": 10}`)})

	t.Run("201", func(t *testing.T) {
		var response v1.CreateExecutionCreated
		response.SetFake()
		response.Execution.Workflow.Tags = []v1.CreateExecutionCreatedExecutionWorkflowTagsItem{}
		response.Execution.Workflow.ServicePrincipalId = v1.NewOptCreateExecutionCreatedExecutionWorkflowServicePrincipalId(
			v1.NewStringCreateExecutionCreatedExecutionWorkflowServicePrincipalId("123456789012"),
		)
		response.Execution.Workflow.SetCreatedAt(localnow)
		response.Execution.Workflow.SetUpdatedAt(localnow)
		response.Execution.SetCreatedAt(localnow)
		response.Execution.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Execution)

		result, err := executionOp(t, &response, http.StatusCreated).Create(t.Context(), "workflow-id", request)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), "workflow-id", request)
		assertBadRequest(t, err)
	})
}

func TestExecutionList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ListExecutionsOK
		response.SetFake()
		response.Executions = []v1.ListExecutionsOKExecutionsItem{}
		expected := jsonify(t, response)

		result, err := executionOp(t, &response).List(t.Context(), v1.ListExecutionsParams{ID: "workflow-id"})

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListExecutionsParams{ID: "workflow-id"})
		assertBadRequest(t, err)
	})
}

func TestExecutionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ReadExecutionOK
		response.SetFake()
		response.Execution.Workflow.Tags = []v1.ReadExecutionOKExecutionWorkflowTagsItem{}
		response.Execution.Workflow.ServicePrincipalId = v1.NewOptReadExecutionOKExecutionWorkflowServicePrincipalId(
			v1.NewStringReadExecutionOKExecutionWorkflowServicePrincipalId("123456789012"),
		)
		response.Execution.Workflow.SetCreatedAt(localnow)
		response.Execution.Workflow.SetUpdatedAt(localnow)
		response.Execution.SetCreatedAt(localnow)
		response.Execution.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Execution)

		result, err := executionOp(t, &response).Read(t.Context(), "workflow-id", response.Execution.ExecutionId)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "workflow-id", "execution-id")
		assertBadRequest(t, err)
	})

	t.Run("404", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "workflow-id", "execution-id")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestExecutionCancel(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.CancelExecutionOK
		response.SetFake()
		response.Execution.Workflow.Tags = []v1.CancelExecutionOKExecutionWorkflowTagsItem{}
		response.Execution.Workflow.ServicePrincipalId = v1.NewOptCancelExecutionOKExecutionWorkflowServicePrincipalId(
			v1.NewStringCancelExecutionOKExecutionWorkflowServicePrincipalId("123456789012"),
		)
		response.Execution.Workflow.SetCreatedAt(localnow)
		response.Execution.Workflow.SetUpdatedAt(localnow)
		response.Execution.SetCreatedAt(localnow)
		response.Execution.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Execution)

		result, err := executionOp(t, &response).Cancel(t.Context(), "workflow-id", response.Execution.ExecutionId)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusBadRequest).Cancel(t.Context(), "workflow-id", "execution-id")
		assertBadRequest(t, err)
	})
}

func TestExecutionDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.DeleteExecutionOK
		response.SetFake()
		err := executionOp(t, &response, http.StatusOK).Delete(t.Context(), "workflow-id", "execution-id")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := executionOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "workflow-id", "execution-id")
		assertBadRequest(t, err)
	})
}

func TestExecutionListHistory(t *testing.T) {
	params := v1.ListExecutionHistoriesParams{ID: "workflow-id", ExecutionId: "execution-id"}

	t.Run("200", func(t *testing.T) {
		var response v1.ListExecutionHistoriesOK
		response.SetFake()
		response.Histories = []v1.ListExecutionHistoriesOKHistoriesItem{}
		expected := jsonify(t, response)

		result, err := executionOp(t, &response).ListHistory(t.Context(), params)

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := executionOp(t, fakeBadRequest, http.StatusBadRequest).ListHistory(t.Context(), params)
		assertBadRequest(t, err)
	})
}

func TestExecutionAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)

	// setup
	workflowAPI := workflows.NewWorkflowOp(client)
	workflow, err := workflowAPI.Create(ctx, v1.CreateWorkflowReq{
		Name:    "test-workflow",
		Runbook: sampleRunbook,
		Publish: true, // workflow executable only when published
		Logging: false,
	})
	require.NoError(t, err)
	require.NotNil(t, workflow)
	testutil.Cleanup(t, func(c context.Context) {
		time.Sleep(10 * time.Second) // wait for execution to be done/cancelled
		err := workflowAPI.Delete(c, workflow.ID)
		require.NoError(t, err)
	}, 30*time.Second) // grace for the sleep above, plus the Delete call

	executionAPI := workflows.NewExecutionOp(client)

	// Create
	respCreate, err := executionAPI.Create(ctx, workflow.ID, v1.NewOptCreateExecutionReq(v1.CreateExecutionReq{
		Args: v1.NewOptString(`{"maxNumber": 100000}`), // run longer so that it can be cancelled later
	}))
	require.NoError(t, err)
	require.NotNil(t, respCreate)
	assert.Equal(t, workflow.ID, respCreate.Workflow.ID)
	assert.Equal(t, `{"maxNumber": 100000}`, respCreate.Args)

	// Read
	respRead, err := executionAPI.Read(ctx, workflow.ID, respCreate.ExecutionId)
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, workflow.ID, respRead.Workflow.ID)
	assert.Equal(t, respCreate.CreatedAt, respRead.CreatedAt)

	// Cancel
	respCancel, err := executionAPI.Cancel(ctx, workflow.ID, respCreate.ExecutionId)
	require.NoError(t, err)
	require.NotNil(t, respCancel)
	assert.Equal(t, workflow.ID, respCreate.Workflow.ID)

	// List
	respList, err := executionAPI.List(ctx, v1.ListExecutionsParams{
		ID: workflow.ID,
	})
	require.NoError(t, err)
	require.NotNil(t, respList)
	found := false
	for _, execution := range respList.Executions {
		if execution.ExecutionId == respCreate.ExecutionId {
			found = true
			assert.Equal(t, workflow.ID, execution.Workflow.ID)
			assert.Equal(t, respCreate.CreatedAt, execution.CreatedAt)
		}
	}
	assert.True(t, found, "Created Execution not found in list")

	// ListHistory
	respListHistory, err := executionAPI.ListHistory(ctx, v1.ListExecutionHistoriesParams{
		ID:          workflow.ID,
		ExecutionId: respCreate.ExecutionId,
	})
	require.NoError(t, err)
	require.NotNil(t, respListHistory)

	// Delete
	// NOTE: Cancelが完了するまで409で失敗するので、完了するまでリトライする。
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		err = executionAPI.Delete(ctx, workflow.ID, respCreate.ExecutionId)
		require.NoError(c, err)
	}, 30*time.Second, 5*time.Second, "Delete execution failed")
}
