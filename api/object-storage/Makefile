#
# Copyright 2022-2025 The sacloud/object-storage-api-go Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#

#====================
AUTHOR         ?= The sacloud/object-storage-api-go authors
COPYRIGHT_YEAR ?= 2022-2026
BIN            ?= object-storage-api-go
GO_FILES       ?= $(shell find . -name '*.go')

SACLOUD_SDK_GO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/../..)
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/common.mk
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/single.mk
#====================

default: gen $(DEFAULT_GOALS)
tools: dev-tools

error_response_types_gen.go: error.go apis/v2/oas_schemas_gen.go gen/list_of_errors.go
	$(GO) generate $(<)

apis/v2/oas_schemas_gen.go: ogen-config.yaml openapi/openapi.json
	$(GO) tool ogen -clean -v -package v1 -target apis/v2 -config $(^)

.PHONY: gen
gen: error_response_types_gen.go
