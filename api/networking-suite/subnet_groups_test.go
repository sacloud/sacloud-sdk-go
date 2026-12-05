// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuite_test

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/envvar"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

func TestNewSubnetGroupsOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := networkingsuite.NewSubnetGroupsOp(c)
	require.NotNil(t, op)
}

func subnetGroupOp(t *testing.T, v any, s ...int) networkingsuite.SubnetGroupsAPI {
	return networkingsuite.NewSubnetGroupsOp(MockedClient(t, &v, s...))
}

func fakeSubnetGroup() *v1.ReadSubnetGroup {
	var item v1.ReadSubnetGroup
	item.SetFake()
	return &item
}

func fakeSubnetGroupSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1c:sakura.networking-suite.subnet-group:1234567890")
}

func TestSubnetGroupList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetGroupListResponse
		resBody.SetFake()
		resBody.SubnetGroups = []v1.ReadSubnetGroup{*fakeSubnetGroup()}
		expected := jsonify(t, resBody.SubnetGroups)

		res, err := subnetGroupOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		// the generated decoder for listSubnetGroups only accepts 200
		_, err := subnetGroupOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code: 400")
	})
}

func TestSubnetGroupRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetGroupResponse
		resBody.SetFake()
		resBody.SubnetGroup = *fakeSubnetGroup()
		expected := jsonify(t, resBody.SubnetGroup)

		res, err := subnetGroupOp(t, &resBody).Read(t.Context(), fakeSubnetGroupSRN())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := subnetGroupOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), fakeSubnetGroupSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := subnetGroupOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), fakeSubnetGroupSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetGroupCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v1.CreatedSubnetGroupResponse
		resBody.SetFake()
		resBody.SubnetGroup = *fakeSubnetGroup()
		expected := jsonify(t, resBody.SubnetGroup)

		req := v1.CreateSubnetGroup{}
		req.SetFake()

		res, err := subnetGroupOp(t, &resBody, http.StatusCreated).Create(t.Context(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.CreateSubnetGroup{}
		req.SetFake()

		_, err := subnetGroupOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetGroupUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.SubnetGroupResponse
		resBody.SetFake()
		resBody.SubnetGroup = *fakeSubnetGroup()
		expected := jsonify(t, resBody.SubnetGroup)

		req := v1.UpdateSubnetGroup{}
		req.SetFake()

		res, err := subnetGroupOp(t, &resBody).Update(t.Context(), fakeSubnetGroupSRN(), req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		req := v1.UpdateSubnetGroup{}
		req.SetFake()

		_, err := subnetGroupOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), fakeSubnetGroupSRN(), req)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetGroupDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subnetGroupOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeSubnetGroupSRN())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subnetGroupOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeSubnetGroupSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubnetGroupsAPI(t *testing.T) {
	client := IntegratedClient(t)

	ctx := t.Context()
	subnetGroupsOp := networkingsuite.NewSubnetGroupsOp(client)

	zone := getZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))
	resCreate, err := subnetGroupsOp.Create(ctx, v1.CreateSubnetGroup{
		Name:                 "subnet group from go",
		Description:          "subnet group from go client",
		IPv4AddressRangeCIDR: "192.168.0.0/24",
		Region:               v1.Region{Code: zone[:len(zone)-1]},
	})
	require.NoError(t, err)
	assert.Equal(t, "subnet group from go", resCreate.Name)

	s, err := srn.Parse(resCreate.SRN)
	require.NoError(t, err)

	testutil.Cleanup(t, func(c context.Context) {
		err := subnetGroupsOp.Delete(c, s)
		if err != nil {
			t.Fatalf("unexpected error on subnet group delete: %v", err)
		}
	})

	resList, err := subnetGroupsOp.List(ctx)
	assert.NoError(t, err)

	found := false
	for _, sg := range resList {
		if sg.SRN == resCreate.SRN {
			require.Equal(t, "subnet group from go client", sg.Description)
			found = true
		}
	}
	assert.True(t, found, "created subnet group not found in list")

	_, err = subnetGroupsOp.Update(ctx, s, v1.UpdateSubnetGroup{
		Name:        "subnet group from go 2",
		Description: "subnet group from go client 2",
	})
	assert.NoError(t, err)

	resRead, err := subnetGroupsOp.Read(ctx, s)
	assert.NoError(t, err)
	assert.Equal(t, "subnet group from go 2", resRead.Name)
	assert.Equal(t, "subnet group from go client 2", resRead.Description)
}

func getZone(t *testing.T, urlStr string) string {
	if urlStr == "" {
		return envvar.StringFromEnv("SAKURA_ZONE", "is1c")
	} else {
		u, err := url.ParseRequestURI(urlStr)
		if err != nil {
			t.Fatalf("failed to parse URL: %v", err)
		}
		parts := strings.Split(u.Path, "/")
		if len(parts) < 4 {
			t.Fatalf("unexpected URL path format: %s", u.Path)
		}
		return parts[3]
	}
}
