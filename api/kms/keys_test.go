package kms_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"testing"

	kms "github.com/sacloud/sacloud-sdk-go/api/kms"
	v1 "github.com/sacloud/sacloud-sdk-go/api/kms/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewKeyOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusAccepted)
	op := kms.NewKeyOp(c)
	require.NotNil(t, op)
}

var fakeBadRequest = map[string]any{
	"IsFatal": true,
	"Status":  "400 bad request",
	"Message": "bad request",
}

func op(t *testing.T, v any, s ...int) kms.KeyAPI { return kms.NewKeyOp(MockedClient(t, &v, s...)) }

func TestList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var k v1.Key
		k.SetFake()
		var expected v1.PaginatedKeyList
		expected.SetFake()
		expected.SetCount(1)
		expected.SetKeys([]v1.Key{k})

		res, err := op(t, expected).List(t.Context(), new(65536), new(32768))

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotEmpty(t, res)
		assert.Len(t, res, 1)
		assert.Equal(t, k, res[0])
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).List(t.Context(), new(0), new(0))

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var r v1.WrappedCreateKeyResponse
		r.SetFake()
		expected := r.GetKey()

		actual, err := op(t, &r, http.StatusCreated).Create(t.Context(), kms.CreateParams{
			Name:        "key gen from go",
			Description: new("key gen from go client"),
			Tags:        []string{"tag1", "tag2"},
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), kms.CreateParams{
			Name:        "test",
			Description: nil,
			PlainKey:    nil,
			Tags:        nil,
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKey
		r.SetFake()
		expected := r.GetKey()

		actual, err := op(t, &r).Read(t.Context(), "test")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})

	t.Run("404", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestUpdate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKey
		r.SetFake()
		expected := r.GetKey()

		actual, err := op(t, &r).Update(t.Context(), "test", kms.UpdateParams{
			Name:        "key gen from go 2",
			Description: new("key gen from go client 2"),
			Tags:        []string{"Test"},
		})

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", kms.UpdateParams{Name: "something"})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestRotate(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKey
		r.SetFake()
		expected := r.GetKey()

		actual, err := op(t, &r).Rotate(t.Context(), "test")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Rotate(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestChangeStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedChangeKeyState
		r.SetFake()
		k := r.GetKey()
		expected := k.GetStatus()

		actual, err := op(t, &r).ChangeStatus(t.Context(), "test", v1.ChangeKeyStateRequestStatusSuspended)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).ChangeStatus(t.Context(), "", v1.ChangeKeyStateRequestStatusActive)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestScheduleDestruction(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKeyScheduledDestruction
		r.SetFake()
		expected := r.GetKey()

		actual, err := op(t, &r).ScheduleDestruction(t.Context(), "test", 7)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).ScheduleDestruction(t.Context(), "", 9)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "unexpected status code")
	})
}

func TestEncrypt(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKeyCipher
		r.SetFake()
		k := r.GetKey()
		expected := k.GetCipher()

		actual, err := op(t, &r).Encrypt(t.Context(), "test", []byte{0}, v1.EncryptionRequestAlgoAes256Cbc)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Encrypt(t.Context(), "foo", []byte{}, v1.EncryptionRequestAlgoAes256Cbc)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "<<details redacted>>")
	})
}

func TestDecrypt(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var r v1.WrappedKeyPlain
		r.SetFake() // breaks base64...
		str := testutil.Random(32, testutil.CharSetAlphaNum)
		expected := []byte(str)
		b64 := base64.StdEncoding.EncodeToString(expected)
		r.Key.SetPlain(b64)

		actual, err := op(t, &r).Decrypt(t.Context(), "test", "crypto")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := op(t, fakeBadRequest, http.StatusBadRequest).Decrypt(t.Context(), "foo", "bar")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "<<details redacted>>")
	})
}

