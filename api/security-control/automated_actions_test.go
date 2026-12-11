// Copyright 2026- The security-control-api-go Authors
// SPDX-License-Identifier: Apache-2.0

package securitycontrol_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	sc "github.com/sacloud/sacloud-sdk-go/api/security-control"
	v1 "github.com/sacloud/sacloud-sdk-go/api/security-control/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAutomatedActionsOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := sc.NewAutomatedActionsOp(c)
	require.NotNil(t, op)
}

func automatedActionsOp(t *testing.T, v any, s ...int) sc.AutomatedActionsAPI {
	return sc.NewAutomatedActionsOp(MockedClient(t, &v, s...))
}

func TestAutomatedActionsOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListAutomatedActionsOK
		expected.SetFake()
		var action v1.AutomatedActionOutput
		action.SetFake()
		expected.SetItems([]v1.AutomatedActionOutput{action})

		res, err := automatedActionsOp(t, &expected).List(t.Context(), v1.ListAutomatedActionsParams{PageSize: v1.NewOptInt(10)})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Items, 1)
		assertJSONEqual(t, expected.Items, res.Items)
	})

	t.Run("400", func(t *testing.T) {
		_, err := automatedActionsOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListAutomatedActionsParams{})

		assertAPIError(t, err, "AutomatedActions.List", http.StatusBadRequest, "invalid")
	})
}

func TestAutomatedActionsOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var expected v1.AutomatedActionOutput
		expected.SetFake()
		var input v1.AutomatedActionInput
		input.SetFake()

		actual, err := automatedActionsOp(t, &expected, http.StatusCreated).Create(t.Context(), &input)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var input v1.AutomatedActionInput
		input.SetFake()

		_, err := automatedActionsOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), &input)

		assertAPIError(t, err, "AutomatedActions.Create", http.StatusBadRequest, "invalid")
	})
}

func TestAutomatedActionsOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.AutomatedActionOutput
		expected.SetFake()

		actual, err := automatedActionsOp(t, &expected).Read(t.Context(), "test")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := automatedActionsOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), "")

		assertAPIError(t, err, "AutomatedActions.Read", http.StatusNotFound, "not_found")
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestAutomatedActionsOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.AutomatedActionOutput
		expected.SetFake()
		var input v1.AutomatedActionInput
		input.SetFake()

		actual, err := automatedActionsOp(t, &expected).Update(t.Context(), "test", &input)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var input v1.AutomatedActionInput
		input.SetFake()

		_, err := automatedActionsOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", &input)

		assertAPIError(t, err, "AutomatedActions.Update", http.StatusBadRequest, "invalid")
	})
}

func TestAutomatedActionsOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := automatedActionsOp(t, nil, http.StatusNoContent).Delete(t.Context(), "test")

		require.NoError(t, err)
	})

	t.Run("404", func(t *testing.T) {
		err := automatedActionsOp(t, fakeNotFound, http.StatusNotFound).Delete(t.Context(), "")

		assertAPIError(t, err, "AutomatedActions.Delete", http.StatusNotFound, "not_found")
	})
}

func TestAutomatedActionsAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)
	aaOp := sc.NewAutomatedActionsOp(client)
	list, err := aaOp.List(ctx, v1.ListAutomatedActionsParams{PageSize: v1.NewOptInt(10)})
	require.NoError(t, err)
	require.NotNil(t, list)

	respCreate, err := aaOp.Create(ctx, &v1.AutomatedActionInput{
		Name:        "example-action",
		Description: v1.NewOptString("example automated action"),
		IsEnabled:   true,
		Action: v1.ActionDefinition{
			OneOf: v1.ActionDefinitionSum{
				Type: v1.ActionDefinitionSumType("simpleNotification"),
				ActionDefinitionSimpleNotification: v1.ActionDefinitionSimpleNotification{
					ActionType: v1.ActionDefinitionSimpleNotificationActionType("simpleNotification"),
					ActionParameter: v1.SakuraSimpleNotification{
						ServicePrincipalId:  os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"),
						NotificationGroupId: os.Getenv("SAKURA_SIMPLE_NOTIFICATION_GROUP_ID"),
					},
				},
			},
		},
		ExecutionCondition: `event.evaluationResult.status == "REJECTED" && event.evaluationResult.severity in ["HIGH", "CRITICAL"]`,
	})
	testutil.Cleanup(t, func(c context.Context) {
		err := aaOp.Delete(c, string(respCreate.AutomatedActionId))
		require.NoError(t, err)
	})

	require.NoError(t, err)
	require.NotNil(t, respCreate)
	assert.NotEmpty(t, respCreate.AutomatedActionId)

	respRead, err := aaOp.Read(ctx, string(respCreate.AutomatedActionId))
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, "example-action", respRead.Name)
	assert.Equal(t, "example automated action", respRead.Description.Value)
	assert.True(t, respRead.IsEnabled)
	assert.Equal(t, "simpleNotification", string(respRead.Action.OneOf.Type))
	assert.Equal(t, `event.evaluationResult.status == "REJECTED" && event.evaluationResult.severity in ["HIGH", "CRITICAL"]`, respRead.ExecutionCondition)

	respUpdate, err := aaOp.Update(ctx, string(respCreate.AutomatedActionId), &v1.AutomatedActionInput{
		Name:        "example-action",
		Description: v1.NewOptString("updated automated action"),
		IsEnabled:   false,
		Action: v1.ActionDefinition{
			OneOf: v1.ActionDefinitionSum{
				Type: v1.ActionDefinitionSumType("simpleNotification"),
				ActionDefinitionSimpleNotification: v1.ActionDefinitionSimpleNotification{
					ActionType: v1.ActionDefinitionSimpleNotificationActionType("simpleNotification"),
					ActionParameter: v1.SakuraSimpleNotification{
						ServicePrincipalId:  os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"),
						NotificationGroupId: os.Getenv("SAKURA_SIMPLE_NOTIFICATION_GROUP_ID"),
					},
				},
			},
		},
		ExecutionCondition: `event.evaluationResult.status == "REJECTED"`,
	})
	require.NoError(t, err)
	require.NotNil(t, respUpdate)
	assert.Equal(t, "updated automated action", respUpdate.Description.Value)
	assert.Equal(t, `event.evaluationResult.status == "REJECTED"`, respUpdate.ExecutionCondition)

	// List
	respList, err := aaOp.List(ctx, v1.ListAutomatedActionsParams{PageSize: v1.NewOptInt(10)})
	require.NoError(t, err)
	require.NotNil(t, respList)
	assert.Equal(t, len(list.Items)+1, len(respList.Items))
}
