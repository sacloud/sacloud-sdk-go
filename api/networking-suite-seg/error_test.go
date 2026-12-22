// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	ogen "github.com/ogen-go/ogen/validate"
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

func TestNewAPIErrorZeroCode(t *testing.T) {
	notFound := &ogen.UnexpectedStatusCodeError{StatusCode: http.StatusNotFound}
	err := NewAPIError("Gateway.Delete", 0, fmt.Errorf("decode response: %w", notFound))
	require.True(t, saclient.IsNotFoundError(err))

	conflict := &ogen.UnexpectedStatusCodeError{StatusCode: http.StatusConflict}
	err = NewAPIError("Gateway.Delete", 0, fmt.Errorf("decode response: %w", conflict))
	require.True(t, saclient.IsConflictError(err))

	var nilStatus *ogen.UnexpectedStatusCodeError
	err = NewAPIError("Gateway.Delete", 0, errors.Join(nilStatus, notFound))
	require.True(t, saclient.IsNotFoundError(err))
	require.ErrorIs(t, err, notFound)
}

func TestNewAPIErrorUnexpectedStatus(t *testing.T) {
	cause := &ogen.UnexpectedStatusCodeError{StatusCode: http.StatusNotImplemented}
	wrapped := fmt.Errorf("decode response: %w", cause)

	err := NewAPIError("Gateway.Delete", 0, wrapped)
	require.Equal(t, http.StatusNotImplemented, saclient.StatusCodeOf(err))
	require.ErrorIs(t, err, cause)

	err = NewAPIError("Gateway.Delete", http.StatusBadRequest, wrapped)
	require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
	require.ErrorIs(t, err, cause)
}
