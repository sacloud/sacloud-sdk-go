// Copyright 2025- The sacloud/kms-api-go authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

func getSvcSubRequest() (v1.ServiceSubscriptionRequest, error) {
	var theClient saclient.Client
	client, err := apigw.NewClient(&theClient)
	if err != nil {
		return v1.ServiceSubscriptionRequest{}, err
	}

	ctx := context.Background()
	subOp := apigw.NewSubscriptionOp(client)

	list, err := subOp.List(ctx)
	if err != nil || len(list) == 0 {
		return v1.ServiceSubscriptionRequest{}, err
	}

	return v1.ServiceSubscriptionRequest{
		ID: list[0].ID.Value,
	}, nil
}

func TestNewSubscriptionOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewSubscriptionOp(c)
	require.NotNil(t, op)
}

func subOp(t *testing.T, v any, s ...int) apigw.SubscriptionAPI {
	return apigw.NewSubscriptionOp(MockedClient(t, &v, s...))
}

func TestSubscriptionListPlans(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetPlansOK
		resBody.SetFake()
		var plan v1.Plan
		plan.SetFake()
		resBody.Apigw.Plans = []v1.Plan{plan}
		expected := jsonify(t, resBody.Apigw.Plans)

		res, err := subOp(t, &resBody).ListPlans(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("500", func(t *testing.T) {
		_, err := subOp(t, fakeBadRequest(), http.StatusInternalServerError).ListPlans(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusInternalServerError, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetSubscriptionsOK
		resBody.SetFake()
		var sub v1.Subscription
		sub.SetFake()
		resBody.Apigw.Subscriptions = []v1.Subscription{sub}
		expected := jsonify(t, resBody.Apigw.Subscriptions)

		res, err := subOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("401", func(t *testing.T) {
		_, err := subOp(t, fakeBadRequest(), http.StatusUnauthorized).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusUnauthorized, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionCreate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subOp(t, nil, http.StatusNoContent).Create(t.Context(), uuid.New(), "sdk-test")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), uuid.New(), "sdk-test")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetSubscriptionByIdOK
		resBody.SetFake()
		expected := jsonify(t, resBody.Apigw.Subscription.Value)

		actual, err := subOp(t, &resBody).Read(t.Context(), uuid.New())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := subOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subOp(t, nil, http.StatusNoContent).Update(t.Context(), uuid.New(), "sdk-test-2")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), uuid.New(), "sdk-test-2")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestSubscriptionAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	subscriptionOp := apigw.NewSubscriptionOp(client)

	plans, err := subscriptionOp.ListPlans(ctx)
	if err != nil {
		t.Error(err.Error())
	}
	require.NoError(t, err)
	require.Greater(t, len(plans), 0)

	if os.Getenv("ENABLE_SAKURA_APIGW_SUBSCRIPTION_TEST") != "1" {
		return
	}

	err = subscriptionOp.Create(ctx, plans[0].ID.Value, "sdk-test")
	require.NoError(t, err)

	subs, err := subscriptionOp.List(ctx)
	require.NoError(t, err)

	testutil.Cleanup(t, func(ctx context.Context) {
		err = subscriptionOp.Delete(ctx, subs[0].ID.Value)
		assert.NoError(t, err)
	})

	status, err := subscriptionOp.Read(ctx, subs[0].ID.Value)
	assert.NoError(t, err)
	assert.Equal(t, string(status.Name.Value), "sdk-test")
}
