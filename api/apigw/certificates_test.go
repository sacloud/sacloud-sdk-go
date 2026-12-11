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

func TestNewCertificateOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewCertificateOp(c)
	require.NotNil(t, op)
}

func certOp(t *testing.T, v any, s ...int) apigw.CertificateAPI {
	return apigw.NewCertificateOp(MockedClient(t, &v, s...))
}

func fakeCertificate() *v1.Certificate {
	var item v1.Certificate
	item.SetFake()
	crtRsa, _ := os.ReadFile("./testdata/rsa.crt")
	keyRsa, _ := os.ReadFile("./testdata/rsa.key")
	crtEcdsa, _ := os.ReadFile("./testdata/ecdsa.crt")
	keyEcdsa, _ := os.ReadFile("./testdata/ecdsa.key")
	item.Name = v1.NewOptName("test-cert")
	item.Rsa = v1.NewOptCertificateDetails(v1.CertificateDetails{
		Cert: v1.NewOptString(string(crtRsa)),
		Key:  v1.NewOptString(string(keyRsa)),
	})
	item.Ecdsa = v1.NewOptCertificateDetails(v1.CertificateDetails{
		Cert: v1.NewOptString(string(crtEcdsa)),
		Key:  v1.NewOptString(string(keyEcdsa)),
	})
	return &item
}

func TestCertificateList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetCertificatesOK
		resBody.SetFake()
		resBody.Apigw.Certificates = []v1.Certificate{*fakeCertificate()}
		expected := jsonify(t, resBody.Apigw.Certificates)

		res, err := certOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := certOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestCertificateCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var cert v1.Certificate
		cert = *fakeCertificate()
		resBody := v1.AddCertificateCreated{Apigw: v1.AddCertificateCreatedApigw{Certificate: v1.NewOptCertificate(cert)}}
		expected := jsonify(t, resBody.Apigw.Certificate.Value)

		actual, err := certOp(t, &resBody, http.StatusCreated).Create(t.Context(), &v1.Certificate{Name: v1.NewOptName("test-cert")})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := certOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), &v1.Certificate{Name: v1.NewOptName("test-cert")})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestCertificateUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := certOp(t, nil, http.StatusNoContent).Update(t.Context(), fakeCertificate(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := certOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), fakeCertificate(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestCertificateDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := certOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := certOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestCertificateAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := context.Background()
	certOp := apigw.NewCertificateOp(client)

	/*
	 * 以下の証明書ファイルはテスト用に適当な内容で生成したものです。
	 * % openssl genpkey -algorithm RSA -out rsa.key
	 * % openssl req -new -x509 -key rsa.key -out rsa.crt -days 1000
	 * % openssl ecparam -name prime256v1 -out server.key -genkey
	 * % openssl req -new -x509 -key ecdsa.key -out ecdsa.crt -days 1000
	 */
	crtRsa, _ := os.ReadFile("./testdata/rsa.crt")
	keyRsa, _ := os.ReadFile("./testdata/rsa.key")
	crtEcdsa, _ := os.ReadFile("./testdata/ecdsa.crt")
	keyEcdsa, _ := os.ReadFile("./testdata/ecdsa.key")
	certArg := v1.Certificate{
		Name: v1.NewOptName("test-cert"),
		Rsa: v1.NewOptCertificateDetails(v1.CertificateDetails{
			Cert: v1.NewOptString(string(crtRsa)),
			Key:  v1.NewOptString(string(keyRsa)),
		}),
		Ecdsa: v1.NewOptCertificateDetails(v1.CertificateDetails{
			Cert: v1.NewOptString(string(crtEcdsa)),
			Key:  v1.NewOptString(string(keyEcdsa)),
		}),
	}

	cert, err := certOp.Create(ctx, &certArg)
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = certOp.Delete(ctx, cert.ID.Value)
		assert.NoError(t, err)
	})

	err = certOp.Update(ctx, &certArg, cert.ID.Value)
	assert.NoError(t, err)

	certs, err := certOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(certs), 0)
}
