// Copyright 2026- The sacloud/saclient-go Authors
// SPDX-License-Identifier: Apache-2.0

package saclient

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewToken(t *testing.T) {
	t.Run("response uses memory cache when file cache is unavailable", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			request := requests.Add(1)
			_, _ = fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":3600}`, request)
		}))
		t.Cleanup(server.Close)

		blockedDir := filepath.Join(t.TempDir(), "not-a-directory")
		require.NoError(t, os.WriteFile(blockedDir, []byte("block"), 0o600))

		cfg := config{
			"TokenEndpoint":          server.URL,
			"ServicePrincipalID":     "principal",
			"ServicePrincipalKeyKID": "key-id",
			"PrivateKey":             newTestPrivateKeyPEM(t),
			"Profile":                &Profile{dir: blockedDir, Name: "profile"},
		}
		for i := range 2 {
			d := &doer{client: server.Client()}
			response, err := d.newTokenResponse(context.Background(), &cfg)
			require.NoError(t, err)
			require.Equal(t, "token-1", response.Token.AccessToken, "call %d", i+1)
		}
		require.EqualValues(t, 1, requests.Load())
	})

	t.Run("response uses memory cache without profile", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			request := requests.Add(1)
			_, _ = fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":3600}`, request)
		}))
		t.Cleanup(server.Close)

		cfg := config{
			"TokenEndpoint":          server.URL,
			"ServicePrincipalID":     "principal",
			"ServicePrincipalKeyKID": "key-id",
			"PrivateKey":             newTestPrivateKeyPEM(t),
		}
		for i := range 2 {
			d := &doer{client: server.Client()}
			response, err := d.newTokenResponse(context.Background(), &cfg)
			require.NoError(t, err)
			require.Equal(t, "token-1", response.Token.AccessToken, "call %d", i+1)
		}
		require.EqualValues(t, 1, requests.Load())
	})
}

