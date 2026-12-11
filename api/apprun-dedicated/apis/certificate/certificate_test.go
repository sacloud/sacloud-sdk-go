// Copyright 2026- The sacloud/apprun-dedicated-api-go authors
// SPDX-License-Identifier: Apache-2.0

package certificate_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/google/uuid"
	. "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/certificate"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	apprun_test "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T, v interface{ Encode(*jx.Encoder) }, s ...int) (assert *require.Assertions, api CertificateAPI) {
	clid := v1.ClusterID(uuid.New())
	assert = require.New(t)
	client, err := apprun_test.NewTestClient(t, v, s...)
	assert.NoError(err)
	api = NewCertificateOp(client, clid)
	return assert, api
}

func TestNewCertificateOp(t *testing.T) {
	assert, api := setup(t, nil, http.StatusAccepted)
	assert.NotNil(api)
}

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ListCertificatesResponse
		expected.SetFake()
		expected.SetCertificates(make([]v1.ReadCertificate, 2))
		expected.Certificates[0] = apprun_test.FakeCertificate()
		expected.Certificates[1] = apprun_test.FakeCertificate()
		assert, api := setup(t, &expected)

		actual, cursor, err := api.List(t.Context(), 0, nil)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.NotNil(cursor)
		assert.Equal(expected.GetCertificates(), actual)
		assert.Equal(expected.GetNextCursor().Or(v1.CertificateID(uuid.Nil)), *cursor)
	})

	t.Run("403", func(t *testing.T) {
		expected := apprun_test.Fake403Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		actual, cursor, err := api.List(t.Context(), 0, nil)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.Nil(cursor)
		assert.False(saclient.IsNotFoundError(err))
	})
}

func TestCreate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.CreateCertificateResponse
		expected.SetFake()
		assert, api := setup(t, &expected)

		c, p, err := apprun_test.OreSign()
		assert.NoError(err)

		actual, err := api.Create(t.Context(), CreateParams{
			Name:           super.RandomName("cert", 8, super.CharSetAlphaNum),
			CertificatePEM: string(c),
			PrivateKeyPEM:  string(p),
		})

		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(expected.GetCertificate(), *actual)
	})

	t.Run("400", func(t *testing.T) {
		expected := apprun_test.Fake400Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		c, p, err := apprun_test.OreSign()
		assert.NoError(err)

		actual, err := api.Create(t.Context(), CreateParams{
			Name:           super.RandomName("cert", 8, super.CharSetAlphaNum),
			CertificatePEM: string(c),
			PrivateKeyPEM:  string(p),
		})

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.False(saclient.IsNotFoundError(err))
	})
}

func TestRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ReadCertificateResponse
		cid := v1.CertificateID(uuid.New())
		expected.SetFake()
		expected.Certificate = apprun_test.FakeCertificate()
		expected.Certificate.SetCertificateID(cid)
		assert, api := setup(t, &expected)

		actual, err := api.Read(t.Context(), cid)

		assert.NoError(err)
		assert.NotNil(actual)
		assert.Equal(cid, actual.GetCertificateID())
	})

	t.Run("404", func(t *testing.T) {
		expected := apprun_test.Fake404Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		certID := v1.CertificateID(uuid.New())
		actual, err := api.Read(t.Context(), certID)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.Nil(actual)
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)
		cid := v1.CertificateID(uuid.New())
		c, p, err := apprun_test.OreSign()
		assert.NoError(err)

		err = api.Update(t.Context(), cid, UpdateParams{
			Name:           super.RandomName("cert", 8, super.CharSetAlphaNum),
			CertificatePEM: string(c),
			PrivateKeyPEM:  string(p),
		})

		assert.NoError(err)
	})

	t.Run("400", func(t *testing.T) {
		expected := apprun_test.Fake400Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))
		cid := v1.CertificateID(uuid.New())
		c, p, err := apprun_test.OreSign()
		assert.NoError(err)

		err = api.Update(t.Context(), cid, UpdateParams{
			Name:           super.RandomName("cert", 8, super.CharSetAlphaNum),
			CertificatePEM: string(c),
			PrivateKeyPEM:  string(p),
		})

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.False(saclient.IsNotFoundError(err))
	})
}

func TestDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		assert, api := setup(t, nil, http.StatusNoContent)

		certID := v1.CertificateID(uuid.New())
		err := api.Delete(t.Context(), certID)

		assert.NoError(err)
	})

	t.Run("404", func(t *testing.T) {
		expected := apprun_test.Fake404Error()
		assert, api := setup(t, &expected, int(expected.GetStatus()))

		certID := v1.CertificateID(uuid.New())
		err := api.Delete(t.Context(), certID)

		assert.Error(err)
		assert.Equal(int(expected.GetStatus()), saclient.StatusCodeOf(err))
		assert.True(saclient.IsNotFoundError(err))
	})
}

func TestIntegrated(t *testing.T) {
	assert, client := apprun_test.IntegratedClient(t)
	assert.NotNil(client)

	cid, deleter := apprun_test.IntegratedCluster(t.Context(), assert, client)
	super.Cleanup(t, deleter)

	api := NewCertificateOp(client, cid)
	assert.NotNil(api)

	t.Run("Create", func(t *testing.T) {
		certName := super.RandomName("test-", 15, super.CharSetAlphaNum)
		c, p, err := apprun_test.OreSign()
		assert.NoError(err)

		cert, err := api.Create(t.Context(), CreateParams{
			Name:           certName,
			CertificatePEM: string(c),
			PrivateKeyPEM:  string(p),
		})
		assert.NoError(err)
		assert.NotNil(cert)

		certID := cert.CertificateID
		deleted := false

		super.Cleanup(t, func(c context.Context) {
			if deleted {
				return
			}
			err = api.Delete(c, certID)
			assert.NoError(err)
		})

		t.Run("List", func(t *testing.T) {
			list := apprun_test.RepeatedList(func(cursor *v1.CertificateID) (res []v1.ReadCertificate, next *v1.CertificateID) {
				res, next, err := api.List(t.Context(), 10, cursor)
				assert.NoError(err)
				return
			})
			assert.NotEmpty(list)
		})

		t.Run("Read", func(t *testing.T) {
			actual, err := api.Read(t.Context(), certID)
			assert.NoError(err)
			assert.NotNil(actual)
			assert.Equal(certID, actual.GetCertificateID())
			assert.Equal(certName, actual.GetName())
		})

		t.Run("Update", func(t *testing.T) {
			c2, p2, err := apprun_test.OreSign()
			assert.NoError(err)
			err = api.Update(t.Context(), certID, UpdateParams{
				Name:           super.RandomName("test-", 15, super.CharSetAlphaNum),
				CertificatePEM: string(c2),
				PrivateKeyPEM:  string(p2),
			})
			assert.NoError(err)
		})

		t.Run("Delete", func(t *testing.T) {
			err := api.Delete(t.Context(), certID)
			assert.NoError(err)
			deleted = true
		})
	})
}
