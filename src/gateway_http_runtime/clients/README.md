# gateway_http_runtime clients

`oapi_client.gen.go` is the generated HTTP client the gateway uses to reach
`runtime_host`. It is produced by `oapi-codegen` (pinned `v2.5.1`,
`-generate types,client`) from `src/runtime_host/docs/swagger.v3.yaml`.

Do not edit it by hand. To refresh it after the runtime API changes:

```sh
sh src/runtime_host/docs/generate_docs.sh
sh src/gateway_http_runtime/clients/generate_client.sh
```

`../mappings` turns the generated wire shapes into the gateway's responses, and
`../services` implements the gateway's ports on top of the client.
