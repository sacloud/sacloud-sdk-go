// Copyright 2025- The sacloud/workflows-api-go Authors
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

package workflows_test

import (
	"context"
	"log"
	"net/http"
	"os"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/workflows"
	v1 "github.com/sacloud/sacloud-sdk-go/api/workflows/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func subscriptionOp(t *testing.T, response any, status ...int) workflows.SubscriptionAPI {
	t.Helper()
	return workflows.NewSubscriptionOp(MockedClient(t, response, status...))
}

func TestNewSubscriptionOp(t *testing.T) {
	require.NotNil(t, subscriptionOp(t, nil))
}

func TestSubscriptionListPlans(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ListPlansOK
		response.SetFake()
		response.Plans = []v1.ListPlansOKPlansItem{}
		expected := jsonify(t, response)

		result, err := subscriptionOp(t, &response).ListPlans(t.Context())

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := subscriptionOp(t, fakeBadRequest, http.StatusBadRequest).ListPlans(t.Context())
		assertBadRequest(t, err)
	})
}

func TestSubscriptionRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var response v1.ReadSubscriptionOK
		response.SetFake()
		expected := jsonify(t, response)

		result, err := subscriptionOp(t, &response).Read(t.Context())

		require.NoError(t, err)
		assert.Equal(t, expected, *result)
	})

	t.Run("400", func(t *testing.T) {
		_, err := subscriptionOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context())
		assertBadRequest(t, err)
	})

	t.Run("404", func(t *testing.T) {
		_, err := subscriptionOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
	})
}

func TestSubscriptionCreate(t *testing.T) {
	request := v1.CreateSubscriptionReq{PlanId: 123}

	t.Run("204", func(t *testing.T) {
		err := subscriptionOp(t, nil, http.StatusNoContent).Create(t.Context(), request)
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subscriptionOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)
		assertBadRequest(t, err)
	})
}

func TestSubscriptionDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := subscriptionOp(t, nil, http.StatusNoContent).Delete(t.Context())
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := subscriptionOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context())
		assertBadRequest(t, err)
	})
}

func TestMain(m *testing.M) {
	// NOTE: 課金プランが設定されていないと多くのAPIが402を返すため、E2Eテストの前に設定しておく。
	if testutil.IsTestAcc() {
		ctx := context.Background()

		var theClient saclient.Client
		client, err := workflows.NewClient(&theClient)
		if err != nil {
			log.Fatalf("Error in TestMain. create saclient failed: %v", err)
		}
		subscriptionAPI := workflows.NewSubscriptionOp(client)

		respListPlans, err := subscriptionAPI.ListPlans(ctx)
		if err != nil {
			log.Fatalf("Error in TestMain. list plans failed: %v", err)
		}
		if respListPlans == nil || len(respListPlans.Plans) == 0 {
			log.Fatalf("Error in TestMain. list plans returned empty list: %v", err)
		}

		if err := subscriptionAPI.Create(ctx, v1.CreateSubscriptionReq{PlanId: respListPlans.Plans[0].ID}); err != nil {
			log.Fatalf("Error in TestMain. set Plan failed: %v", err)
		}
	}

	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestSubscriptionAPI(t *testing.T) {
	ctx := t.Context()
	client := IntegratedClient(t)
	subscriptionAPI := workflows.NewSubscriptionOp(client)

	// ListPlans
	respListPlans, err := subscriptionAPI.ListPlans(ctx)
	require.NoError(t, err)
	require.NotNil(t, respListPlans)

	// Delete
	err = subscriptionAPI.Delete(ctx)
	require.NoError(t, err)

	// Create
	err = subscriptionAPI.Create(ctx, v1.CreateSubscriptionReq{PlanId: respListPlans.Plans[0].ID})
	require.NoError(t, err)

	// Read
	respRead, err := subscriptionAPI.Read(ctx)
	require.NoError(t, err)
	require.NotNil(t, respRead)
	assert.Equal(t, respListPlans.Plans[0].ID, respRead.CurrentPlan.Value.PlanId)
}
