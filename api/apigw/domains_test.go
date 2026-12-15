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

func TestNewDomainOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewDomainOp(c)
	require.NotNil(t, op)
}

func domOp(t *testing.T, v any, s ...int) apigw.DomainAPI {
	return apigw.NewDomainOp(MockedClient(t, &v, s...))
}

func fakeDomain() *v1.Domain {
	var item v1.Domain
	item.SetFake()
	item.DomainName = "example.com"
	return &item
}

func TestDomainList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.ListDomainsOK
		resBody.SetFake()
		resBody.Apigw.Domains = []v1.Domain{*fakeDomain()}
		expected := jsonify(t, resBody.Apigw.Domains)

		res, err := domOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := domOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDomainCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var domain v1.Domain
		domain = *fakeDomain()
		resBody := v1.CreateDomainCreated{Apigw: v1.CreateDomainCreatedApigw{Domain: v1.NewOptDomain(domain)}}
		expected := jsonify(t, resBody.Apigw.Domain.Value)

		actual, err := domOp(t, &resBody, http.StatusCreated).Create(t.Context(), &v1.Domain{DomainName: "example.com"})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := domOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), &v1.Domain{DomainName: "example.com"})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDomainUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := domOp(t, nil, http.StatusNoContent).Update(t.Context(), &v1.DomainPUT{}, uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := domOp(t, fakeBadRequest(), http.StatusBadRequest).Update(t.Context(), &v1.DomainPUT{}, uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDomainDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := domOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := domOp(t, fakeBadRequest(), http.StatusBadRequest).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestDomainAPI(t *testing.T) {
	client := IntegratedClient(t)
	ctx := t.Context()
	domainOp := apigw.NewDomainOp(client)

	domain, err := domainOp.Create(ctx, &v1.Domain{DomainName: os.Getenv("SAKURA_TEST_DOMAIN")})
	require.NoError(t, err)

	testutil.Cleanup(t, func(ctx context.Context) {
		err = domainOp.Delete(ctx, domain.ID.Value)
		assert.NoError(t, err)
	})

	// TODO: 証明書を作ってのテストも行うようにする
	// err = domainOp.Update(ctx, &v1.DomainPUT{CertificateId: v1.NewOptUUID(cert.ID.Value)}, domain.ID.Value)

	domains, err := domainOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(domains), 0)
}
