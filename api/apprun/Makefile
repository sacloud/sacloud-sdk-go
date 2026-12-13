#====================
AUTHOR         ?= The sacloud/apprun-api-go authors
COPYRIGHT_YEAR ?= 2021-2024

BIN            ?= dist/sacloud-apprun-fake-server
GO_ENTRY_FILE  ?= cmd/sacloud-apprun-fake-server/*.go
BUILD_LDFLAGS  ?=

SACLOUD_SDK_GO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/../..)
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/common.mk
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/single.mk
#====================

default: gen $(DEFAULT_GOALS)
tools: dev-tools

error_types_gen.go: error.go apis/v1/oas_schemas_gen.go gen/list_of_errors.go
	$(GO) generate $(<)

apis/v1/oas_schemas_gen.go: ogen-config.yaml openapi/openapi.yaml
	$(GO) tool ogen -v -package v1 -target apis/v1 -config $(^)

.PHONY: gen
gen: error_types_gen.go
