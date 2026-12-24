# Changelog

## [v0.11.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.10.0...v0.11.0) - 2026-12-24

### 🚀 New Features
- api/apigw: openapi.json version 2.2.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/383
- bump github.com/ogen-go/ogen to 1.27.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/397
- api/monitoring-suite: NotificationTargetCreateParams.URL is *string by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/399
- Add Database Suite MySQL API by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/408
- Add Networking Suite SEG API by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/409
### ✨ Ordinary Updates
- [chore] delete unused files by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/402
- [chore] add `mise.toml` to lock tools by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/404
- [chore] fix: run managed tools through mise by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/407
### 📦 Dependency Updates
- ci: bump github/codeql-action/upload-sarif from 4.39.5 to 4.39.6 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/403
- ci: bump github/codeql-action/upload-sarif from 4.39.6 to 4.39.7 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/410
- go: bump github.com/hashicorp/hc-install from 0.10.0 to 0.10.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/382
- go: bump github.com/sacloud/sacloud-sdk-go from 0.9.0 to 0.10.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/411
- go: bump golang.org/x/crypto from 0.60.0 to 0.62.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/412

## [v0.10.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.9.1...v0.10.0) - 2026-12-15

### 🚀 New Features
- api/simple-ai: Add Simple AI APIs support by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/396
### ✨ Ordinary Updates
- golangci-lint version 2.16.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/387
- go.mod: toolchain go1.27.5 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/390
- more tests by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/377
- エラーハンドリング統一機構 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/372
- api/apprun: [chore] fix test by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/393
### 📦 Dependency Updates
- go: bump github.com/sacloud/sacloud-sdk-go from 0.8.0 to 0.9.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/386
- go: bump golang.org/x/crypto from 0.59.0 to 0.60.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/395
- go: bump the otel group across 1 directory with 7 updates by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/400

## [v0.9.1](https://github.com/sacloud/sacloud-sdk-go/compare/v0.9.0...v0.9.1) - 2026-12-10

### ✨ Ordinary Updates
- common/saclient:  ClientAPI.GetAuth() by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/378
### 📦 Dependency Updates
- go: bump github.com/golang-jwt/jwt/v5 from 5.3.1 to 5.4.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/381
- ci: bump github/codeql-action/upload-sarif from 4.39.3 to 4.39.5 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/374

## [v0.9.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.8.0...v0.9.0) - 2026-12-03

### 🚀 New Features
- api/networking_suite: Update OpenAPI spec to v1.0.0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/371
### ✨ Ordinary Updates
- Add Security Control to OpenAPI drift check by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/368
- api/iaas/trace/otel を CI の lint/test/vulncheck 対象に追加し lint エラーを解消 by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/366
- Add IaaS client constructor with endpoint configuration by @yamamoto-febc in https://github.com/sacloud/sacloud-sdk-go/pull/370
- api/object-storage: relax account's code field validation by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/376
### 📦 Dependency Updates
- go: bump github.com/sacloud/sacloud-sdk-go from 0.7.0 to 0.8.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/375

## [v0.8.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.7.1...v0.8.0) - 2026-11-25

### 🚀 New Features
- api/security-control: openapi.json version 1.0.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/362
- api/object-storage: openapi.json 1.7.1 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/350
- api/service-endpoint-gateway openapi.json version 1.2.2 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/357
### ✨ Ordinary Updates
- api/addon: ResourceGroupResource has "url" by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/358
- go.mod: toolchain go1.27.4 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/356
- */openapi.json: mark patched files as such by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/360
### 📦 Dependency Updates
- go: bump github.com/ogen-go/ogen from 1.24.0 to 1.25.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/361
- go: bump golang.org/x/crypto from 0.58.0 to 0.59.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/354
- ci: bump actions/setup-go from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/363
- go: bump github.com/sacloud/sacloud-sdk-go from 0.6.0 to 0.7.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/364

## [v0.7.1](https://github.com/sacloud/sacloud-sdk-go/compare/v0.7.0...v0.7.1) - 2026-11-19

### ✨ Ordinary Updates
- tools/openapi-drift: exclude `application/x-www-form-urlencoded` etc. by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/352
- api/simple-notification: allow nil for `Tags` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/355

## [v0.7.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.6.0...v0.7.0) - 2026-11-17

