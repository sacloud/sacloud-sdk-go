// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg_test

import (
	"testing"

	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	assert := require.New(t)

	var theClient saclient.Client
	actual, err := seg.NewClient(&theClient)
	assert.NoError(err)
	assert.NotNil(actual)
}
