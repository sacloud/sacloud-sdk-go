// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package securitycontrol_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sc "github.com/sacloud/sacloud-sdk-go/api/security-control"
	v1 "github.com/sacloud/sacloud-sdk-go/api/security-control/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

func mocker(t *testing.T, v any, s int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(s)
		if s == http.StatusNoContent {
			return
		}
		if v == nil {
			return
		}
		b, err := json.Marshal(v)
		require.NoError(t, err)

		_, err = w.Write(b)
		require.NoError(t, err)
	}
}

func MockedClient(t *testing.T, v any, s ...int) *v1.Client {
	s = append(s, http.StatusOK)

	m := mocker(t, v, s[0])
	sv := httptest.NewServer(m)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(
		saclient.WithTestServer(sv),
	)
	require.NoError(t, e)

	c, e := sc.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return c
}

func IntegratedClient(t *testing.T) *v1.Client {
	testutil.PreCheckTestAcc(t)
	testutil.PreCheckEnvsFunc(
		"SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_ID",
		"SAKURA_SECURITY_CONTROL_SERVICE_PRINCIPAL_KEY_KID",
		"SAKURA_SIMPLE_NOTIFICATION_GROUP_ID",
	)(t)

	client, err := sc.NewClient(&theClient)
	require.NoError(t, err)

	return client
}
