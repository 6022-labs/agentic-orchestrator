---
name: swagger-host-docs-generator
description: Generate and refresh Swagger/OpenAPI documentation for Go host services that expose a docs generation script. Use when asked to regenerate host API docs, produce swagger.v3 files, or update docs artifacts under *_host/docs.
---

# Swagger Host Docs Generator

Generate host Swagger/OpenAPI documentation by running each host's local `docs/generate_docs.sh` script.

## Workflow

1. Identify target hosts:
   - Use all discovered hosts by default.
   - Or restrict to specific hosts (example: `gateway_host`).
2. From the repository root, run `make swagger`, or `sh src/<host>/docs/generate_docs.sh` for one host.
3. Verify generated artifacts in each host `docs/` directory:
   - `docs.go`
   - `swagger.json`
   - `swagger.yaml`
   - `swagger.v3.json`
   - `swagger.v3.yaml`
4. Review and commit changed docs artifacts.

## Notes

- Keep generation host-local by calling each host's `docs/generate_docs.sh` instead of hand-written `swag` commands.
- Use `references/generation-checklist.md` for verification and troubleshooting.
