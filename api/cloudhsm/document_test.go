// Copyright 2026- The sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package cloudhsm_test

import (
	"net/url"
	"testing"

	. "github.com/sacloud/sacloud-sdk-go/api/cloudhsm"
	v1 "github.com/sacloud/sacloud-sdk-go/api/cloudhsm/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func documentOp(t *testing.T, resp any, status ...int) DocumentAPI {
	return NewDocumentOp(newTestClient(t, resp, status...), "license-1")
}

func TestDocumentOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := v1.PaginatedCloudHSMDocumentList{
			Count:             1,
			From:              10,
			Total:             11,
			CloudHSMDocuments: []v1.CloudHSMDocument{TemplateDocument},
			IsOk:              true,
		}
		api := documentOp(t, expected)

		documents, err := api.List(t.Context(), nil, nil)
		require.NoError(t, err)
		require.Len(t, documents, 1)
		require.Equal(t, TemplateDocument, documents[0])
	})

	t.Run("404", func(t *testing.T) {
		api := documentOp(t, newErrorResponse("No documents found."), 404)

		documents, err := api.List(t.Context(), nil, nil)
		require.Nil(t, documents)
		require.Error(t, err)
		require.Equal(t, 404, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "No documents found")
	})
}

func TestDocumentOp_Download(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		expected := map[string]any{
			"Document": map[string]string{
				"URL": "https://example.com/document.zip",
			},
			"is_ok": true,
		}
		api := documentOp(t, expected)

		document, err := api.Download(t.Context(), "document-1")
		require.NoError(t, err)
		require.Equal(t, url.URL{Scheme: "https", Host: "example.com", Path: "/document.zip"}, document.GetURL())
	})

	t.Run("422", func(t *testing.T) {
		api := documentOp(t, newErrorResponse("Invalid document."), 422)

		document, err := api.Download(t.Context(), "invalid-document")
		require.Nil(t, document)
		require.Error(t, err)
		require.Equal(t, 422, saclient.StatusCodeOf(err))
		require.ErrorContains(t, err, "Invalid document")
	})
}
