---
name: swagger-go-client-generator
description: Regenerate the generated oapi-codegen Go HTTP clients (`src/*_http_*/clients/oapi_client.gen.go`) from the host OpenAPI v3 specs in this repository. Use when a host API contract changes and one or more generated clients must be refreshed, or when adding a new generated-client adapter.
---

# Swagger Go Client Generator

Every generated-client HTTP adapter owns a `clients/generate_client.sh` next to its
`oapi_client.gen.go`. Regeneration is always: refresh the provider host's spec, then
run the consumer adapters' scripts, then regenerate mocks.

## Adapters and their provider hosts

| Adapter (clients/generate_client.sh) | Provider host spec |
|---|---|
| `src/gateway_http_runtime` | `src/runtime_host` |

## Workflow (from repo root)

1. If the provider's endpoints changed, regenerate its OpenAPI spec first:
   - `sh <provider-host>/docs/generate_docs.sh` (or `make swagger` for every host)
2. Regenerate every consumer client of that host:
   - `sh <adapter>/clients/generate_client.sh`
3. Regenerate the mocks (from the repo root):
   - `make mocks`
4. Build + run the adapter's unit tests.

## Generation Guarantees

- Keep `oapi-codegen` pinned to `v2.5.1` and `-generate types,client`.
- Keep output at `<adapter>/clients/oapi_client.gen.go`, package `clients`.
- Wrapper services depend on `clients.ClientWithResponsesInterface`; request bodies
  go through `json.Marshal` + the `...WithBodyWithResponse` variants (swag emits
  `oneOf` bodies that oapi-codegen turns into setterless unions).
- Each adapter's `clients/README.md` documents its exact refresh commands.

## New adapter

Copy `src/gateway_http_runtime/` as the template (clients/ mappings/ helpers/ services/ settings/
configurations/) and point SPEC_PATH at the provider host's `docs/swagger.v3.yaml`.
