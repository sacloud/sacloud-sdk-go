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
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"testing"
	"time"

	. "github.com/sacloud/sacloud-sdk-go/api/cloudhsm"
	v1 "github.com/sacloud/sacloud-sdk-go/api/cloudhsm/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func clientOp(t *testing.T, resp any, status ...int) (ClientAPI, error) {
	return NewClientOp(newTestClient(t, resp, status...), &TemplateCloudHSM)
}

func TestCloudHSMClientOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedCloudHSMClientList{
			Count:   1,
			From:    0,
			Total:   1,
			Clients: []v1.CloudHSMClient{TemplateCloudHSMClient},
		}
		api, err := clientOp(t, expected)
		require.NoError(t, err)

		clients, err := api.List(t.Context(), nil, nil)
		require.NoError(t, err)
		require.NotNil(t, clients)
		require.Len(t, clients, 1)
	})
}

func TestCloudHSMClientOp_Create(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		api, err := clientOp(t, TemplateWrappedCreateCloudHSMClient, http.StatusCreated)
		require.NoError(t, err)

		res, err := api.Create(t.Context(), CloudHSMClientCreateParams{
			Name:        "client-name",
			Certificate: "cert-1",
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateCreateCloudHSMClient.GetName(), res.GetName())
		require.Equal(t, TemplateCreateCloudHSMClient.GetCertificate(), res.GetCertificate())
	})

	t.Run("422", func(t *testing.T) {
		expected := newErrorResponse("Invalid request body.")
		api, err := clientOp(t, expected, http.StatusUnprocessableEntity)
		require.NoError(t, err)

		clientObj, err := api.Create(t.Context(), CloudHSMClientCreateParams{
			Name:        "test client",
			Certificate: "test certificate",
		})
		require.Nil(t, clientObj)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body")
	})
}

func TestCloudHSMClientOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		api, err := clientOp(t, &v1.WrappedCloudHSMClient{Client: TemplateCloudHSMClient})
		require.NoError(t, err)

		res, err := api.Read(t.Context(), "client-1")
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, TemplateCloudHSMClient.ID, res.ID)
		require.Equal(t, TemplateCloudHSMClient.Name, res.Name)
	})

	t.Run("404", func(t *testing.T) {
		expected := newErrorResponse("not found")
		api, err := clientOp(t, expected, http.StatusNotFound)
		require.NoError(t, err)

		res, err := api.Read(t.Context(), "client-1")
		require.Nil(t, res)
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		require.ErrorContains(t, err, "not found")
	})
}

func TestCloudHSMClientOp_Update(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		updated := TemplateCloudHSMClient
		updated.Name = "updated-name"
		updated.Certificate = "updated-cert"
		api, err := clientOp(t, &v1.WrappedCloudHSMClient{Client: updated})
		require.NoError(t, err)

		res, err := api.Update(t.Context(), "client-1", "updated-name")
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, "updated-name", res.Name)
		require.Equal(t, "updated-cert", res.Certificate)
	})

	t.Run("422", func(t *testing.T) {
		expected := newErrorResponse("Invalid request body.")
		api, err := clientOp(t, expected, http.StatusUnprocessableEntity)
		require.NoError(t, err)

		res, err := api.Update(t.Context(), "client-1", "test client")
		require.Nil(t, res)
		require.Error(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid request body")
	})
}

func TestCloudHSMClientOp_Delete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		api, err := clientOp(t, nil, http.StatusNoContent)
		require.NoError(t, err)

		err = api.Delete(t.Context(), "12345")
		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		expected := newErrorResponse("Not found")
		api, err := clientOp(t, expected, http.StatusNotFound)
		require.NoError(t, err)

		err = api.Delete(t.Context(), "0")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Not found")
	})
}

func TestCloudHSMClientIntegrated(t *testing.T) {
	client := newIntegratedClient(t)

	testutil.PreCheckEnvsFunc("SAKURA_CLOUDHSM_ID")(t)

	ctx := t.Context()
	hsm, err := NewCloudHSMOp(client).Read(ctx, os.Getenv("SAKURA_CLOUDHSM_ID"))
	require.NoError(t, err)
	require.NotNil(t, hsm)
	require.Equal(t, v1.CloudHSMAvailabilityAvailable, hsm.GetAvailability())
	api, err := NewClientOp(client, hsm)
	require.NoError(t, err)

	cn := testutil.RandomName("client-integrated-", 16, testutil.CharSetAlphaNum)
	pem, _, err := certpem(cn)
	require.NoError(t, err)

	// Create
	created, err := api.Create(ctx, CloudHSMClientCreateParams{
		Name:        cn,
		Certificate: string(pem),
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	// Delete
	testutil.Cleanup(t, func(ctx context.Context) {
		err := api.Delete(ctx, created.GetID())
		require.NoError(t, err)
	})

	// List
	clients, err := api.List(ctx, new(10), new(0))
	require.NoError(t, err)
	require.NotNil(t, clients)
	require.NotEmpty(t, clients)
}

func certpem(cn string) (certPEM, keyPEM []byte, err error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}

	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, nil, err
	}

	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   cn,
			Organization: []string{"Test Organization"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}

	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	return certPEM, keyPEM, nil
}
