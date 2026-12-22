// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package httperror

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	ogen "github.com/ogen-go/ogen/validate"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestNewErrorJoinedWrappedStatus(t *testing.T) {
	cause := &ogen.UnexpectedStatusCodeError{StatusCode: http.StatusNotImplemented}
	wrapped := fmt.Errorf("decode response: %w", cause)
	other := errors.New("other error")

	err := NewError("API.Delete", errors.Join(wrapped, other))
	require.Equal(t, http.StatusNotImplemented, saclient.StatusCodeOf(err))
	require.ErrorIs(t, err, cause)
	require.ErrorIs(t, err, wrapped)
	require.ErrorIs(t, err, other)
}
