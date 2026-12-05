// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package apprun_test

import (
	"net/http"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/apprun"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUserOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := apprun.NewUserOp(c)
	require.NotNil(t, op)
}

func userOp(t *testing.T, v any, s ...int) apprun.UserAPI {
	return apprun.NewUserOp(MockedClient(t, &v, s...))
}

func fakeReadUser() v1.HandlerReadUser {
	var h v1.HandlerReadUser
	h.SetFake()
	return h
}

func fakeCreateUser() v1.HandlerCreateUser {
	var h v1.HandlerCreateUser
	h.SetFake()
	return h
}

func TestUserRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeReadUser())

		actual, err := userOp(t, expected).Read(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("401", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusUnauthorized).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestUserCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		expected := jsonify(t, fakeCreateUser())

		actual, err := userOp(t, expected, http.StatusCreated).Create(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := userOp(t, fakeBadRequest(), http.StatusUnauthorized).Create(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
