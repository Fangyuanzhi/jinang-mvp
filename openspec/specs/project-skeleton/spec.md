# project-skeleton Specification

## Purpose
TBD - created by archiving change add-project-skeleton. Update Purpose after archive.
## Requirements
### Requirement: 后端健康检查

The system SHALL expose `/healthz` returning 200 and `{"status":"ok"}` for liveness.

#### Scenario: liveness probe

- GIVEN the server process is running
- WHEN a client GETs `/healthz`
- THEN the response status is 200
- AND the body is `{"status":"ok"}`

### Requirement: 统一响应包络

The system SHALL return all business responses in the envelope `{"code":int,"msg":string,"data":any}` with HTTP 200, except auth/rate-limit/server errors.

#### Scenario: business success

- GIVEN a handler succeeds
- WHEN it responds
- THEN `code` is 0 and `msg` is "ok"

#### Scenario: business failure

- GIVEN a handler detects a business error
- WHEN it responds
- THEN `code` is non-zero and `msg` describes the error

### Requirement: 请求追踪

The system SHALL attach a `X-Request-Id` to every response; if the request supplies one, reuse it.

#### Scenario: client supplied request id

- GIVEN a request with header `X-Request-Id: abc`
- WHEN the server responds
- THEN the response header `X-Request-Id` is `abc`

#### Scenario: missing request id

- GIVEN a request without `X-Request-Id`
- WHEN the server responds
- THEN a new UUID is generated and returned as `X-Request-Id`

