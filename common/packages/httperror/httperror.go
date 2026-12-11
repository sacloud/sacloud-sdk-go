// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package httperror

import (
	"errors"
	"fmt"
	"net/http/httputil"
	"reflect"
	"strings"

	ogen "github.com/ogen-go/ogen/validate"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

// Error type that represents ogen's UnexpectedStatusCodeError.
type Error struct {
	*ogen.UnexpectedStatusCodeError
	msg string
}

func (e *Error) Unwrap() error { return e.UnexpectedStatusCodeError }
func (e *Error) Error() string { return e.msg }

func (e *Error) precalc() string {
	var buf strings.Builder

	buf.WriteString(e.UnexpectedStatusCodeError.Error())

	payload := e.Payload
	if payload == nil {
		buf.WriteString(" (nil response payload)")
		return buf.String()
	}

	res, err := httputil.DumpResponse(payload, true)
	if err != nil {
		buf.WriteString(" (failed to dump response: ")
		buf.WriteString(err.Error())
		buf.WriteString(")")
		return buf.String()
	}

	buf.WriteString(": ")
	buf.Write(res)
	return buf.String()
}

type joinError interface {
	error
	Unwrap() []error
}

// NewError converts an `ogen.UnexpectedStatusCodeError` into a `saclient.Error`.
// `method` is the method name used for the request.
// `err` is either `ogen.UnexpectedStatusCodeError`, or an `error.Join` return value that contains one.
//
// the complicated error handling is due to a pull request in ogen
// that was invented by yours truly: https://github.com/ogen-go/ogen/pull/1616
func NewError(method string, err error) error {
	if err == nil {
		return errors.New("unexpected nil status code error")
	} else if IsTypedNil(err) {
		return errors.New("unexpected nil status code error")
	} else if _, ok := errors.AsType[*ogen.UnexpectedStatusCodeError](err); !ok {
		return fmt.Errorf("unexpected error type %T", err)
	}

	errs := make([]error, 0)
	var ret Error
	var ptr *ogen.UnexpectedStatusCodeError

	if j, ok := err.(joinError); ok {
		for _, e := range j.Unwrap() {
			if u, ok := e.(*ogen.UnexpectedStatusCodeError); ok {
				ptr = u
			} else {
				errs = append(errs, e)
			}
		}
	} else if u, ok := errors.AsType[*ogen.UnexpectedStatusCodeError](err); ok {
		ptr = u
	} else {
		// this is checked a priori though.
		// just providing a better error message than SEGV.
		panic(fmt.Errorf("unexpected error type %T", err))
	}

	code := ptr.StatusCode
	ret.UnexpectedStatusCodeError = ptr
	ret.msg = ret.precalc()
	errs = append(errs, &ret)

	return saclient.NewError(code, method, errors.Join(errs...))
}

func IsTypedNil[T any](x T) (ret bool) {
	defer func() {
		if r := recover(); r != nil {
			ret = false
		}
	}()
	ret = reflect.ValueOf(x).IsNil()
	return
}
