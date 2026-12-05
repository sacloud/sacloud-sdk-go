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
	"net/http"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/workflows"
	v1 "github.com/sacloud/sacloud-sdk-go/api/workflows/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func workflowOp(t *testing.T, response any, status ...int) workflows.WorkflowAPI {
	t.Helper()
	return workflows.NewWorkflowOp(MockedClient(t, response, status...))
}

func TestNewWorkflowOp(t *testing.T) {
	require.NotNil(t, workflowOp(t, nil))
}

func TestWorkflowCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var response v1.CreateWorkflowCreated
		response.SetFake()
		response.Workflow.Tags = []v1.CreateWorkflowCreatedWorkflowTagsItem{}
		response.Workflow.ServicePrincipalId = v1.NewOptCreateWorkflowCreatedWorkflowServicePrincipalId(
			v1.NewStringCreateWorkflowCreatedWorkflowServicePrincipalId("123456789012"),
		)
		response.Workflow.SetCreatedAt(localnow)
		response.Workflow.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Workflow)

		result, err := workflowOp(t, &response, http.StatusCreated).Create(t.Context(), v1.CreateWorkflowReq{
			Name:    "test-workflow",
			Runbook: sampleRunbook,
		})

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), v1.CreateWorkflowReq{
			Name:    "test-workflow",
			Runbook: sampleRunbook,
		})
		assertBadRequest(t, err)
	})
}

func TestWorkflowList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ListWorkflowsOK
		response.SetFake()
		response.Workflows = []v1.ListWorkflowsOKWorkflowsItem{}
		expected := jsonify(t, response)

		result, err := workflowOp(t, &response).List(t.Context(), v1.ListWorkflowsParams{})

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListWorkflowsParams{})
		assertBadRequest(t, err)
	})
}

func TestWorkflowListSuggest(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ListSuggestionsOK
		response.SetFake()
		response.Suggests = []v1.ListSuggestionsOKSuggestsItem{}
		expected := jsonify(t, response)

		result, err := workflowOp(t, &response).ListSuggest(t.Context(), v1.ListSuggestionsParams{})

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).ListSuggest(t.Context(), v1.ListSuggestionsParams{})
		assertBadRequest(t, err)
	})
}

func TestWorkflowRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ReadWorkflowOK
		response.SetFake()
		response.Workflow.Tags = []v1.ReadWorkflowOKWorkflowTagsItem{}
		response.Workflow.ServicePrincipalId = v1.NewOptReadWorkflowOKWorkflowServicePrincipalId(
			v1.NewStringReadWorkflowOKWorkflowServicePrincipalId("123456789012"),
		)
		response.Workflow.SetCreatedAt(localnow)
		response.Workflow.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Workflow)

		result, err := workflowOp(t, &response).Read(t.Context(), response.Workflow.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "workflow-id")
		assertBadRequest(t, err)
	})

	t.Run("404", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "workflow-id")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestWorkflowUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.PatchWorkflowOK
		response.SetFake()
		response.Workflow.Tags = []v1.PatchWorkflowOKWorkflowTagsItem{}
		response.Workflow.ServicePrincipalId = v1.NewOptPatchWorkflowOKWorkflowServicePrincipalId(
			v1.NewStringPatchWorkflowOKWorkflowServicePrincipalId("123456789012"),
		)
		response.Workflow.SetCreatedAt(localnow)
		response.Workflow.SetUpdatedAt(localnow)
		expected := jsonify(t, response.Workflow)

		result, err := workflowOp(t, &response).Update(t.Context(), response.Workflow.ID, v1.PatchWorkflowReq{
			Name: v1.NewOptString("updated-workflow"),
		})

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "workflow-id", v1.PatchWorkflowReq{})
		assertBadRequest(t, err)
	})
}

func TestWorkflowDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.DeleteWorkflowOK
		response.SetFake()
		err := workflowOp(t, &response, http.StatusOK).Delete(t.Context(), "workflow-id")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := workflowOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "workflow-id")
		assertBadRequest(t, err)
	})
}

