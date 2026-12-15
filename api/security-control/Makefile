#====================
AUTHOR         ?= The sacloud/security-control-api-go Authors
COPYRIGHT_YEAR ?= 2026

BIN            ?= security-control-api-go
GO_FILES       ?= $(shell find . -name '*.go')

SACLOUD_SDK_GO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/../..)
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/common.mk
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/single.mk
#====================

default: gen $(DEFAULT_GOALS)
tools: dev-tools

error_types_gen.go: error.go apis/v1/oas_schemas_gen.go gen/list_of_errors.go
	$(GO) generate $(<)

apis/v1/oas_schemas_gen.go: ogen-config.yaml openapi/openapi.json
	$(GO) tool ogen -clean -v -package v1 -target apis/v1 -config $(^)

.PHONY: gen
gen: error_types_gen.go
