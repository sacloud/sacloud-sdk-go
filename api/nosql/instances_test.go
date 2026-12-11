// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package nosql_test

import (
	"net/http"
	"testing"

	nosql "github.com/sacloud/sacloud-sdk-go/api/nosql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/nosql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewInstanceOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := nosql.NewInstanceOp(c, fakeDatabaseID(), "tk1b")
	require.NotNil(t, op)
}

func instanceOp(t *testing.T, v any, s ...int) nosql.InstanceAPI {
	return nosql.NewInstanceOp(MockedClient(t, &v, s...), fakeDatabaseID(), "tk1b")
}

func TestInstanceGetVersion(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlVersionsResponse
		resBody.SetFake()
		resBody.Nosql.Value.UpgradableVersions = []v1.NosqlVersionsResponseNosqlUpgradableVersionsItem{}
		expected := jsonify(t, resBody.Nosql.Value)

		res, err := instanceOp(t, &resBody).GetVersion(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).GetVersion(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceUpgradeVersion(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlUpdateVersionResponse
		resBody.SetFake()
		resBody.Nosql.Value.Version = v1.NewOptString("4.0.1")

		err := instanceOp(t, &resBody).UpgradeVersion(t.Context(), "4.0.1")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).UpgradeVersion(t.Context(), "4.0.1")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceGetParameters(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlParametersResponse
		resBody.SetFake()
		var param v1.NosqlParameter
		param.SetFake()
		resBody.Nosql.Value.Parameters = []v1.NosqlParameter{param}
		expected := jsonify(t, resBody.Nosql.Value.Parameters)

		res, err := instanceOp(t, &resBody).GetParameters(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).GetParameters(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceSetParameters(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.UpdateNosqlParametersResponse
		resBody.SetFake()

		params := []v1.NosqlParameterSetting{{}}
		params[0].SetFake()

		err := instanceOp(t, &resBody).SetParameters(t.Context(), params)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		params := []v1.NosqlParameterSetting{{}}
		params[0].SetFake()

		err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).SetParameters(t.Context(), params)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceGetNodeHealth(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NodeHealth
		resBody.SetFake()
		expected := jsonify(t, resBody.Nosql.Value.Status.Value)

		res, err := instanceOp(t, &resBody).GetNodeHealth(t.Context())

		require.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).GetNodeHealth(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceAddNodes(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		var resBody v1.NosqlCreateResponse
		resBody.SetFake()
		resBody.Appliance = *fakeAppliance()
		expected := jsonify(t, resBody.Appliance)

		req := v1.NosqlCreateRequestAppliance{}
		req.SetFake()
		req.Settings.Password = v1.NewOptPassword("longenoughpassword12")
		req.Remark.Servers = []v1.NosqlRemarkServersItem{}
		req.UserInterfaces = []v1.NosqlCreateRequestApplianceUserInterfacesItem{}

		res, err := instanceOp(t, &resBody, http.StatusAccepted).AddNodes(t.Context(), nosql.Plan100GB, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.NosqlCreateRequestAppliance{}
		req.SetFake()
		req.Settings.Password = v1.NewOptPassword("longenoughpassword12")
		req.Remark.Servers = []v1.NosqlRemarkServersItem{}
		req.UserInterfaces = []v1.NosqlCreateRequestApplianceUserInterfacesItem{}

		_, err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).AddNodes(t.Context(), nosql.Plan100GB, req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceRecover(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.RecoverNosqlDatabaseNodeOK
		resBody.SetFake()

		res, err := instanceOp(t, &resBody).Recover(t.Context())

		require.NoError(t, err)
		assert.Equal(t, "ok", res)
	})

	t.Run("202", func(t *testing.T) {
		var resBody v1.RecoverNosqlDatabaseNodeAccepted
		resBody.SetFake()

		res, err := instanceOp(t, &resBody, http.StatusAccepted).Recover(t.Context())

		require.NoError(t, err)
		assert.Equal(t, "in_progress", res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).Recover(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceRepair(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlRepairResponse
		resBody.SetFake()

		err := instanceOp(t, &resBody).Repair(t.Context(), "Incremental")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).Repair(t.Context(), "Incremental")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceStart(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SuccessResponse
		resBody.SetFake()

		err := instanceOp(t, &resBody).Start(t.Context())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).Start(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInstanceStop(t *testing.T) {
	t.Run("202", func(t *testing.T) {
		var resBody v1.SuccessResponse
		resBody.SetFake()

		err := instanceOp(t, &resBody, http.StatusAccepted).Stop(t.Context())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := instanceOp(t, fakeBadRequest, http.StatusBadRequest).Stop(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