func TestKeyAPI(t *testing.T) {
	ctx := t.Context()
	keyOp := kms.NewKeyOp(IntegratedClient(t))

	t.Run("smoke", func(t *testing.T) {
		resCreate, err := keyOp.Create(ctx, kms.CreateParams{
			Name:        "key gen from go",
			Description: new("key gen from go client"),
			Tags:        []string{"tag1", "tag2"},
		})
		require.NoError(t, err, "failed to create key")
		assert.Equal(t, "key gen from go", resCreate.Name)

		testutil.Cleanup(t, func(c context.Context) {
			_, err = keyOp.ScheduleDestruction(c, resCreate.ID, 7)
			require.NoError(t, err, "failed to delete key")
		})

		resList, err := keyOp.List(ctx, nil, nil)
		assert.NoError(t, err, "failed to list keys")

		found := false
		for _, key := range resList {
			if key.ID == resCreate.ID {
				found = true
				assert.Equal(t, "key gen from go client", key.Description)
			}
		}
		assert.True(t, found, "created key not found in list")

		updated, err := keyOp.Update(ctx, resCreate.ID, kms.UpdateParams{
			Name:        "key gen from go 2",
			Description: new("key gen from go client 2"),
			Tags:        []string{"Test"},
		})
		assert.NoError(t, err, "failed to update key")
		assert.Equal(t, "key gen from go 2", updated.Name)
		assert.Equal(t, "key gen from go client 2", updated.Description)
		assert.Equal(t, []string{"Test"}, updated.Tags)
		assert.Equal(t, v1.KeyStatusActive, updated.Status)
		assert.Equal(t, 0, updated.LatestVersion)

		plain := []byte("hello world!")
		cipher, err := keyOp.Encrypt(ctx, resCreate.ID, plain, v1.EncryptionRequestAlgoAes256Gcm)
		assert.NoError(t, err, "failed to encrypt data")

		decrypted, err := keyOp.Decrypt(ctx, resCreate.ID, cipher)
		assert.NoError(t, err, "failed to decrypt data")
		assert.Equal(t, plain, decrypted)

		rotated, err := keyOp.Rotate(ctx, resCreate.ID)
		assert.NoError(t, err, "failed to rotate key")
		assert.Equal(t, 1, rotated.LatestVersion)

		_, err = keyOp.ChangeStatus(ctx, resCreate.ID, v1.ChangeKeyStateRequestStatusSuspended)
		assert.NoError(t, err, "failed to change key status")

		read, err := keyOp.Read(ctx, resCreate.ID)
		assert.NoError(t, err, "failed to read key for Rotate / ChangeStatus")
		assert.Equal(t, v1.KeyStatusSuspended, read.Status)
		assert.Equal(t, 1, read.LatestVersion)

		_, err = keyOp.ScheduleDestruction(ctx, resCreate.ID, 100)
		assert.Error(t, err, "schedule destruction: longer pending days must be an error")

		_, err = keyOp.ScheduleDestruction(ctx, resCreate.ID, 10)
		assert.NoError(t, err, "failed to schedule destruction")

		read, err = keyOp.Read(ctx, resCreate.ID)
		assert.NoError(t, err, "failed to read key for ScheduleDestruction")
		assert.Equal(t, v1.KeyStatusPendingDestruction, read.Status)
	})

	t.Run("empty tags", func(t *testing.T) {
		resCreate, err := keyOp.Create(ctx, kms.CreateParams{
			Name:        "key gen from go",
			Description: new("key gen from go client"),
			Tags:        nil,
		})
		require.NoError(t, err, "failed to create key")
		assert.Equal(t, "key gen from go", resCreate.Name)

		testutil.Cleanup(t, func(c context.Context) {
			_, err = keyOp.ScheduleDestruction(c, resCreate.ID, 7)
			require.NoError(t, err, "failed to delete key")
		})

		updated, err := keyOp.Update(ctx, resCreate.ID, kms.UpdateParams{
			Name:        "key gen from go 2",
			Description: new("key gen from go client 2"),
			Tags:        nil,
		})
		assert.NoError(t, err, "failed to update key")
		assert.Equal(t, "key gen from go 2", updated.Name)
		assert.Equal(t, "key gen from go client 2", updated.Description)
		assert.Equal(t, []string{}, updated.Tags)
		assert.Equal(t, v1.KeyStatusActive, updated.Status)
		assert.Equal(t, 0, updated.LatestVersion)
	})
}
