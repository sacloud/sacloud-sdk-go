// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package dedicatedstorage_test

import (
	"net/http"
	"testing"

	dedicatedstorage "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage"
	v1 "github.com/sacloud/sacloud-sdk-go/api/dedicated-storage/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewContractOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := dedicatedstorage.NewContractOp(c)
	require.NotNil(t, op)
}

func contractOp(t *testing.T, v any, s ...int) dedicatedstorage.ContractAPI {
	return dedicatedstorage.NewContractOp(MockedClient(t, &v, s...))
}

func fakeContract() *v1.DedicatedStorageContract {
	var item v1.DedicatedStorageContract
	item.SetFake()
	// the API decoder rejects a JSON null for the Tags array
	item.Tags = []string{"tag1", "tag2"}
	return &item
}

func TestContractList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractsListResponse
		resBody.SetFake()
		resBody.DedicatedStorageContracts = []v1.DedicatedStorageContract{*fakeContract()}
		expected := jsonify(t, resBody.DedicatedStorageContracts)

		res, err := contractOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res.DedicatedStorageContracts)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractResponse
		resBody.SetFake()
		resBody.DedicatedStorageContract = *fakeContract()
		expected := jsonify(t, resBody.DedicatedStorageContract)

		res, err := contractOp(t, &resBody).Read(t.Context(), 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractResponse
		resBody.SetFake()
		resBody.DedicatedStorageContract = *fakeContract()
		expected := jsonify(t, resBody.DedicatedStorageContract)

		req := v1.CreateDedicatedStorageContractRequest{}
		req.SetFake()

		res, err := contractOp(t, &resBody, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateDedicatedStorageContractRequest{}
		req.SetFake()

		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractResponse
		resBody.SetFake()
		resBody.DedicatedStorageContract = *fakeContract()
		expected := jsonify(t, resBody.DedicatedStorageContract)

		req := v1.UpdateDedicatedStorageContractRequest{}
		req.SetFake()

		res, err := contractOp(t, &resBody).Update(t.Context(), 1, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateDedicatedStorageContractRequest{}
		req.SetFake()

		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), 1, req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		err := contractOp(t, nil).Delete(t.Context(), 1)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := contractOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractPoolUsage(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.PoolUsageResponse
		resBody.SetFake()
		expected := jsonify(t, resBody.PoolUsage)

		res, err := contractOp(t, &resBody).PoolUsage(t.Context(), 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).PoolUsage(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractListDiskSnapshots(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DiskSnapshotsListResponse
		resBody.SetFake()
		resBody.DiskSnapshots = []v1.DiskSnapshot{*fakeSnapshot()}
		expected := jsonify(t, resBody.DiskSnapshots)

		res, err := contractOp(t, &resBody).ListDiskSnapshots(t.Context(), 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, res.DiskSnapshots)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).ListDiskSnapshots(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractListPlans(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractPlanListResponse
		resBody.SetFake()
		var plan v1.DedicatedStorageContractPlan
		plan.SetFake()
		resBody.DedicatedStorageContractPlans = []v1.DedicatedStorageContractPlan{plan}
		expected := jsonify(t, resBody.DedicatedStorageContractPlans)

		res, err := contractOp(t, &resBody).ListPlans(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, res.DedicatedStorageContractPlans)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).ListPlans(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestContractReadPlan(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.DedicatedStorageContractPlanResponse
		resBody.SetFake()
		expected := jsonify(t, resBody.DedicatedStorageContractPlan)

		res, err := contractOp(t, &resBody).ReadPlan(t.Context(), 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := contractOp(t, fakeBadRequest, http.StatusBadRequest).ReadPlan(t.Context(), 1)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
