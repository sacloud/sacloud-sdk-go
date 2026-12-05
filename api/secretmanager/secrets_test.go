// Copyright 2026- The sacloud/sacloud-sdk-go authors
// SPDX-License-Identifier: Apache-2.0

package secretmanager_test

import (
	"context"
	"net/http"
	"os"
	"sort"
	"strconv"
	"testing"

	sm "github.com/sacloud/sacloud-sdk-go/api/secretmanager"
	v1 "github.com/sacloud/sacloud-sdk-go/api/secretmanager/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSecretOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := sm.NewSecretOp(c, "test")
	require.NotNil(t, op)
}

func secretOp(t *testing.T, v any, s ...int) sm.SecretAPI {
	return sm.NewSecretOp(MockedClient(t, &v, s...), "test")
}

func TestSecretOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.PaginatedSecretResponseList
		expected.SetFake()
		var secret v1.SecretResponse
		secret.SetFake()
		secret.SetLatestVersion(1)
		expected.SetSecrets([]v1.SecretResponse{secret})

		res, err := secretOp(t, expected).List(t.Context(), new(10), new(0))

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, expected.Secrets, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := secretOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), new(0), new(0))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestSecretOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var r v1.WrappedCreateSecretResponse
		r.SetFake()
		r.Secret.SetLatestVersion(1)
		expected := r.GetSecret()

		actual, err := secretOp(t, r, http.StatusCreated).Create(t.Context(), v1.CreateSecretRequest{
			Name:  "Sec1",
			Value: "SecretValue",
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := secretOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), v1.CreateSecretRequest{
			Name:  "Sec1",
			Value: "SecretValue",
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestSecretOp_Update(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var r v1.WrappedCreateSecretResponse
		r.SetFake()
		r.Secret.SetLatestVersion(1)
		expected := r.GetSecret()

		actual, err := secretOp(t, r, http.StatusCreated).Update(t.Context(), v1.CreateSecretRequest{
			Name:  "Sec1",
			Value: "SecretValue2",
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := secretOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), v1.CreateSecretRequest{
			Name:  "Sec1",
			Value: "SecretValue2",
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestSecretOp_Unveil(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedUnveilResponse
		r.SetFake()
		expected := r.GetSecret()

		actual, err := secretOp(t, r).Unveil(t.Context(), sm.UnveilParams{
			Name:    "Sec1",
			Version: new(1),
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := secretOp(t, fakeBadRequest, http.StatusBadRequest).Unveil(t.Context(), sm.UnveilParams{
			Name: "Sec1",
		})

		require.Error(t, err)
		require.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "<<details redacted>>")
	})
}

func TestSecretOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := secretOp(t, nil, http.StatusNoContent).Delete(t.Context(), "Sec1")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := secretOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestSecretAPI(t *testing.T) {
	ctx := t.Context()
	vaultOp := sm.NewVaultOp(IntegratedClient(t))
	keyId := os.Getenv("SAKURA_KMS_KEY_ID")

	vault, err := vaultOp.Create(ctx, sm.CreateVaultParams{
		Name:        "vault for secret test",
		Description: new("vault for secret test"),
		KmsKeyID:    keyId,
		Tags:        []string{"Test"},
	})
	require.NoError(t, err)

	vaultID, ok := vault.ID.Get()
	require.True(t, ok)

	testutil.Cleanup(t, func(c context.Context) {
		_ = vaultOp.Delete(c, vaultID)
	})

	secOp := sm.NewSecretOp(IntegratedClient(t), vaultID)

	t.Run("smoke", func(t *testing.T) {
		for i := range 2 {
			resCreate, err := secOp.Create(ctx, v1.CreateSecretRequest{
				Name:  "Sec1",
				Value: "SecretValue" + strconv.Itoa(i),
			})
			require.NoError(t, err)
			require.Equal(t, i+1, resCreate.LatestVersion)
		}
		resCreate, err := secOp.Create(ctx, v1.CreateSecretRequest{
			Name:  "Sec2",
			Value: "SV22",
		})
		require.NoError(t, err)
		assert.Equal(t, 1, resCreate.LatestVersion)

		resList, err := secOp.List(ctx, new(10), new(0))
		assert.NoError(t, err)

		sort.Slice(resList, func(i, j int) bool { return resList[i].Name < resList[j].Name })
		require.Len(t, resList, 2)
		assert.Equal(t, "Sec1", resList[0].Name)
		assert.Equal(t, 2, resList[0].LatestVersion)
		assert.Equal(t, "Sec2", resList[1].Name)
		assert.Equal(t, 1, resList[1].LatestVersion)

		for i := range 2 {
			resUn, err := secOp.Unveil(ctx, sm.UnveilParams{
				Name:    "Sec1",
				Version: new(i + 1),
			})
			assert.NoError(t, err)
			assert.Equal(t, "SecretValue"+strconv.Itoa(i), resUn.Value)
		}

		err = secOp.Delete(ctx, "Sec1")
		require.NoError(t, err)
		err = secOp.Delete(ctx, "Sec2")
		require.NoError(t, err)
	})
}
