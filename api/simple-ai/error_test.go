// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"errors"
	"testing"

	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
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
			want: "simple-ai: something failed: base error",
		},
		{
			name: "with msg only",
			err:  &Error{msg: "only msg"},
			want: "simple-ai: only msg",
		},
		{
			name: "with err only",
			err:  &Error{err: baseErr},
			want: "simple-ai: base error",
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

	err := NewAPIError("msg", &v1.ErrorResponseStatusCode{
		StatusCode: 404,
		Response:   v1.ErrorResponse{ErrorCode: "not_found", ErrorMsg: "not found"},
	})
	assert.ErrorContains(err, "msg")
	assert.ErrorContains(err, "not_found: not found")
	assert.True(saclient.IsNotFoundError(err))

	err2 := NewAPIError("msg", baseErr)
	assert.ErrorContains(err2, "msg")
	assert.ErrorIs(err2, baseErr)
	assert.False(saclient.IsNotFoundError(err2))
}
