// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"errors"
	"testing"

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
			want: "networking-suite-seg: something failed: base error",
		},
		{
			name: "with msg only",
			err:  &Error{msg: "only msg"},
			want: "networking-suite-seg: only msg",
		},
		{
			name: "with err only",
			err:  &Error{err: baseErr},
			want: "networking-suite-seg: base error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.err.Error())
		})
	}
}

func TestNewError(t *testing.T) {
	baseErr := errors.New("base error")

	err := NewError("msg", baseErr)
	require.Equal(t, "msg", err.msg)
	require.Equal(t, baseErr, err.err)

	err = NewError("msg only", nil)
	require.Equal(t, "msg only", err.msg)
	require.Nil(t, err.err)
}

func TestNewAPIError(t *testing.T) {
	baseErr := errors.New("base error")

	err := NewAPIError("msg", 404, baseErr)
	require.Equal(t, "msg", err.msg)
	require.True(t, saclient.IsNotFoundError(err))

	err = NewAPIError("msg", 503, nil)
	require.Equal(t, "msg", err.msg)
	require.False(t, saclient.IsNotFoundError(err))
}
