// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package databasesuitemysql

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

type Error struct {
	msg string
	err error
}

func (e *Error) Unwrap() error { return e.err }
func (e *Error) Error() string {
	var buf strings.Builder

	buf.WriteString("database-suite")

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

func NewAPIError(method string, code int, err error) *Error {
	if code == 0 {
		var res *v1.HTTPErrorStatusCode
		if errors.As(err, &res) && res != nil {
			code = res.StatusCode
		}
	}
	return NewError(method, saclient.NewError(code, "", err))
}

var errorStatusCodes = map[v1.HTTPErrorErrorCode]int{
	v1.HTTPErrorErrorCodeBadRequest:           http.StatusBadRequest,
	v1.HTTPErrorErrorCodeUnauthorized:         http.StatusUnauthorized,
	v1.HTTPErrorErrorCodeForbidden:            http.StatusForbidden,
	v1.HTTPErrorErrorCodeNotFound:             http.StatusNotFound,
	v1.HTTPErrorErrorCodeMethodNotAllowed:     http.StatusMethodNotAllowed,
	v1.HTTPErrorErrorCodeConflict:             http.StatusConflict,
	v1.HTTPErrorErrorCodeUnsupportedMediaType: http.StatusUnsupportedMediaType,
	v1.HTTPErrorErrorCodeNotImplemented:       http.StatusNotImplemented,
	v1.HTTPErrorErrorCodeInternalServerError:  http.StatusInternalServerError,
}

func newGeneratedAPIError(method string, response any) error {
	var status int
	var details *v1.HTTPError
	if res, ok := response.(*v1.HTTPErrorStatusCode); ok && res != nil {
		status, details = res.StatusCode, &res.Response
	} else {
		// ogen は明示された HTTP ステータスごとに HTTPError を基底とする別の型を生成する。
		v := reflect.ValueOf(response)
		target := reflect.TypeFor[*v1.HTTPError]()
		if v.IsValid() && v.CanConvert(target) {
			details = v.Convert(target).Interface().(*v1.HTTPError)
		}
	}
	if details == nil || (details.ErrorCode == "" && details.ErrorMsg == "") {
		return NewAPIError(method, 0, fmt.Errorf("unexpected response type %T", response))
	}
	if status == 0 {
		status = errorStatusCodes[details.ErrorCode]
	}
	code := string(details.ErrorCode)
	if code != "" && details.ErrorMsg != "" {
		code += ": "
	}
	msg := code + details.ErrorMsg
	if details.Serial != "" {
		msg += " (serial: " + details.Serial + ")"
	}
	return NewAPIError(method, status, errors.New(msg))
}
