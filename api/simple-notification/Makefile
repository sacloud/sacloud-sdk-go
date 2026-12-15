#====================
AUTHOR         ?= The sacloud/simple-notification-api-go Authors
COPYRIGHT_YEAR ?= 2022-2026

BIN            ?= simple-notification-api-go 
GO_FILES       ?= $(shell find . -name '*.go')

SACLOUD_SDK_GO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/../..)
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/common.mk
include $(SACLOUD_SDK_GO_ROOT)/makefiles/go/single.mk
#====================

default: gen $(DEFAULT_GOALS)
tools: dev-tools

apis/v1/oas_schemas_gen.go: ogen-config.yaml openapi/openapi.yaml
	$(GO) tool ogen -clean -v -package v1 -target apis/v1 -config $(^)

.PHONY: gen ogen
gen: apis/v1/oas_schemas_gen.go
ogen: gen
