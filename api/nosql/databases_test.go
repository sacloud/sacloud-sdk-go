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

func TestNewDatabaseOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := nosql.NewDatabaseOp(c)
	require.NotNil(t, op)
}

func databaseOp(t *testing.T, v any, s ...int) nosql.DatabaseAPI {
	return nosql.NewDatabaseOp(MockedClient(t, &v, s...))
}

func fakeDatabase() *v1.NosqlApplianceResponse {
	var item v1.NosqlApplianceResponse
	item.SetFake()
	// the generated faker leaves these fields with values that don't pass
	// validation, so fix them up here.
	item.Interfaces = []v1.NilNosqlApplianceResponseInterfacesItem{}
	item.Remark.Value.Nosql.Value.DatabaseVersion = v1.NewOptString("1.0.0")
	item.Remark.Value.Nosql.Value.Nodes = v1.NewOptInt(1)
	item.Remark.Value.Nosql.Value.Port = v1.NewOptInt(12345)
	return &item
}

// fakeAppliance returns a fake v1.NosqlAppliance whose fields pass validation.
func fakeAppliance() *v1.NosqlAppliance {
	var item v1.NosqlAppliance
	item.SetFake()
	item.Interfaces = []v1.NilNosqlApplianceInterfacesItem{}
	item.Settings.Value.Password = v1.NewOptPassword("longenoughpassword12")
	item.Remark.Value.Nosql.DatabaseVersion = v1.NewOptNilString("1.0.0")
	item.Remark.Value.Nosql.Nodes = v1.NewOptNilInt(1)
	item.Remark.Value.Nosql.Port = v1.NewOptNilInt(12345)
	return &item
}

func fakeDatabaseID() string {
	return "123456789012"
}

func TestDatabaseList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlListResponse
		resBody.SetFake()
		resBody.Appliances = []v1.NosqlApplianceResponse{*fakeDatabase()}
		expected := jsonify(t, resBody.Appliances)

		res, err := databaseOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDatabaseRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlReadResponse
		resBody.SetFake()
		resBody.Appliance = *fakeDatabase()
		expected := jsonify(t, resBody.Appliance)

		res, err := databaseOp(t, &resBody).Read(t.Context(), fakeDatabaseID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), fakeDatabaseID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := databaseOp(t, fakeNotFound, http.StatusNotFound).Read(t.Context(), fakeDatabaseID())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "not found")
	})
}

func TestDatabaseCreate(t *testing.T) {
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

		res, err := databaseOp(t, &resBody, http.StatusAccepted).Create(t.Context(), nosql.Plan100GB, req)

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

		_, err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), nosql.Plan100GB, req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDatabaseUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlSuccessResponse
		resBody.SetFake()
		resBody.Appliance.Value = *fakeAppliance()

		req := v1.NosqlUpdateRequestAppliance{}
		req.SetFake()
		req.Settings.Password = v1.NewOptPassword("longenoughpassword12")

		err := databaseOp(t, &resBody).Update(t.Context(), fakeDatabaseID(), req)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.NosqlUpdateRequestAppliance{}
		req.SetFake()
		req.Settings.Password = v1.NewOptPassword("longenoughpassword12")

		err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakeDatabaseID(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDatabaseDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlSuccessResponse
		resBody.SetFake()
		resBody.Appliance.Value = *fakeAppliance()

		err := databaseOp(t, &resBody).Delete(t.Context(), fakeDatabaseID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeDatabaseID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDatabaseApplyChanges(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlIsOkResponse
		resBody.SetFake()

		err := databaseOp(t, &resBody).ApplyChanges(t.Context(), fakeDatabaseID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).ApplyChanges(t.Context(), fakeDatabaseID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDatabaseGetStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlStatusResponse
		resBody.SetFake()
		resBody.Appliance.Value.SettingsResponse.Value.Nosql.Value.Jobs = []v1.NosqlStatusResponseApplianceSettingsResponseNosqlJobsItem{}
		resBody.Appliance.Value.SettingsResponse.Value.Nosql.Value.AddNodes = []v1.NosqlStatusResponseApplianceSettingsResponseNosqlAddNodesItem{}
		expected := jsonify(t, resBody.Appliance.Value.SettingsResponse.Value.Nosql.Value)

		res, err := databaseOp(t, &resBody).GetStatus(t.Context(), fakeDatabaseID())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := databaseOp(t, fakeBadRequest, http.StatusBadRequest).GetStatus(t.Context(), fakeDatabaseID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
