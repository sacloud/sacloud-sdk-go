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

func TestNewTrafficOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := apprun.NewTrafficOp(c)
	require.NotNil(t, op)
}

func trafficOp(t *testing.T, v any, s ...int) apprun.TrafficAPI {
	return apprun.NewTrafficOp(MockedClient(t, &v, s...))
}

func fakeListTraffic() v1.HandlerListTraffic {
	var h v1.HandlerListTraffic
	h.SetFake()
	var item v1.HandlerListTrafficDataItem
	item.SetFake()
	h.Data = []v1.HandlerListTrafficDataItem{item}
	return h
}

func fakeUpdateTraffic() v1.HandlerUpdateTraffic {
	var h v1.HandlerUpdateTraffic
	h.SetFake()
	var item v1.HandlerUpdateTrafficDataItem
	item.SetFake()
	h.Data = []v1.HandlerUpdateTrafficDataItem{item}
	return h
}

func updateTrafficBody() *v1.UpdateTrafficBody {
	return &v1.UpdateTrafficBody{
		v1.NewUpdateTrafficBodyItem0UpdateTrafficBodyItem(v1.UpdateTrafficBodyItem0{
			IsLatestVersion: true,
			Percent:         90,
		}),
	}
}

func TestTrafficList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeListTraffic())

		res, err := trafficOp(t, expected).List(t.Context(), theID)

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res.Data)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := trafficOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestTrafficUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeUpdateTraffic())

		actual, err := trafficOp(t, expected).Update(t.Context(), theID, updateTrafficBody())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := trafficOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), theID, updateTrafficBody())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("nil params", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := trafficOp(t, nil).Update(t.Context(), theID, nil)

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "params is nil")
	})
}
