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

package user2fa_test

import (
	"math/rand/v2"
	"net/http"
	"testing"
	"time"

	. "github.com/sacloud/sacloud-sdk-go/api/iam/apis/user2fa"
	v1 "github.com/sacloud/sacloud-sdk-go/api/iam/apis/v1"
	iam_test "github.com/sacloud/sacloud-sdk-go/api/iam/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v any, s ...int) (*require.Assertions, User2FAAPI) {
	assert := require.New(t)
	client := iam_test.NewTestClient(t, v, s...)
	var user v1.User
	user.SetFake()
	user.SetID(rand.Int()) //nolint:gosec
	api := NewUser2FAOp(client, &user)
	return assert, api
}

var Time = time.UnixMicro(0).UTC()

func TestNewUser2FAOp(t *testing.T) {
	assert, api := setup(t, make(map[string]any), http.StatusAccepted)
	assert.NotNil(api)
}

func TestDeactivateOTP(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, &v1.DeactivateOtpNoContent{}, http.StatusNoContent)

		err := api.DeactivateOTP(t.Context())
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.DeactivateOTP(t.Context())
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestListSecurityKeys(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListSecurityKeysOK
		expected.SetFake()
		expected.SetItems(make([]v1.UserSecurityKey, 1))
		expected.Items[0].SetFake()
		expected.Items[0].SetID(123)
		expected.Items[0].SetRegisteredAt(Time)
		expected.Items[0].SetLastUsedAt(v1.NewNilDateTime(Time))
		assert, api := setup(t, &expected)

		actual, err := api.ListSecurityKeys(t.Context())
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.ListSecurityKeys(t.Context())
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.False(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestGetSecurityKey(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.UserSecurityKey
		expected.SetFake()
		expected.SetID(456)
		expected.SetRegisteredAt(Time)
		expected.SetLastUsedAt(v1.NewNilDateTime(Time))
		assert, api := setup(t, &expected)

		actual, err := api.ReadSecurityKey(t.Context(), 123)
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.ReadSecurityKey(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestDeleteSecurityKey(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, &v1.DeleteSecurityKeyNoContent{}, http.StatusNoContent)

		err := api.DeleteSecurityKey(t.Context(), 123)
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.DeleteSecurityKey(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestListTrustedDevices(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListTrustedDevicesOK
		expected.SetFake()
		expected.SetItems(make([]v1.UserTrustedDevice, 1))
		expected.Items[0].SetFake()
		expected.Items[0].SetCreatedAt(Time)
		assert, api := setup(t, &expected)

		actual, err := api.ListTrustedDevices(t.Context())
		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(&expected, actual)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		actual, err := api.ListTrustedDevices(t.Context())
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.False(saclient.IsNotFoundError(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestDeleteTrustedDevice(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		err := api.DeleteTrustedDevice(t.Context(), 123)
		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		var res v1.Http404NotFound
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusNotFound)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.DeleteTrustedDevice(t.Context(), 123)
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

func TestClearTrustedDevices(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		err := api.ClearTrustedDevices(t.Context())
		assert.NoError(err)
	})

	t.Run("403", func(t *testing.T) {
		var res v1.Http403Forbidden
		expected := super.Random(128, super.CharSetAlphaNum)
		res.SetFake()
		res.SetStatus(http.StatusForbidden)
		res.SetDetail(expected)
		assert, api := setup(t, &res, res.Status)

		err := api.ClearTrustedDevices(t.Context())
		assert.Error(err)
		assert.Equal(res.Status, saclient.StatusCodeOf(err))
		assert.Contains(err.Error(), expected)
	})
}

// There is no TestIntegrated
// You can delete MFA but canot create one.
