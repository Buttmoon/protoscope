# Changelog

## Unreleased

### Added

- Logical file split by transport and domain area.
- UDP receiver and command server.
- Minimal MQTT broker/receiver with register topics.
- WebSocket command endpoint.
- SOAP/XML command endpoint.
- GraphQL-like JSON command endpoint.
- UI tips, protocol cards, protocol filters, and examples panel.
- Optional binary gRPC server behind the `grpc` build tag.
- `Dockerfile.grpc` and `docker-compose.grpc.yml`.
- gRPC reflection support for `grpcurl`.
- `STATE_FILE` register persistence.
- `/api/health` and `/api/config` endpoints.
- GitHub-ready English README and Russian README.
- API, deployment, protocol, and `docs/I18N.md` docs.
- Makefile and example scripts.

- Multilingual Web UI with runtime language switcher.
- UI translations for English, Russian, German, Spanish, French, Portuguese, and Chinese.
- `UI_DEFAULT_LANG` environment variable and `/api/config` language metadata.

### Changed

- README and docs were rewritten to be repository-ready without generated copy markers.
- Default build remains dependency-light and keeps gRPC disabled unless explicitly enabled.
- Docker image now supports `/data` volume for persisted register state.