func TestGetAuth(t *testing.T) {
	t.Run("basic and no credentials", func(t *testing.T) {
		tests := []struct {
			name string
			env  []string
			want string
		}{
			{name: "none", env: []string{}, want: ""},
			{name: "basic", env: []string{"SAKURA_ACCESS_TOKEN=user", "SAKURA_ACCESS_TOKEN_SECRET=pass"}, want: "Basic dXNlcjpwYXNz"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				client := new(Client)
				require.NoError(t, client.SetWith(WithoutProfile()))
				require.NoError(t, client.SetEnviron(tt.env))

				auth, err := client.GetAuth(t.Context())
				require.NoError(t, err)
				require.Equal(t, tt.want, auth.Authorization)
				require.Nil(t, auth.ExpiresAt)
				encoded, err := json.Marshal(auth)
				require.NoError(t, err)
				require.JSONEq(t, fmt.Sprintf(`{"authorization":%q,"expires_at":null}`, tt.want), string(encoded))
				require.Error(t, client.SetWith(WithUserAgent("too late")))
			})
		}
	})

	t.Run("respects automatic auth and not middleware", func(t *testing.T) {
		var received string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			received = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(server.Close)

		client := new(Client)
		require.NoError(t, client.SetWith(WithoutProfile(), WithBearerToken("override")))
		require.NoError(t, client.SetEnviron([]string{
			"SAKURA_ACCESS_TOKEN=user",
			"SAKURA_ACCESS_TOKEN_SECRET=pass",
		}))

		auth, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Basic dXNlcjpwYXNz", auth.Authorization)

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
		require.NoError(t, err)

		resp, err := client.Do(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, "Bearer override", received)

		client = new(Client)
		require.NoError(t, client.SetWith(WithoutProfile()))
		require.NoError(t, client.SetEnviron([]string{"SAKURA_ACCESS_TOKEN=user"}))

		req, err = http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "custom")

		resp, err = client.Do(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, "custom", received)

		client = new(Client)
		require.NoError(t, client.SetWith(WithoutProfile(), WithFavouringBasicAuthentication()))
		require.NoError(t, client.SetEnviron([]string{
			"SAKURA_ACCESS_TOKEN=user",
			"SAKURA_ACCESS_TOKEN_SECRET=pass",
			"SAKURA_PRIVATE_KEY=not-a-key",
		}))

		auth, err = client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Basic dXNlcjpwYXNz", auth.Authorization)
	})

	t.Run("bearer token cache and refresh", func(t *testing.T) {
		var tokenRequests atomic.Int32
		var apiHeader string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/token" {
				n := tokenRequests.Add(1)
				_, _ = fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":3600}`, n)
				return
			}
			apiHeader = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(server.Close)

		key := newTestPrivateKeyPEM(t)
		client := new(Client)
		require.NoError(t, client.SetWith(WithoutProfile()))
		require.NoError(t, client.SetEnviron([]string{
			"SAKURA_TOKEN_ENDPOINT=" + server.URL + "/token",
			"SAKURA_SERVICE_PRINCIPAL_ID=principal",
			"SAKURA_SERVICE_PRINCIPAL_KEY_KID=key-id",
			"SAKURA_PRIVATE_KEY=" + key,
			"SAKURA_ACCESS_TOKEN=user",
			"SAKURA_ACCESS_TOKEN_SECRET=pass",
		}))

		before := time.Now()
		auth, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Bearer token-1", auth.Authorization)
		require.NotNil(t, auth.ExpiresAt)
		require.False(t, auth.ExpiresAt.Before(before.Add(time.Hour)))
		require.False(t, auth.ExpiresAt.After(time.Now().Add(time.Hour)))

		encoded, err := json.Marshal(auth)
		require.NoError(t, err)
		require.JSONEq(t, fmt.Sprintf(`{"authorization":"Bearer token-1","expires_at":%q}`, auth.ExpiresAt.Format(time.RFC3339Nano)), string(encoded))

		again, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, auth, again)

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/api", nil)
		require.NoError(t, err)

		resp, err := client.Do(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, auth.Authorization, apiHeader)
		require.EqualValues(t, 1, tokenRequests.Load())

		i, err := client.doPopulate()
		require.NoError(t, err)

		cacheID, err := cacheKey(&i.c)
		require.NoError(t, err)

		cache := cacheFor(cacheID)
		cache.Lock()
		cached, ok := cache.response.Get()
		originalExpiry := cached.expiresAt()
		cached.CachedAt = time.Now().Add(-time.Hour + 10*time.Second)
		cache.response = optionSome(cached)
		cache.Unlock()
		require.True(t, ok)
		require.Equal(t, originalExpiry, *auth.ExpiresAt)

		req, err = http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/api", nil)
		require.NoError(t, err)

		resp, err = client.Do(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())

		refreshed, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Bearer token-2", refreshed.Authorization)
		require.Equal(t, refreshed.Authorization, apiHeader)
		require.NotNil(t, refreshed.ExpiresAt)
		require.True(t, refreshed.ExpiresAt.After(time.Now().Add(59*time.Minute)))
		require.EqualValues(t, 2, tokenRequests.Load())
	})

	t.Run("file cache expiry", func(t *testing.T) {
		var tokenRequests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			tokenRequests.Add(1)
			_, _ = fmt.Fprint(w, `{"access_token":"new","token_type":"Bearer","expires_in":3600}`)
		}))
		t.Cleanup(server.Close)

		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "profile", "cache"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "profile", "config.json"), []byte(`{}`), 0o600))

		key := newTestPrivateKeyPEM(t)
		profile := &Profile{dir: dir, Name: "profile"}
		path, err := profile.GetCacheFilePath(nil, &key)
		require.NoError(t, err)

		cached := cachedTokenResponse{
			Token:    tokenResponse{AccessToken: "file", TokenType: "Bearer", ExpiresIn: 3600},
			CachedAt: time.Now().Add(-time.Minute).UTC().Truncate(time.Second),
		}
		data, err := json.Marshal(cached)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o600))

		client := new(Client)
		require.NoError(t, client.SetEnviron([]string{
			"SAKURACLOUD_PROFILE_DIR=" + dir,
			"SAKURA_PROFILE=profile",
			"SAKURA_TOKEN_ENDPOINT=" + server.URL,
			"SAKURA_SERVICE_PRINCIPAL_ID=principal",
			"SAKURA_SERVICE_PRINCIPAL_KEY_KID=key-id",
			"SAKURA_PRIVATE_KEY=" + key,
		}))

		auth, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Bearer file", auth.Authorization)
		require.NotNil(t, auth.ExpiresAt)
		require.Equal(t, cached.expiresAt(), *auth.ExpiresAt)
		require.Zero(t, tokenRequests.Load())

		i, err := client.doPopulate()
		require.NoError(t, err)

		cacheID, err := cacheKey(&i.c)
		require.NoError(t, err)

		caches.Delete(cacheID)
		cached.CachedAt = time.Now().Add(-time.Hour + 10*time.Second)
		data, err = json.Marshal(cached)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o600))

		auth, err = client.GetAuth(t.Context())
		require.NoError(t, err)
		require.Equal(t, "Bearer new", auth.Authorization)
		require.NotNil(t, auth.ExpiresAt)
		require.EqualValues(t, 1, tokenRequests.Load())
	})

	t.Run("fake bearer is not cached", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("fake token acquisition must not call the server")
		}))
		t.Cleanup(server.Close)

		client := new(Client)
		require.NoError(t, client.SetWith(WithoutProfile(), WithTestServer(server)))
		require.NoError(t, client.SetEnviron([]string{
			"SAKURA_SERVICE_PRINCIPAL_ID=principal",
			"SAKURA_SERVICE_PRINCIPAL_KEY_KID=key-id",
			"SAKURA_PRIVATE_KEY=" + newTestPrivateKeyPEM(t),
		}))

		first, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.NotNil(t, first.ExpiresAt)
		require.Contains(t, first.Authorization, "Bearer ")

		second, err := client.GetAuth(t.Context())
		require.NoError(t, err)
		require.NotEqual(t, first.Authorization, second.Authorization)
	})

	t.Run("error cases", func(t *testing.T) {
		var nilClient *Client
		_, err := nilClient.GetAuth(t.Context())
		require.ErrorContains(t, err, "nil client")

		client := new(Client)
		require.NoError(t, client.SetWith(WithoutProfile()))
		require.NoError(t, client.SetEnviron([]string{"SAKURA_ACCESS_TOKEN=user"}))
		_, err = client.GetAuth(t.Context())
		require.ErrorContains(t, err, "missing AccessTokenSecret")

		client = new(Client)
		require.NoError(t, client.SetWith(WithoutProfile(), WithFavouringBearerAuthentication()))
		require.NoError(t, client.SetEnviron([]string{}))
		_, err = client.GetAuth(t.Context())
		require.ErrorContains(t, err, "ServicePrincipalID is absent")

		client = new(Client)
		require.NoError(t, client.SetWith(WithoutProfile(), WithCACertPEM([]byte("invalid"))))
		require.NoError(t, client.SetEnviron([]string{}))
		_, err = client.GetAuth(t.Context())
		require.Error(t, err)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "token endpoint failed", http.StatusBadRequest)
		}))
		t.Cleanup(server.Close)

		client = new(Client)
		require.NoError(t, client.SetWith(WithoutProfile()))
		require.NoError(t, client.SetEnviron([]string{
			"SAKURA_TOKEN_ENDPOINT=" + server.URL,
			"SAKURA_SERVICE_PRINCIPAL_ID=principal",
			"SAKURA_SERVICE_PRINCIPAL_KEY_KID=key-id",
			"SAKURA_PRIVATE_KEY=" + newTestPrivateKeyPEM(t),
		}))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err = client.GetAuth(ctx)
		require.ErrorIs(t, err, context.Canceled)

		_, err = client.GetAuth(t.Context())
		require.ErrorContains(t, err, "token endpoint failed")
	})
}

func newTestPrivateKeyPEM(t *testing.T) string {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}))
}
