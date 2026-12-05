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

func TestNewApplicationOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := apprun.NewApplicationOp(c)
	require.NotNil(t, op)
}

func appOp(t *testing.T, v any, s ...int) apprun.ApplicationAPI {
	return apprun.NewApplicationOp(MockedClient(t, &v, s...))
}

// theID is a valid UUID for path parameters, which are validated client-side.
const theID = "11111111-1111-1111-1111-111111111111"

// fixApplication sets fields whose fake values (zero) would violate the
// response validation constraints (e.g. timeout_seconds >= 1).
func fixApplication(timeoutSeconds, port, maxScale *int, scaleTargetConcurrency *v1.OptInt) {
	*timeoutSeconds = 100
	*port = 80
	*maxScale = 1
	*scaleTargetConcurrency = v1.NewOptInt(100)
}

func fakeListApplication() v1.HandlerListApplications {
	var h v1.HandlerListApplications
	h.SetFake()
	var item v1.HandlerListApplicationsDataItem
	item.SetFake()
	h.Data = []v1.HandlerListApplicationsDataItem{item}
	return h
}

func fakeReadApplication() v1.HandlerReadApplication {
	var h v1.HandlerReadApplication
	h.SetFake()
	fixApplication(&h.TimeoutSeconds, &h.Port, &h.MaxScale, &h.ScaleTargetConcurrency)
	var item v1.HandlerReadApplicationComponentsItem
	item.SetFake()
	h.Components = []v1.HandlerReadApplicationComponentsItem{item}
	return h
}

func fakeCreateApplication() v1.HandlerCreateApplication {
	var h v1.HandlerCreateApplication
	h.SetFake()
	fixApplication(&h.TimeoutSeconds, &h.Port, &h.MaxScale, &h.ScaleTargetConcurrency)
	var item v1.HandlerCreateApplicationComponentsItem
	item.SetFake()
	h.Components = []v1.HandlerCreateApplicationComponentsItem{item}
	return h
}

func fakePatchApplication() v1.HandlerPatchApplication {
	var h v1.HandlerPatchApplication
	h.SetFake()
	fixApplication(&h.TimeoutSeconds, &h.Port, &h.MaxScale, &h.ScaleTargetConcurrency)
	var item v1.HandlerPatchApplicationComponentsItem
	item.SetFake()
	h.Components = []v1.HandlerPatchApplicationComponentsItem{item}
	return h
}

func fakeApplicationStatus() v1.HandlerReadApplicationOnlyStatus {
	var h v1.HandlerReadApplicationOnlyStatus
	h.SetFake()
	return h
}

func createApplicationBody() *v1.CreateApplicationBody {
	return &v1.CreateApplicationBody{
		Name:           "test-app",
		TimeoutSeconds: 100,
		Port:           80,
		MinScale:       0,
		MaxScale:       1,
		Components: []v1.CreateApplicationBodyComponentsItem{
			{
				Name:      "component1",
				MaxCPU:    v1.CreateApplicationBodyComponentsItemMaxCPU05,
				MaxMemory: v1.CreateApplicationBodyComponentsItemMaxMemory1Gi,
				DeploySource: v1.CreateApplicationBodyComponentsItemDeploySource{
					ContainerRegistry: v1.NewOptCreateApplicationBodyComponentsItemDeploySourceContainerRegistry(
						v1.CreateApplicationBodyComponentsItemDeploySourceContainerRegistry{
							Image: "ghcr.io/nginx/nginx-gateway-fabric/nginx:2.6.2",
						},
					),
				},
			},
		},
	}
}

func TestApplicationList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeListApplication())

		res, err := appOp(t, expected).List(t.Context(), nil)

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res.Data)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context(), nil)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestApplicationCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		expected := jsonify(t, fakeCreateApplication())

		actual, err := appOp(t, expected, http.StatusCreated).Create(t.Context(), createApplicationBody())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusBadRequest).
			Create(t.Context(), createApplicationBody())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("nil params", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := appOp(t, nil).Create(t.Context(), nil)

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "params is nil")
	})
}

func TestApplicationRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeReadApplication())

		actual, err := appOp(t, expected).Read(t.Context(), theID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusBadRequest).Read(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("404", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestApplicationUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakePatchApplication())

		actual, err := appOp(t, expected).Update(t.Context(), theID, &v1.PatchApplicationBody{
			TimeoutSeconds: v1.NewOptInt(20),
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusBadRequest).
			Update(t.Context(), "", &v1.PatchApplicationBody{})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})

	t.Run("nil params", func(t *testing.T) {
		var ptr *saclient.Error
		_, err := appOp(t, nil).Update(t.Context(), theID, nil)

		require.Error(t, err)
		assert.NotErrorAs(t, err, &ptr)
		assert.ErrorContains(t, err, "params is nil")
	})
}

func TestApplicationDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := appOp(t, nil, http.StatusNoContent).Delete(t.Context(), theID)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := appOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), theID)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestApplicationReadStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := jsonify(t, fakeApplicationStatus())

		actual, err := appOp(t, expected).ReadStatus(t.Context(), theID)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, *actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := appOp(t, fakeBadRequest(), http.StatusBadRequest).ReadStatus(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
