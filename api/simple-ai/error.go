// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package simpleai

import (
	"errors"
	"strings"

	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

type Error struct {
	msg string
	err error
}

func (e *Error) Unwrap() error { return e.err }
func (e *Error) Error() string {
	var buf strings.Builder

	buf.WriteString("simple-ai")

	if e.msg != "" {
		buf.WriteString(": ")
		buf.WriteString(e.msg)
	}

	if e.err != nil {
		buf.WriteString(": ")
		buf.WriteString(e.err.Error())
	}

	return buf.String()
}

func NewError(msg string, err error) *Error {
	return &Error{msg: msg, err: err}
}

func NewAPIError(method string, err error) error {
	var response *v1.ErrorResponseStatusCode
	if !errors.As(err, &response) {
		return NewError(method, saclient.NewError(0, "", err))
	}

	msg := response.Response.ErrorCode
	if response.Response.ErrorMsg != "" {
		if msg != "" {
			msg += ": "
		}
		msg += response.Response.ErrorMsg
	}
	var cause error
	if msg != "" {
		cause = errors.New(msg)
	}

	return NewError(method, saclient.NewError(response.StatusCode, "", cause))
}