func TestWorkflowAPI(t *testing.T) {
	// use IntegratedClient so that this test is gated by TESTACC the same way
	// as the billing-plan setup in TestMain; without the plan setup the
	// workflow creation would fail with 402 on accounts with no plan set.
	ctx := t.Context()
	client := IntegratedClient(t)

	workflowAPI := workflows.NewWorkflowOp(client)

	// CreateWorkflow
	respCreate, err := workflowAPI.Create(ctx, v1.CreateWorkflowReq{
		Name:    "test-workflow",
		Runbook: sampleRunbook,
		Publish: false,
		Logging: false,
	})
	require.NoError(t, err)
	require.NotNil(t, respCreate)
	assert.Equal(t, "test-workflow", respCreate.Name)

	defer func() {
		// DeleteWorkflow
		err := workflowAPI.Delete(ctx, respCreate.ID)
		require.NoError(t, err)
	}()

	// ReadWorkflow
	respRead, err := workflowAPI.Read(ctx, respCreate.ID)
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, "test-workflow", respRead.Name)
	assert.Equal(t, v1.NewOptString(""), respRead.Description) // empty
	assert.False(t, respRead.Publish)
	assert.False(t, respRead.Logging)

	// ListWorkflows
	respList, err := workflowAPI.List(ctx, v1.ListWorkflowsParams{})
	require.NoError(t, err)
	found := false
	for _, workflow := range respList.Workflows {
		if workflow.ID == respCreate.ID {
			found = true
			assert.Equal(t, "test-workflow", workflow.Name)
			assert.Equal(t, v1.NewOptString(""), workflow.Description) // empty
			assert.False(t, workflow.Publish)
			assert.False(t, workflow.Logging)
		}
	}
	assert.True(t, found, "Created Workflow not found in list")

	// ListWorkflowSuggest
	respListSuggest, err := workflowAPI.ListSuggest(ctx, v1.ListSuggestionsParams{Name: "test-workflow"})
	require.NoError(t, err)
	found = false
	for _, workflow := range respListSuggest.Suggests {
		if workflow.Name == respCreate.Name {
			found = true
			assert.Equal(t, "test-workflow", workflow.Name)
		}
	}
	assert.True(t, found, "Created Workflow not found in suggest list")

	// UpdateWorkflow
	respUpdate, err := workflowAPI.Update(ctx, respCreate.ID, v1.PatchWorkflowReq{
		Name:        v1.NewOptString("test-workflow-updated"),
		Description: v1.NewOptString("test workflow updated"),
		Publish:     v1.NewOptBool(true),
		Logging:     v1.NewOptBool(true),
	})
	require.NoError(t, err)
	require.NotNil(t, respUpdate)
	assert.Equal(t, "test-workflow-updated", respUpdate.Name)
	assert.Equal(t, v1.NewOptString("test workflow updated"), respUpdate.Description)
	assert.True(t, respUpdate.Publish)
	assert.True(t, respUpdate.Logging)
}

const sampleRunbook = `
meta:
  description: エラトステネスの篩
args:
  maxNumber:
    type: number
    description: 素数を求める最大の数
steps:
  setup:
    assign:
      sieve: ${array.fill(array.range(args.maxNumber), true)}
      primes: []
  initial:
    assign:
      _a: ${array.set(sieve, 0, false)}
      _b: ${array.set(sieve, 1, false)}
  loop:
    for:
      in: ${array.range(2, math.ceil(math.sqrt(args.maxNumber)))}
      as: index
      steps:
        if:
          switch:
            # falseだったら飛ばす
            - condition: ${sieve[index] == false}
              next: continue
            # trueだったら素数
            - condition: ${sieve[index] != false}
              steps:
                # 素数の倍数を篩にかける
                updateSieve:
                  for:
                    in: ${array.range(index * 2, args.maxNumber, index)}
                    as: n
                    steps:
                      set:
                        assign:
                          _a: ${array.set(sieve, n, false)}
        continue:
  printPrimes:
    for:
      in: ${array.range(2, args.maxNumber)}
      as: index
      steps:
        if:
          switch:
            - condition: ${sieve[index] == true}
              steps:
                push:
                  assign:
                    _a: ${array.push(primes, index)}
                log:
                  assign:
                    log: '${"素数: " + index}'
  done:
    return: ${primes}
`
