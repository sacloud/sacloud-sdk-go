// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	ogen "github.com/ogen-go/ogen/validate"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/httperror"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

type Error struct {
	msg string
	err error
}

func (e *Error) Error() string {
	var buf strings.Builder

	buf.WriteString("networking-suite-seg")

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

func (e *Error) Unwrap() error { return e.err }

func NewError(msg string, err error) *Error {
	return &Error{msg: msg, err: err}
}

func NewAPIError(method string, code int, err error) *Error {
	if code == 0 {
		if unexpected, ok := errors.AsType[*ogen.UnexpectedStatusCodeError](err); ok && unexpected != nil {
			return NewError(method, httperror.NewError(method, err))
		}
	}
	return NewError(method, saclient.NewError(code, "", err))
}

type ProblemError struct {
	Code   string
	Title  string
	Detail string
	Errors []v1.ApiErrorDetail
}

func (e *ProblemError) Error() string {
	msg := fmt.Sprintf("%s: %s: %s", e.Code, e.Title, e.Detail)
	if len(e.Errors) > 0 {
		details := make([]string, 0, len(e.Errors))
		for _, field := range e.Errors {
			details = append(details, fmt.Sprintf("%s: %s", field.Field, field.Reason))
		}
		msg += fmt.Sprintf(": errors: [%s]", strings.Join(details, ", "))
	}
	return msg
}

func newGeneratedAPIError(method string, response any) error {
	problem := func(status int, code, title, detail string, fields []v1.ApiErrorDetail) error {
		return NewAPIError(method, status, &ProblemError{
			Code:   code,
			Title:  title,
			Detail: detail,
			Errors: fields,
		})
	}

	switch r := response.(type) {
	case *v1.BadRequestProblemDetails:
		return problem(http.StatusBadRequest, string(r.Code), r.Title, r.Detail, r.Errors)
	case *v1.UnauthorizedProblemDetails:
		return problem(http.StatusUnauthorized, string(r.Code), r.Title, r.Detail, nil)
	case *v1.ForbiddenProblemDetails:
		return problem(http.StatusForbidden, string(r.Code), r.Title, r.Detail, nil)
	case *v1.NotFoundProblemDetails:
		return problem(http.StatusNotFound, string(r.Code), r.Title, r.Detail, nil)
	case *v1.ConflictProblemDetails:
		return problem(http.StatusConflict, string(r.Code), r.Title, r.Detail, nil)
	case *v1.RequestCanceledProblemDetails:
		return problem(499, string(r.Code), r.Title, r.Detail, nil)
	case *v1.InternalServerErrorProblemDetails:
		return problem(http.StatusInternalServerError, string(r.Code), r.Title, r.Detail, nil)
	case *v1.ServiceUnavailableProblemDetails:
		return problem(http.StatusServiceUnavailable, string(r.Code), r.Title, r.Detail, nil)
	case *v1.GatewayTimeoutProblemDetails:
		return problem(http.StatusGatewayTimeout, string(r.Code), r.Title, r.Detail, nil)
	default:
		return NewAPIError(method, 0, fmt.Errorf("unexpected response type %T", response))
	}
}
