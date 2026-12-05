// Copyright 2025- The sacloud/cloudhsm-api-go Authors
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

package cloudhsm_test

import (
	"context"
	"net/http"
	"os"
	"slices"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/cloudhsm"
	v1 "github.com/sacloud/sacloud-sdk-go/api/cloudhsm/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func peerOp(t *testing.T, resp any, status ...int) (PeerAPI, error) {
	return NewPeerOp(newTestClient(t, resp, status...), &TemplateCloudHSM)
}

func TestCloudHSMPeerOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.WrappedPeerList{
			Peers: []v1.CloudHSMPeer{TemplateCloudHSMPeer},
			IsOk:  true,
		}
		api, err := peerOp(t, expected)
		require.NoError(t, err)

		peers, err := api.List(t.Context())
		require.NoError(t, err)
		require.NotNil(t, peers)
		require.Len(t, peers, 1)
	})
}

func TestCloudHSMPeerOp_Create(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api, err := peerOp(t, nil, http.StatusNoContent)
		require.NoError(t, err)

		err = api.Create(t.Context(), CloudHSMPeerCreateParams{
			RouterID:  "peer-2",
			SecretKey: "secret-key-2",
		})
		require.NoError(t, err)
	})

	t.Run("422", func(t *testing.T) {
		expected := newErrorResponse("Invalid request body.")
		api, err := peerOp(t, expected, http.StatusUnprocessableEntity)
		require.NoError(t, err)

		err = api.Create(t.Context(), CloudHSMPeerCreateParams{
			RouterID:  "test peer",
			SecretKey: "test key",
		})
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body")
	})
}

func TestCloudHSMPeerOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api, err := peerOp(t, nil, http.StatusNoContent)
		require.NoError(t, err)

		err = api.Delete(t.Context(), "12345")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Not found")
		api, err := peerOp(t, expected, http.StatusNotFound)
		require.NoError(t, err)

		err = api.Delete(t.Context(), "0")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Not found")
	})
}

func TestCloudHSMPeerIntegrated(t *testing.T) {
	client := newIntegratedClient(t)

	testutil.PreCheckEnvsFunc("SAKURA_CLOUDHSM_ID")(t)

	ctx := t.Context()
	hsm, err := NewCloudHSMOp(client).Read(ctx, os.Getenv("SAKURA_CLOUDHSM_ID"))
	require.NoError(t, err)
	require.NotNil(t, hsm)
	require.Equal(t, v1.CloudHSMAvailabilityAvailable, hsm.GetAvailability())
	api, err := NewPeerOp(client, hsm)
	require.NoError(t, err)

	// There is no way to know what ID is assigned to the created peer,
	// unless we list them all.
	// First save the existing peers...
	peers, err := api.List(ctx)
	require.NoError(t, err)
	require.NotNil(t, peers)
	existingPeerIDs := []string{}
	for _, p := range peers {
		existingPeerIDs = append(existingPeerIDs, p.GetID())
	}

	// Create
	err = api.Create(ctx, CloudHSMPeerCreateParams{
		RouterID:  "peer-integrated",
		SecretKey: "secret-integrated",
	})
	require.NoError(t, err)

	// List again
	peers, err = api.List(ctx)
	require.NoError(t, err)
	require.NotNil(t, peers)
	require.NotEmpty(t, peers)
	newPeerIDs := []string{}
	for _, p := range peers {
		newPeerIDs = append(newPeerIDs, p.GetID())
	}

	// find
	var createdPeerID string
	for _, i := range newPeerIDs {
		found := slices.Contains(existingPeerIDs, i)
		if !found {
			createdPeerID = i
			break
		}
	}

	require.NotEmpty(t, createdPeerID)

	// Delete
	testutil.Cleanup(t, func(ctx context.Context) {
		err := api.Delete(ctx, createdPeerID)
		require.NoError(t, err)
	})
}
