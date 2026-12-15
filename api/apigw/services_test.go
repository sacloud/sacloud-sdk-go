// Copyright 2025- The sacloud/apigw-api-go authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apigw_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/google/uuid"
	apigw "github.com/sacloud/sacloud-sdk-go/api/apigw"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apigw/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServiceOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewServiceOp(c)
	require.NotNil(t, op)
}

func svcOp(t *testing.T, v any, s ...int) apigw.ServiceAPI {
	return apigw.NewServiceOp(MockedClient(t, &v, s...))
}

func fakeServiceDetailRequest() *v1.ServiceDetailRequest {
	var item v1.ServiceDetailRequest
	item.SetFake()
	item.Name = "test-service"
	item.Tags = v1.Tags{"tag1", "tag2"}
	item.Protocol = "http"
	item.Host = "example.com"
	item.Path = v1.NewOptString("/")
	item.Port = v1.NewOptInt(80)
	item.Retries = v1.NewOptInt(1)
	item.ConnectTimeout = v1.NewOptInt(1)
	item.WriteTimeout = v1.NewOptInt(1)
	item.ReadTimeout = v1.NewOptInt(1)
	return &item
}

func fakeServiceDetailResponse() *v1.ServiceDetailResponse {
	var item v1.ServiceDetailResponse
	item.SetFake()
	item.Name = "test-service"
	item.Tags = v1.Tags{"tag1", "tag2"}
	item.Protocol = "http"
	item.Host = "example.com"
	item.Path = v1.NewOptString("/")
	item.Port = v1.NewOptInt(80)
	item.Retries = v1.NewOptInt(1)
	item.ConnectTimeout = v1.NewOptInt(1)
	item.WriteTimeout = v1.NewOptInt(1)
	item.ReadTimeout = v1.NewOptInt(1)
	return &item
}

func TestServiceList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.ListServicesOK
		resBody.SetFake()
		resBody.Apigw.Services = []v1.ServiceDetailResponse{*fakeServiceDetailResponse()}
		expected := jsonify(t, resBody.Apigw.Services)

		res, err := svcOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := svcOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestServiceCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var service v1.ServiceDetailRequest
		service = *fakeServiceDetailRequest()
		resBody := v1.CreateServiceCreated{Apigw: v1.CreateServiceCreatedApigw{Service: v1.NewOptServiceDetailRequest(service)}}
		expected := jsonify(t, resBody.Apigw.Service.Value)

		actual, err := svcOp(t, &resBody, http.StatusCreated).Create(t.Context(), fakeServiceDetailRequest())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := svcOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), fakeServiceDetailRequest())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestServiceRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var service v1.ServiceDetailResponse
		service = *fakeServiceDetailResponse()
		resBody := v1.ReadServiceOK{Apigw: v1.ReadServiceOKApigw{Service: v1.NewOptServiceDetailResponse(service)}}
		expected := jsonify(t, resBody.Apigw.Service.Value)

		actual, err := svcOp(t, &resBody).Read(t.Context(), uuid.New())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := svcOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestServiceUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		upd := v1.ServiceDetail{
			Name:     "test-service-updated",
			Host:     "example.com",
			Port:     v1.NewOptInt(80),
			Protocol: "http",
		}

		err := svcOp(t, nil, http.StatusNoContent).Update(t.Context(), &upd, uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		upd := v1.ServiceDetail{
			Name:     "test-service-updated",
			Host:     "example.com",
			Port:     v1.NewOptInt(80),
			Protocol: "http",
		}

		err := svcOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), &upd, uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestServiceDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := svcOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := svcOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestServiceAPI(t *testing.T) {
	client := IntegratedClient(t)
	subReq, err := getSvcSubRequest()
	require.NoError(t, err)

	ctx := t.Context()
	serviceOp := apigw.NewServiceOp(client)

	// Create a service for testing
	serviceReq := v1.ServiceDetailRequest{
		Name:         "test-service",
		Host:         os.Getenv("SAKURA_TEST_HOST"),
		Port:         v1.NewOptInt(80),
		Protocol:     "http",
		Subscription: subReq,
	}
	created, err := serviceOp.Create(ctx, &serviceReq)
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = serviceOp.Delete(ctx, created.ID.Value)
		assert.NoError(t, err)
	})

	serviceUpd := v1.ServiceDetail{
		Name:     "test-service-updated",
		Host:     os.Getenv("SAKURA_TEST_HOST"),
		Port:     v1.NewOptInt(80),
		Protocol: "http",
	}
	err = serviceOp.Update(ctx, &serviceUpd, created.ID.Value)
	assert.NoError(t, err)

	updated, err := serviceOp.Read(ctx, created.ID.Value)
	assert.NoError(t, err)
	assert.Equal(t, "test-service-updated", string(updated.Name))

	services, err := serviceOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(services), 0)
}