### 🚀 New Features
- api/addon: openapi.json 1.2.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/342
- apprun-dedicated: return summary types from List by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/344
### ✨ Ordinary Updates
- internal/services: get rid of xstrings by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/316
- Add Networking Suite interface connection ID by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/328
- api/apigw: better failure message by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/336
- api/apprun-dedicated: fix type mismatch by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/335
- api/*: don't ignore unknown errors by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/339
- SortKey の unmarshal json を実装する by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/349
- common/saclient: in-process token cache by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/333
- fix: database update でマスク済みパスワードを送らない by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/325
- client ca cert support by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/347
### 📦 Dependency Updates
- go: bump github.com/go-playground/validator/v10 from 10.30.5 to 10.30.6 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/330
- go: bump github.com/hashicorp/terraform-exec from 0.25.3 to 0.26.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/331
- ci: bump Songmu/tagpr from 1.21.3 to 1.22.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/338
- ci: bump github/codeql-action/upload-sarif from 4.39.1 to 4.39.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/341
- go: bump github.com/sacloud/sacloud-sdk-go from 0.5.0 to 0.6.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/351
- go: bump github.com/gofrs/flock from 0.13.1 to 0.13.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/346

## [v0.6.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.5.0...v0.6.0) - 2026-11-09

### 🚀 New Features
- kms/secretmanager/cloudhsm openapi.json 1.3.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/329
### ✨ Ordinary Updates
- Fix database Backupv2 weekday validation by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/321
- fix: database 更新時の DatabaseType を正規化する by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/322
### 📦 Dependency Updates
- go: bump github.com/sacloud/sacloud-sdk-go from 0.4.0 to 0.5.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/332

## [v0.5.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.4.0...v0.5.0) - 2026-10-30

### 🚀 New Features
- feat(simple-notification): 公式OpenAPI定義に追従する by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/294
- api/apprun-dedicated: openapi.json 1.4.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/295
- Update NoSQL API client by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/306
- eventbus: Update OpenAPI spec to v1.1.0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/315
- monitoring-suite: Update OpenAPI spec to v1.3.0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/313
- workflows: Update OpenAPI spec to v1.1.0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/317
### ✨ Ordinary Updates
- fix(openapi-drift): 差分検出時も成功終了する by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/293
- common/packages: add `into.OptNonnilArray` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/297
- saclient: Use default value when rate limit value is 0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/298
- fix(saclient): errorトレースモードでリクエストが失敗した際にpanicしない by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/305
- gzip_expander: Need to close source body by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/307
- common/saclient: refactor hoist out `optionSome` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/308
- openapi-drift: use other mark for same versiion but local diff case. by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/314
- go.mod: toolchain go1.27.3 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/301
- common/saclient: allow group-readable private key files by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/311
### 📦 Dependency Updates
- go: bump golang.org/x/crypto from 0.57.0 to 0.58.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/292
- ci: bump Songmu/tagpr from 1.21.2 to 1.21.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/303
- ci: bump github/codeql-action/upload-sarif from 4.38.3 to 4.39.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/312
- go: bump github.com/sacloud/sacloud-sdk-go from 0.3.0 to 0.4.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/309
- go: bump github.com/minio/minio-go/v7 from 7.3.0 to 7.4.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/299

## [v0.4.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.3.1...v0.4.0) - 2026-10-19

### 🚀 New Features
- Support Profile v1 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/228
### ✨ Ordinary Updates
- golang 1.27.2 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/286
- .github/release.yml: reorder sections by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/285
- api/kms: avoid explicit `{Tags: null}` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/290
- OpenAPIポータルとの差分検出スクリプトと定期チェックを追加 by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/291
### 📦 Dependency Updates
- ci: bump Songmu/tagpr from 1.21.1 to 1.21.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/287
- ci: bump github/codeql-action/upload-sarif from 4.38.2 to 4.38.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/289

## [v0.3.1](https://github.com/sacloud/sacloud-sdk-go/compare/v0.3.0...v0.3.1) - 2026-10-13

### 📦 Dependency Updates
- go: bump github.com/sacloud/sacloud-sdk-go from 0.2.0 to 0.3.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/280
- ci: bump github/codeql-action/upload-sarif from 4.38.1 to 4.38.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/277
- ci: bump Songmu/tagpr from 1.20.3 to 1.21.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/278
- go: bump github.com/hashicorp/hc-install from 0.9.5 to 0.10.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/284
- go: bump the otel group across 2 directories with 7 updates by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/283
### Other Changes
- common/saclient: reduce IdleConnTimeout by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/282

## [v0.3.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.2.0...v0.3.0) - 2026-09-30

### 🚀 New Features
- api/simplemq: update OpenAPI definitions by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/264
- iam: openapi.json 2.1.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/263
- kms/secretmanager/cloudhsm: openapi.json 1.2.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/261
### 📦 Dependency Updates
- go: bump google.golang.org/grpc from 1.83.1 to 1.83.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/255
- go: bump google.golang.org/grpc from 1.83.1 to 1.83.2 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/254
- go: bump github.com/sacloud/sacloud-sdk-go from 0.1.0 to 0.2.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/268
- go: bump github.com/gofrs/flock from 0.13.0 to 0.13.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/253
- ci: bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/257
- go: bump the otel group across 2 directories with 7 updates by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/252
- go: bump golang.org/x/crypto from 0.55.0 to 0.57.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/266
- ci: bump github/codeql-action/upload-sarif from 4.37.9 to 4.38.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/271
- go: bump github.com/go-playground/validator/v10 from 10.30.3 to 10.30.5 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/273
### Other Changes
- seg: Update OpenAPI to support SimpleAI by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/258
- [chore] refactor hoist out utility functions by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/260
- apis/apprun-dedicated: fix add missing cast by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/269
- service/iaas: skip fqdn validation by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/275

## [v0.2.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.1.0...v0.2.0) - 2026-09-07

### 🚀 New Features
- toolchain go1.27.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/234
### 📦 Dependency Updates
- go: bump github.com/stretchr/testify from 1.11.1 to 1.12.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/227
- go: bump github.com/stretchr/testify from 1.11.1 to 1.12.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/226
- go: bump golang.org/x/crypto from 0.54.0 to 0.55.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/231
- go: bump github.com/sacloud/sacloud-sdk-go from 0.0.1 to 0.1.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/245
- go: bump google.golang.org/grpc from 1.83.0 to 1.83.1 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/250
- ci: bump github/codeql-action/upload-sarif from 4.37.6 to 4.37.9 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/251
- go: bump github.com/minio/minio-go/v7 from 7.2.1 to 7.3.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/236
- ci: bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/248
- go: bump github.com/ogen-go/ogen from 1.23.0 to 1.24.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/230
- go: bump github.com/hashicorp/terraform-exec from 0.25.2 to 0.25.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/243
- go: bump github.com/jlaffaye/ftp from 0.2.2 to 0.2.4 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/244
### Other Changes
- common/saclient: allow 1 min time window by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/233
- apprun: Update OpenAPI to v1.5.0 by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/238
- common/saclient: add `WithAPIRequestRateLimit` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/240
- Add Networking Suite API by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/241
- chore: standardize includes/go/common.mk and includes/go/single.mk across all modules by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/246
- chore: centralize Makefile recipes by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/247
- fix: avoid sharing partially built fake servers by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/249

## [v0.1.0](https://github.com/sacloud/sacloud-sdk-go/compare/v0.0.1...v0.1.0) - 2026-08-20

### 🚀 New Features
- feat: re-generate V1 codes using ogen v1.23.0 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/215
### 📦 Dependency Updates
- ci: bump golangci/golangci-lint-action from 9.2.1 to 9.3.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/189
- ci: bump sacloud/textlint-action from 0.1.0 to 0.1.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/200
- ci: bump dorny/paths-filter from 4.0.1 to 4.0.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/199
- ci: bump github/codeql-action/upload-sarif from 4.36.0 to 4.37.5 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/204
- go: bump go.opentelemetry.io/contrib/instrumentation/net/http/httptrace/otelhttptrace from 0.68.0 to 0.69.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/197
- go: bump go.opentelemetry.io/otel/exporters/stdout/stdouttrace from 1.43.0 to 1.44.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/195
- go: bump github.com/ogen-go/ogen from 1.20.3 to 1.23.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/192
- go: bump github.com/jlaffaye/ftp from 0.2.0 to 0.2.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/207
- go: bump github.com/go-playground/validator/v10 from 10.30.2 to 10.30.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/208
- go: bump github.com/go-faster/errors from 0.7.1 to 0.8.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/209
- ci: bump github/codeql-action/upload-sarif from 4.37.5 to 4.37.6 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/214
- ci: bump dorny/paths-filter from 4.0.2 to 4.0.3 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/219
- go: bump the otel group across 2 directories with 7 updates by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/225
### Other Changes
- [doc] repository no longer under transition by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/186
- add: expose DefaultZone via EndpointConfig() by @yamamoto-febc in https://github.com/sacloud/sacloud-sdk-go/pull/201
- [CI] get rid of `lint-def` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/202
- toolchain go1.26.5 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/188
- [chore] delete unnecessary replace by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/203
- [CI] speed up by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/205
- [chore] delete unnecessary scripts by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/206
- Fix fake ProxyLB certificate mapping by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/216
- api/iaas/trace/otel: use sacloud-sdk-go v0.0.1 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/217
- fix: prevent fake database parameter panic without Conf by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/218
- iaas: add Ubuntu 26.04 to ostype by @yamamoto-febc in https://github.com/sacloud/sacloud-sdk-go/pull/220
- `README.md` fix after transition by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/223
- api/eventbus: fix Provider.Class filter query injection by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/222
- [CI] dependabot groups for otel updates by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/221
- chore: categorize GitHub auto-generated release notes by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/224
- s/スイッチ\+ルータ/ルータ+スイッチ/g by @tokuhirom in https://github.com/sacloud/sacloud-sdk-go/pull/229

## [v0.0.1](https://github.com/sacloud/sacloud-sdk-go/compare/v0.0.0...v0.0.1) - 2026-08-03

- feat: initial implementation by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/1
- feat: .github/copilot-instructions.md by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/2
- feat: .github/dependabot.yml by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/3
- feat: .github/workflows/tests.yaml by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/38
- [CI] fix CI failures by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/66
- pull upstream @ 2026/04/27 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/67
- initial implementation of `package sacloud` by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/68
- internal/go-http: merge `go.mod` into toplevel by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/69
- internal/packages: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/73
- internal/packages/e2e: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/115
- internal/services: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/116
- internal/api-client: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/122
- internal/saclient: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/123
- common/saclient: added by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/125
- api/dedicated-storage: merge go.mod into root go.mod  by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/124
- [CI][chore] dependabot target sync by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/127
- api/simple-notification: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/128
- api/apprun-dedicated: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/129
- api/iam: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/130
- api/iaas: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/131
- api/service-endpoint-gateway: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/132
- api/apprun: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/133
- api/simplemq: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/134
- api/workflows: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/135
- api/security-control: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/136
- api/secretmanager: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/137
- api/object-storage: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/138
- api/monitoring-suite: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/139
- api/eventbus: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/140
- api/cloudhsm: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/141
- api/addon: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/142
- api/nosql: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/143
- api/kms: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/144
- api/apigw: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/154
- api/webaccel: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/155
- service/iaas: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/156
- service/webaccel: merge go.mod into root go.mod by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/157
- pull upstream @ 2026/05/25 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/158
- CI: GitHub Actions update by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/159
- pull upstream @ 2026/05/27 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/160
- CI: give up lint-go at push by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/162
- CI: minimal permission by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/161
- toolchain: go1.26.3 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/168
- common/packages: added by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/166
- Add srn module for SRN support by @repeatedly in https://github.com/sacloud/sacloud-sdk-go/pull/179
- pull upstream @ 2026/08/03 by @shyouhei in https://github.com/sacloud/sacloud-sdk-go/pull/183
- ci: bump actions/setup-go from 6.3.0 to 7.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/40
- go: bump golang.org/x/crypto from 0.51.0 to 0.54.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/167
- ci: bump Songmu/tagpr from 1.18.3 to 1.20.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/174
- go: bump github.com/minio/minio-go/v7 from 7.0.98 to 7.2.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/170
- go: bump go.opentelemetry.io/otel/sdk from 1.43.0 to 1.44.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/169
- go: bump go.opentelemetry.io/otel/sdk from 1.43.0 to 1.44.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/172
- ci: bump actions/checkout from 6.0.2 to 7.0.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/176
- ci: bump golang/govulncheck-action from 31f7c5463448f83528bd771c2d978d940080c9fd to 032d45514ae346b1db93c04b0c90b841c370344f by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/178
- feat: add WithoutProfile option to disable profile loading by @yamamoto-febc in https://github.com/sacloud/sacloud-sdk-go/pull/184
- go: bump google.golang.org/grpc from 1.79.3 to 1.82.1 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/182
- go: bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc from 1.19.0 to 1.44.0 in /api/iaas/trace/otel by @dependabot[bot] in https://github.com/sacloud/sacloud-sdk-go/pull/173

## [v0.0.0](https://github.com/sacloud/sacloud-sdk-go/commits/v0.0.0) - 2026-04-16
