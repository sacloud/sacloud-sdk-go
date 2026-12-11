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

func TestNewVersionOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := apprun.NewVersionOp(c)
	require.NotNil(t, op)
}

func versionOp(t *testing.T, v any, s ...int) apprun.VersionAPI {
	return apprun.NewVersionOp(MockedClient(t, &v, s...))
}

func fakeListVersions() v1.HandlerListVersions {
	var h v1.HandlerListVersions
	h.SetFake()
	var item v1.HandlerListVersionsDataItem
	item.SetFake()
	h.Data = []v1.HandlerListVersionsDataItem{item}
	return h
}

func fakeReadVersion() v1.HandlerReadVersion {
	var h v1.HandlerReadVersion
	h.SetFake()
	fixApplication(&h.TimeoutSeconds, &h.Port, &h.MaxScale, &h.ScaleTargetConcurrency)
	var item v1.HandlerReadVersionComponentsItem
	item.SetFake()
	h.Components = []v1.HandlerReadVersionComponentsItem{item}
	return h
}

func fakeVersionStatus() v1.HandlerReadApplicationVersionOnlyStatus {
	var h v1.HandlerReadApplicationVersionOnlyStatus
	h.SetFake()
	return h
}

func TestVersionList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeListVersions())

		res, err := versionOp(t, expected).List(t.Context(), theID, nil)

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res.Data)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := versionOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context(), theID, nil)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestVersionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeReadVersion())

		actual, err := versionOp(t, expected).Read(t.Context(), theID, theID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := versionOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), theID, theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := versionOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), theID, theID)

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestVersionDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := versionOp(t, nil, http.StatusNoContent).Delete(t.Context(), theID, theID)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := versionOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), theID, theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestVersionReadStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeVersionStatus())

		actual, err := versionOp(t, expected).ReadStatus(t.Context(), theID, theID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := versionOp(t, fakeBadRequest(), http.StatusBadRequest).ReadStatus(t.Context(), theID, theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
