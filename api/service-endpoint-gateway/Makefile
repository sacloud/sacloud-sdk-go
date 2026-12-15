#====================
AUTHOR         ?= The sacloud/service-endpoint-gateway-api-go Authors
COPYRIGHT_YEAR ?= 2026-

BIN            ?= service-endpoint-gateway-api-go 
GO_FILES       ?= $(shell find . -name '*.go')

SACLOUD_SDK_GO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/../..)
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/common.mk
#====================

default: gen $(DEFAULT_GOALS)
tools: dev-tools

apis/v1/oas_schemas_gen.go: ogen-config.yaml openapi/openapi.json
	$(GO) tool ogen -clean -v -package v1 -target apis/v1 -config $(^)

.PHONY: gen
gen: apis/v1/oas_schemas_gen.go
