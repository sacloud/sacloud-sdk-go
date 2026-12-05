// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package nosql_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	nosql "github.com/sacloud/sacloud-sdk-go/api/nosql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/nosql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBackupOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := nosql.NewBackupOp(c, fakeDatabaseID())
	require.NotNil(t, op)
}

func backupOp(t *testing.T, v any, s ...int) nosql.BackupAPI {
	return nosql.NewBackupOp(MockedClient(t, &v, s...), fakeDatabaseID())
}

func fakeBackupID() uuid.UUID {
	return uuid.MustParse("01234567-89ab-cdef-0123-456789abcdef")
}

func TestBackupList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlBackupResponse
		resBody.SetFake()
		var backup v1.NosqlBackup
		backup.SetFake()
		resBody.Nosql.Value.Backups = []v1.NosqlBackup{backup}
		expected := jsonify(t, resBody.Nosql.Value.Backups)

		res, err := backupOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := backupOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBackupCreate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlOkResponse
		resBody.SetFake()

		err := backupOp(t, &resBody).Create(t.Context())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := backupOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBackupRestore(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlOkResponse
		resBody.SetFake()

		err := backupOp(t, &resBody).Restore(t.Context(), fakeBackupID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := backupOp(t, fakeBadRequest, http.StatusBadRequest).Restore(t.Context(), fakeBackupID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestBackupDelete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.NosqlOkResponse
		resBody.SetFake()

		err := backupOp(t, &resBody).Delete(t.Context(), fakeBackupID())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := backupOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeBackupID())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
