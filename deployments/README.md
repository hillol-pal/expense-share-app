# Deployments

## Current

- `docker-compose.yml` at repo root: **api** + **postgres**

## Planned

| Service | Phase | Notes |
|---------|-------|-------|
| Keycloak | P3 | OIDC issuer; JWT validation in `internal/adapter/auth` |
| ADK agent worker | P4 | Calls core REST API; no direct DB access |
| migrate job | P2 | Replace initdb SQL with versioned migrate |

Keep deployment manifests here as the system grows (k8s, Terraform, etc.).
