// Copyright 2025- The sacloud/iam-api-go Authors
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

package sso_test

import (
	"context"
	"encoding/pem"
	"net/http"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/iam/apis/sso"
	. "github.com/sacloud/sacloud-sdk-go/api/iam/apis/sso"
	v1 "github.com/sacloud/sacloud-sdk-go/api/iam/apis/v1"
	iam_test "github.com/sacloud/sacloud-sdk-go/api/iam/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v any, s ...int) (*require.Assertions, SSOAPI) {
	assert := require.New(t)
	client := iam_test.NewTestClient(t, v, s...)
	api := NewSSOOp(client)
	return assert, api
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListSsoProfilesOK
		expected.SetFake()
		expected.SetItems(make([]v1.SSOProfile, 1))
		expected.Items[0].SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.List(t.Context(), nil, nil)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail("forbidden")
		assert, api := setup(t, &res, res.Status)

		actual, err := api.List(t.Context(), nil, nil)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), "forbidden")
	})
}

func TestCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var expected v1.SSOProfile
		expected.SetFake()
		var req v1.CreateSsoProfileReq
		req.SetFake()
		assert, api := setup(t, &expected, http.StatusCreated)

		actual, err := api.Create(t.Context(), req)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		var res v1.Http400BadRequest
		res.SetFake()
		res.SetStatus(http.StatusBadRequest)
		res.SetDetail("bad request")
		var req v1.CreateSsoProfileReq
		req.SetFake()
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Create(t.Context(), req)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), "bad request")
	})
}

func TestGet(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.SSOProfile
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Read(t.Context(), 123)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail("not found")
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Read(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), "not found")
	})
}

func TestUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.SSOProfile
		expected.SetFake()
		var req v1.UpdateSsoProfileReq
		req.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Update(t.Context(), 123, req)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail("forbidden")
		var req v1.UpdateSsoProfileReq
		req.SetFake()
		assert, api := setup(t, &res, res.Status)

		actual, err := api.Update(t.Context(), 123, req)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Contains(err.Error(), "forbidden")
	})
}

func TestDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, &v1.DeleteSsoProfileNoContent{}, http.StatusNoContent)

		err := api.Delete(t.Context(), 123)
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail("not found")
		assert, api := setup(t, &res, res.Status)

		err := api.Delete(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), "not found")
	})
}

func TestLink(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.SSOProfile
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Link(t.Context(), 123)
		assert.NoError(err)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail("forbidden")
		assert, api := setup(t, &res, res.Status)

		_, err := api.Link(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), "forbidden")
	})
}

func TestUnlinkProfile(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.SSOProfile
		expected.SetFake()
		assert, api := setup(t, &expected)

		actual, err := api.Unlink(t.Context(), 123)
		assert.NoError(err)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail("forbidden")
		assert, api := setup(t, &res, res.Status)

		_, err := api.Unlink(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), "forbidden")
	})
}

func TestIntegrated(t *testing.T) {
	assert, client := iam_test.IntegratedClient(t)
	api := NewSSOOp(client)

	// Create
	var createParam v1.CreateSsoProfileReq
	createParam.IdpLoginURL = "https://example.com/sso/login"
	createParam.IdpLogoutURL = "https://example.com/sso/logout"
	createParam.IdpEntityID = "https://example.com/sso/issuer"
	createParam.IdpCertificate = string(cert(assert))
	createParam.Name = super.RandomName("sso-", 32, super.CharSetAlphaNum)
	created, err := api.Create(t.Context(), createParam)
	assert.NoError(err)
	assert.NotNil(created)

	// Delete
	super.Cleanup(t, func(ctx context.Context) {
		err = api.Delete(ctx, created.GetID())
		assert.NoError(err)
	})

	// Read
	read, err := api.Read(t.Context(), created.GetID())
	assert.NoError(err)
	assert.NotNil(read)

	// Update
	var updateParam sso.UpdateParams
	updateParam.IdpLoginURL = read.GetIdpLoginURL()
	updateParam.IdpLogoutURL = read.GetIdpLogoutURL()
	updateParam.IdpEntityID = read.GetIdpEntityID()
	updateParam.IdpCertificate = read.GetIdpCertificate()
	updateParam.Name = read.GetName()
	updateParam.Description = super.Random(64, super.CharSetAlphaNum)
	updated, err := api.Update(t.Context(), created.GetID(), updateParam)
	assert.NoError(err)
	assert.NotNil(updated)

	// Link
	linked, err := api.Link(t.Context(), created.GetID())
	assert.NoError(err)
	assert.NotNil(linked)

	// Unlink
	unlinked, err := api.Unlink(t.Context(), created.GetID())
	assert.NoError(err)
	assert.NotNil(unlinked)
}

func cert(assert *require.Assertions) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte(nil)})
}
