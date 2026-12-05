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

func TestNewPacketFilterOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := apprun.NewPacketFilterOp(c)
	require.NotNil(t, op)
}

func pfOp(t *testing.T, v any, s ...int) apprun.PacketFilterAPI {
	return apprun.NewPacketFilterOp(MockedClient(t, &v, s...))
}

func fakeReadPacketFilter() v1.HandlerReadPacketFilter {
	var h v1.HandlerReadPacketFilter
	h.SetFake()
	var item v1.HandlerReadPacketFilterSettingsItem
	item.SetFake()
	h.Settings = []v1.HandlerReadPacketFilterSettingsItem{item}
	return h
}

func fakePatchPacketFilter() v1.HandlerPatchPacketFilter {
	var h v1.HandlerPatchPacketFilter
	h.SetFake()
	var item v1.HandlerPatchPacketFilterSettingsItem
	item.SetFake()
	h.Settings = []v1.HandlerPatchPacketFilterSettingsItem{item}
	return h
}

func TestPacketFilterRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeReadPacketFilter())

		actual, err := pfOp(t, expected).Read(t.Context(), theID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := pfOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := pfOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestPacketFilterUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakePatchPacketFilter())

		actual, err := pfOp(t, expected).Update(t.Context(), theID, &v1.PatchPacketFilterBody{
			IsEnabled: v1.NewOptBool(true),
			Settings: []v1.PatchPacketFilterBodySettingsItem{
				{
					FromIP:             "192.0.2.0",
					FromIPPrefixLength: 24,
				},
			},
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := pfOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), theID, &v1.PatchPacketFilterBody{})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("nil params", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := pfOp(t, nil).Update(t.Context(), theID, nil)

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "params is nil")
	})
}
