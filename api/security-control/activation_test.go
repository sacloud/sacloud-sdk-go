// Copyright 2026- The security-control-api-go Authors
// SPDX-License-Identifier: Apache-2.0

package securitycontrol_test

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	sc "github.com/sacloud/sacloud-sdk-go/api/security-control"
	v1 "github.com/sacloud/sacloud-sdk-go/api/security-control/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertJSONEqual(t *testing.T, expected, actual any) {
	t.Helper()

	e, err := json.Marshal(expected)
	require.NoError(t, err)
	a, err := json.Marshal(actual)
	require.NoError(t, err)
	assert.JSONEq(t, string(e), string(a))
}

func TestNewActivationOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := sc.NewActivationOp(c)
	require.NotNil(t, op)
}

func activationOp(t *testing.T, v any, s ...int) sc.ActivationAPI {
	return sc.NewActivationOp(MockedClient(t, &v, s...))
}

func TestActivationOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var expected v1.ActivationOutput
		expected.SetFake()

		actual, err := activationOp(t, &expected, http.StatusCreated).Create(t.Context(), "test-service-principal-id")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := activationOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), "")

		assertAPIError(t, err, "Activation.Create", http.StatusBadRequest, "invalid")
	})
}

func TestActivationOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ActivationOutput
		expected.SetFake()

		actual, err := activationOp(t, &expected).Read(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := activationOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context())

		assertAPIError(t, err, "Activation.Read", http.StatusNotFound, "not_found")
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestActivationOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ActivationOutput
		expected.SetFake()

		actual, err := activationOp(t, &expected).Update(t.Context(), "test-service-principal-id", true)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assertJSONEqual(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := activationOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", false)

		assertAPIError(t, err, "Activation.Update", http.StatusBadRequest, "invalid")
	})
}

func TestActivationAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)
	actOp := sc.NewActivationOp(client)
	respRead, err := actOp.Read(ctx)
	if saclient.IsNotFoundError(err) { // アクティベーションされてないアカウントではReadで404が返るため、それを利用してCreateをテスト
		created, err := actOp.Create(ctx, os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"))
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.True(t, created.IsActive)

		respUpdate, err := actOp.Update(ctx, os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"), false)
		require.NoError(t, err)
		require.NotNil(t, respUpdate)
		assert.False(t, respUpdate.IsActive)
	} else {
		require.NoError(t, err)
		require.NotNil(t, respRead)
		assert.True(t, respRead.AutomatedActionLimit > 0)

		respUpdate, err := actOp.Update(ctx, os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"), false)
		require.NoError(t, err)
		require.NotNil(t, respUpdate)
		assert.False(t, respUpdate.IsActive)
	}

	respUpdate, err := actOp.Update(ctx, os.Getenv("SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID"), true)
	require.NoError(t, err)
	require.NotNil(t, respUpdate)
	assert.True(t, respUpdate.IsActive)

	res, err := actOp.Read(ctx)
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.True(t, res.IsActive)
	assert.True(t, res.AutomatedActionLimit > 0)
}
