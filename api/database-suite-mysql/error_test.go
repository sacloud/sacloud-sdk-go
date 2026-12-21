// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"errors"
	"net/http"
	"testing"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestError_Error(t *testing.T) {
	baseErr := errors.New("base error")

	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "with msg and err",
			err:  &Error{msg: "something failed", err: baseErr},
			want: "database-suite: something failed: base error",
		},
		{
			name: "with msg only",
			err:  &Error{msg: "only msg"},
			want: "database-suite: only msg",
		},
		{
			name: "with err only",
			err:  &Error{err: baseErr},
			want: "database-suite: base error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.New(t).Equal(tt.want, tt.err.Error())
		})
	}
}

func TestNewError(t *testing.T) {
	assert := require.New(t)
	baseErr := errors.New("base error")

	err := NewError("msg", baseErr)
	assert.Equal("msg", err.msg)
	assert.Equal(baseErr, err.err)

	err2 := NewError("msg only", nil)
	assert.Equal("msg only", err2.msg)
	assert.Nil(err2.err)
}

func TestNewAPIError(t *testing.T) {
	assert := require.New(t)
	baseErr := errors.New("base error")

	err := NewAPIError("msg", 404, baseErr)
	assert.Equal("msg", err.msg)
	assert.True(saclient.IsNotFoundError(err))

	err2 := NewAPIError("msg", 503, nil)
	assert.Equal("msg", err2.msg)
	assert.False(saclient.IsNotFoundError(err2))
}

func TestNewGeneratedAPIError(t *testing.T) {
	t.Run("explicit status takes precedence", func(t *testing.T) {
		err := newGeneratedAPIError("DatabaseService.Read", &v1.HTTPErrorStatusCode{
			StatusCode: http.StatusServiceUnavailable,
			Response:   v1.HTTPError{ErrorCode: "internal_server_error", ErrorMsg: "unavailable"},
		})
		require.Equal(t, http.StatusServiceUnavailable, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "internal_server_error: unavailable")
	})

	t.Run("unexpected response", func(t *testing.T) {
		err := newGeneratedAPIError("DatabaseService.Read", &v1.DbService{})
		require.ErrorContains(t, err, "unexpected response type")
	})
}
