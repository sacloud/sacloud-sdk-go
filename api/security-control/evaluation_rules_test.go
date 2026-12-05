// Copyright 2026- The security-control-api-go Authors
// SPDX-License-Identifier: Apache-2.0

package securitycontrol_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	sc "github.com/sacloud/sacloud-sdk-go/api/security-control"
	v1 "github.com/sacloud/sacloud-sdk-go/api/security-control/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeBadRequest is a security-control API-shaped error response body
// (RFC7807-style problem details, cf. v1.BadRequest). Note that BadRequest's
// status and detail fields are enums: the only legal values are 400 and
// "invalid" respectively.
var fakeBadRequest = map[string]any{
	"title":  "Bad Request",
	"status": 400,
	"detail": "invalid",
}

// fakeNotFound is like fakeBadRequest, but for v1.NotFound. Its only legal
// status and detail values are 404 and "not_found".
var fakeNotFound = map[string]any{
	"title":  "Not Found",
	"status": 404,
	"detail": "not_found",
}

// assertAPIError asserts that err is an API error converted from a problem
// details response, with the given method name, HTTP status code and detail.
func assertAPIError(t *testing.T, err error, method string, code int, detail string) {
	t.Helper()
	require.Error(t, err)
	require.Equal(t, code, saclient.StatusCodeOf(err))
	assert.ErrorContains(t, err, method)
	assert.ErrorContains(t, err, fmt.Sprintf("API Error %d", code))
	assert.ErrorContains(t, err, detail)
}

func TestNewEvaluationRulesOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := sc.NewEvaluationRulesOp(c)
	require.NotNil(t, op)
}

func evaluationRulesOp(t *testing.T, v any, s ...int) sc.EvaluationRulesAPI {
	return sc.NewEvaluationRulesOp(MockedClient(t, &v, s...))
}

func TestEvaluationRulesOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListEvaluationRulesOK
		expected.SetFake()
		var rule v1.EvaluationRule
		rule.SetFake()
		expected.SetItems([]v1.EvaluationRule{rule})

		res, err := evaluationRulesOp(t, &expected).List(t.Context(), v1.ListEvaluationRulesParams{PageSize: v1.NewOptInt(10)})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Items, 1)
		assertJSONEqual(t, expected.Items, res.Items)
	})

	t.Run("400", func(t *testing.T) {
		_, err := evaluationRulesOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), v1.ListEvaluationRulesParams{})

		assertAPIError(t, err, "EvaluationRules.List", http.StatusBadRequest, "invalid")
	})
}

func TestEvaluationRulesOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.EvaluationRule
		expected.SetFake()

		actual, err := evaluationRulesOp(t, &expected).Read(t.Context(), "test")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := evaluationRulesOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), "")

		assertAPIError(t, err, "EvaluationRules.Read", http.StatusNotFound, "not_found")
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestEvaluationRulesOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.EvaluationRule
		expected.SetFake()
		var input v1.EvaluationRuleInput
		input.SetFake()

		actual, err := evaluationRulesOp(t, &expected).Update(t.Context(), "test", &input)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var input v1.EvaluationRuleInput
		input.SetFake()

		_, err := evaluationRulesOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", &input)

		assertAPIError(t, err, "EvaluationRules.Update", http.StatusBadRequest, "invalid")
	})
}

func TestEvaluationRulesAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)
	erOp := sc.NewEvaluationRulesOp(client)
	rules, err := erOp.List(ctx, v1.ListEvaluationRulesParams{PageSize: v1.NewOptInt(10)})
	require.NoError(t, err)
	require.NotNil(t, rules)
	assert.NotEmpty(t, rules.Items)

	respRead, err := erOp.Read(ctx, "server-no-public-ip")
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, "server-no-public-ip", string(respRead.Rule.OneOf.Type))

	zones := []string{"is1a", "is1b", "tk1a", "tk1b"}
	respUpdate, err := erOp.Update(ctx, "server-no-public-ip", sc.SetupEvaluationRuleInput(&sc.EvaluationRuleInputParams{
		ID:                 "server-no-public-ip",
		ServicePrincipalID: os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"),
		Targets:            zones,
		Enabled:            !respRead.IsEnabled,
	}))
	require.NoError(t, err)
	require.NotNil(t, respUpdate)
	assert.Equal(t, !respRead.IsEnabled, respUpdate.IsEnabled)
	assert.Equal(t, "server-no-public-ip", string(respUpdate.Rule.OneOf.Type))
	if respUpdate.IsEnabled {
		assert.Equal(t, []string{"resource-viewer"}, respUpdate.IamRolesRequired)
		assert.Equal(t, zones, respUpdate.Rule.OneOf.ServerNoPublicIP.Parameter.Value.Zones)
	}
}
