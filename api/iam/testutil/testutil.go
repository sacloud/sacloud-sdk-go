// Copyright 2025- The sacloud/iam-api-go Authors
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

package testutil

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/iam"
	"github.com/sacloud/sacloud-sdk-go/api/iam/apis/folder"
	"github.com/sacloud/sacloud-sdk-go/api/iam/apis/project"
	"github.com/sacloud/sacloud-sdk-go/api/iam/apis/serviceprincipal"
	"github.com/sacloud/sacloud-sdk-go/api/iam/apis/user"
	v1 "github.com/sacloud/sacloud-sdk-go/api/iam/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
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

		j, e := json.Marshal(v)
		require.NoError(t, e)

		_, e = w.Write(j)
		require.NoError(t, e)
	}
}

func NewTestClient(t *testing.T, v any, s ...int) (c *v1.Client) {
	s = append(s, http.StatusOK)
	h := mocker(t, v, s[0])
	sv := httptest.NewServer(h)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv))
	require.NoError(t, e)

	c, e = iam.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)
	require.NoError(t, sa.Populate())

	return
}

func IntegratedClient(
	t *testing.T,
) (
	assert *require.Assertions,
	client *v1.Client,
) {
	testutil.PreCheckTestAcc(t)

	assert = require.New(t)
	err := theClient.SetEnviron(os.Environ())
	assert.NoError(err)

	err = theClient.Populate()
	assert.NoError(err)

	authen, err := theClient.DupWith(
		saclient.WithFavouringBearerAuthentication(),
		saclient.WithTraceMode("error"),
	)
	assert.NoError(err)

	err = authen.Populate()
	assert.NoError(err)

	client, err = iam.NewClient(authen)
	assert.NoError(err)
	return assert, client
}

func Myself() (
	ret struct {
		PrincipalID int
		KID         string
	},
) {
	j := theClient.JSON()

	if v, ok := j["ServicePrincipalID"]; !ok {
		msg := fmt.Sprintf("failed to parse ServicePrincipalID: %#+v", j)
		panic(msg)
	} else if w, ok := v.(string); !ok {
		msg := fmt.Sprintf("failed to parse ServicePrincipalKeyID: %#+v", v)
		panic(msg)
	} else if x, err := strconv.ParseInt(w, 0, 64); err != nil {
		msg := fmt.Sprintf("failed to parse ServicePrincipalID: %s", err)
		panic(msg)
	} else {
		ret.PrincipalID = int(x)
	}

	if v, ok := j["ServicePrincipalKeyID"]; !ok {
		msg := fmt.Sprintf("failed to parse ServicePrincipalKeyID: %#+v", j)
		panic(msg)
	} else if w, ok := v.(string); !ok {
		msg := fmt.Sprintf("failed to parse ServicePrincipalKeyID: %#+v", v)
		panic(msg)
	} else {
		ret.KID = w
	}
	return ret
}

func NewFolder(
	t *testing.T,
	client *v1.Client,
) (
	ret *v1.Folder,
	deleter func(c context.Context),
) {
	var err error
	api := iam.NewFolderOp(client)
	params := folder.CreateParams{
		Name: super.RandomName("folder", 32, super.CharSetAlphaNum),
	}
	if ret, err = api.Create(t.Context(), params); err != nil {
		t.Fatalf("Project.Create() failed: %s", err)
	} else {
		deleter = func(c context.Context) { _ = api.Delete(c, ret.GetID()) }
	}
	return
}

func NewProject(
	t *testing.T,
	client *v1.Client,
) (
	ret *v1.Project,
	deleter func(c context.Context),
) {
	var err error
	api := iam.NewProjectOp(client)
	params := project.CreateParams{
		Name: super.RandomName("project", 32, super.CharSetAlphaNum),
		Code: super.RandomName("code", 16, super.CharSetAlphaNum),
	}
	if ret, err = api.Create(t.Context(), params); err != nil {
		t.Fatalf("Project.Create() failed: %s", err)
	} else {
		deleter = func(c context.Context) { _ = api.Delete(c, ret.GetID()) }
	}
	return
}

func NewUser(
	t *testing.T,
	client *v1.Client,
) (
	ret *v1.User,
	deleter func(c context.Context),
) {
	var err error
	api := iam.NewUserOp(client)
	params := user.CreateParams{
		Name:     super.RandomName("user", 32, super.CharSetAlphaNum),
		Password: super.Random(64, super.CharSetAlphaNum),
		Code:     super.RandomName("code", 16, super.CharSetAlphaNum),
	}
	if ret, err = api.Create(t.Context(), params); err != nil {
		t.Fatalf("User.Create() failed: %s", err)
	} else {
		deleter = func(c context.Context) { _ = api.Delete(c, ret.GetID()) }
	}
	return
}

func NewPrincipal(
	t *testing.T,
	client *v1.Client,
	project int,
) (
	ret *v1.ServicePrincipal,
	deleter func(c context.Context),
) {
	var err error
	api := iam.NewServicePrincipalOp(client)
	params := serviceprincipal.CreateParams{
		ProjectID: project,
		Name:      super.RandomName("user", 32, super.CharSetAlphaNum),
	}
	if ret, err = api.Create(t.Context(), params); err != nil {
		t.Fatalf("User.Create() failed: %s", err)
	} else {
		deleter = func(c context.Context) { _ = api.Delete(c, ret.GetID()) }
	}
	return
}
