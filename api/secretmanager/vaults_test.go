// Copyright 2026- The sacloud/sacloud-sdk-go authors
// SPDX-License-Identifier: Apache-2.0

package secretmanager_test

import (
	"context"
	"net/http"
	"os"
	"sort"
	"testing"

	sm "github.com/sacloud/sacloud-sdk-go/api/secretmanager"
	v1 "github.com/sacloud/sacloud-sdk-go/api/secretmanager/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVaultOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := sm.NewVaultOp(c)
	require.NotNil(t, op)
}

var fakeBadRequest = map[string]any{
	"IsFatal": true,
	"Status":  "400 bad request",
	"Message": "bad request",
}

func vaultOp(t *testing.T, v any, s ...int) sm.VaultAPI {
	return sm.NewVaultOp(MockedClient(t, &v, s...))
}

func TestVaultOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.PaginatedVaultList
		expected.SetFake()
		var vault v1.Vault
		vault.SetFake()
		expected.SetVaults([]v1.Vault{vault})

		res, err := vaultOp(t, expected).List(t.Context(), new(10), new(0))

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, expected.Vaults, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := vaultOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), new(0), new(0))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestVaultOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedVault
		r.SetFake()
		expected := r.GetVault()

		actual, err := vaultOp(t, r).Read(t.Context(), "test")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := vaultOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})

	t.Run("404", func(t *testing.T) {
		_, err := vaultOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestVaultOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var r v1.WrappedCreateVault
		r.SetFake()
		expected := r.GetVault()

		actual, err := vaultOp(t, r, http.StatusCreated).Create(t.Context(), sm.CreateVaultParams{
			Name:        "vault from go",
			Description: new("vault from go client"),
			KmsKeyID:    "test-kms-key-id",
			Tags:        []string{"App", "Vault"},
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := vaultOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), sm.CreateVaultParams{
			Name:        "test",
			Description: nil,
			KmsKeyID:    "test-kms-key-id",
			Tags:        nil,
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestVaultOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedVault
		r.SetFake()
		expected := r.GetVault()

		actual, err := vaultOp(t, r).Update(t.Context(), "test", sm.UpdateVaultParams{
			Name:        "vault from go 2",
			Description: new("vault from go client 2"),
			Tags:        []string{"Test"},
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := vaultOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", sm.UpdateVaultParams{
			Name: "test",
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestVaultOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := vaultOp(t, nil, http.StatusNoContent).Delete(t.Context(), "test")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := vaultOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestVaultAPI(t *testing.T) {
	ctx := t.Context()
	keyId := os.Getenv("SAKURA_KMS_KEY_ID")
	vaultOp := sm.NewVaultOp(IntegratedClient(t))

	t.Run("smoke", func(t *testing.T) {
		resCreate, err := vaultOp.Create(ctx, sm.CreateVaultParams{
			Name:        "vault from go",
			Description: new("vault from go client"),
			KmsKeyID:    keyId,
			Tags:        []string{"App", "Vault"},
		})
		require.NoError(t, err)
		assert.Equal(t, "vault from go", resCreate.Name)
		vaultID, ok := resCreate.ID.Get()
		require.True(t, ok)

		testutil.Cleanup(t, func(c context.Context) {
			err := vaultOp.Delete(c, vaultID)
			require.NoError(t, err)
		})

		resList, err := vaultOp.List(ctx, new(10), new(0))
		assert.NoError(t, err)

		sort.Slice(resList, func(i, j int) bool { return resList[i].ID < resList[j].ID })
		found := false
		for _, vault := range resList {
			if vault.ID == vaultID {
				require.Equal(t, "vault from go client", vault.Description)
				found = true
			}
		}
		assert.True(t, found, "created vault not found in list")

		_, err = vaultOp.Update(ctx, vaultID, sm.UpdateVaultParams{
			Name:        "vault from go 2",
			Description: new("vault from go client 2"),
			Tags:        []string{"Test"},
		})
		assert.NoError(t, err)

		resRead, err := vaultOp.Read(ctx, vaultID)
		assert.NoError(t, err)
		assert.Equal(t, "vault from go 2", resRead.Name)
		assert.Equal(t, "vault from go client 2", resRead.Description)
	})
}
