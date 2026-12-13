# ProtocolScope

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)](#)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](#)
[![Modbus](https://img.shields.io/badge/Modbus_TCP-mock%20%2F%20proxy-orange)](#)
[![gRPC](https://img.shields.io/badge/gRPC-optional%20binary%20server-244c5a)](#)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

**ProtocolScope** is a Docker-first protocol inspection, mock, and receiver service for development and QA environments.

It provides one shared **register memory** and many protocol entry points around it. Write a value through HTTP, MQTT, TCP, UDP, WebSocket, RPC, gRPC-like JSON, SOAP/XML, GraphQL-like JSON, or Modbus TCP, then read the same value back through another protocol. Every request, response, decoded operation, raw payload, HEX dump, and proxy call is visible in the Web UI.

- Main README: English.
- Russian README: [README.ru.md](README.ru.md).

## Features

### Register memory

- Shared banks: `holding`, `input`, `coil`, `discrete`.
- Read-after-write behavior across protocols.
- Optional persistent state through `STATE_FILE`.
- Manual register read/write from the Web UI.

### Multilingual UI

- Built-in language switcher in the header.
- Supported UI languages: English, Russian, German, Spanish, French, Portuguese, and Chinese.
- Language selection is saved in `localStorage`.
- You can force a language with `?lang=en`, `?lang=ru`, `?lang=de`, `?lang=es`, `?lang=fr`, `?lang=pt`, or `?lang=zh`.
- Default language can be set with `UI_DEFAULT_LANG`.

### Supported protocols and modes

| Protocol | Mode | Purpose |
|---|---|---|
| Modbus TCP | mock / proxy | Register simulation and traffic inspection |
| HTTP | receiver / API / client / proxy | Incoming webhooks, outgoing calls, upstream proxying |
| TCP | receiver / command server | Raw payload capture and `SET` / `GET` register commands |
| UDP | receiver / command server | Datagram capture and `SET` / `GET` register commands |
| MQTT | minimal broker / receiver | MQTT CONNECT/PUBLISH/SUBSCRIBE/PING capture and register topics |
| WebSocket | receiver / command server | Interactive `SET` / `GET` / `DUMP` commands |
| SSE | event stream | Real-time browser updates |
| JSON-RPC | HTTP JSON-RPC 2.0 | Register API over JSON-RPC |
| Go net/rpc | HTTP RPC | Register API for Go clients |
| gRPC-like JSON | HTTP JSON endpoint | gRPC-style method paths without binary gRPC dependency |
| Binary gRPC | optional build | Full gRPC server with reflection |
| SOAP/XML | receiver / command handler | XML payload capture and register commands |
| GraphQL-like | receiver / command handler | Simple JSON GraphQL-style commands |

## Quick start

```bash
docker compose up -d --build
```

Open the UI:

```text
http://localhost:8085
```

Open with a specific language:

```text
http://localhost:8085/?lang=ru
http://localhost:8085/?lang=en
```

Default ports:

| Port | Purpose |
|---:|---|
| `8080` | Web UI, HTTP API, HTTP receiver/proxy, JSON-RPC, gRPC-like JSON, SOAP/XML, GraphQL-like, WebSocket |
| `1502` | Modbus TCP mock/proxy |
| `9000` | Raw TCP receiver and register commands |
| `9100/udp` | UDP receiver and register commands |
| `1883` | Minimal MQTT broker/receiver |
| `7070` | Go `net/rpc` over HTTP |
| `50051` | Optional binary gRPC server, enabled by `docker-compose.grpc.yml` |

## Project structure

```text
.
├── main.go                 # application bootstrap and HTTP route registration
├── config.go               # environment configuration
├── events.go               # event store, stats, SSE subscribers
├── registers.go            # shared register memory and persistence
├── http_api.go             # health/config/events/register/export HTTP API
├── http_transport.go       # HTTP sink, outgoing client, reverse proxy
├── modbus.go               # Modbus TCP mock and proxy
├── tcp.go                  # raw TCP receiver and register commands
├── udp.go                  # UDP receiver and register commands
├── mqtt.go                 # minimal MQTT broker/receiver
├── websocket.go            # minimal WebSocket command endpoint
├── streaming.go            # Server-Sent Events
├── rpc_transport.go        # JSON-RPC, gRPC-like JSON, Go net/rpc
├── xml_graphql.go          # SOAP/XML and GraphQL-like handlers
├── grpc_stub.go            # default no-dependency gRPC stub
├── grpc_server.go          # optional binary gRPC build
├── ui.go                   # embedded Web UI
├── ui_i18n.go              # embedded UI translations
├── proto/protoscope.proto  # gRPC contract
├── docs/                   # API, deployment, protocol, i18n notes
└── examples/               # curl/grpcurl examples
```

## Register model

| Type | Description | Modbus mapping |
|---|---|---|
| `holding` | 16-bit read/write registers | FC `3`, `6`, `16` |
| `input` | 16-bit read registers, writable through API for simulation | FC `4` |
| `coil` | boolean read/write values | FC `1`, `5`, `15` |
| `discrete` | boolean read values, writable through API for simulation | FC `2` |

All protocols use the same memory. Example: write `holding[100] = 42` over MQTT and read it over Modbus FC `3`.

## HTTP API examples

Write one value:

```bash
curl -X POST 'http://localhost:8085/api/registers?type=holding&addr=100&value=42'
```

Write many values:

```bash
curl -X POST 'http://localhost:8085/api/registers?type=holding&addr=100&values=42,43,44'
```

Read values:

```bash
curl 'http://localhost:8085/api/registers?type=holding&addr=100&qty=3'
```

JSON write:

```bash
curl -X POST 'http://localhost:8085/api/registers' \
  -H 'Content-Type: application/json' \
  -d '{"type":"holding","addr":100,"values":[42,43,44],"source":"manual-test"}'
```

Snapshot:

```bash
curl 'http://localhost:8085/api/registers'
```

Health and config:

```bash
curl 'http://localhost:8085/api/health'
curl 'http://localhost:8085/api/config'
```

## Modbus TCP

Use any Modbus TCP client:

```text
host: localhost
port: 8899
unit id: 1
function: 3 / Read Holding Registers
address: 100
quantity: 1
```

Supported function codes:

| FC | Operation |
|---:|---|
| `1` | Read Coils |
| `2` | Read Discrete Inputs |
| `3` | Read Holding Registers |
| `4` | Read Input Registers |
| `5` | Write Single Coil |
| `6` | Write Single Register |
| `15` | Write Multiple Coils |
| `16` | Write Multiple Registers |

### Modbus proxy mode

```yaml
environment:
  MODBUS_UPSTREAM: "192.168.1.50:502"
```

Traffic flow:

```text
client/app -> ProtocolScope:1502 -> real Modbus device:502
```

## TCP and UDP commands

TCP:

```bash
printf 'SET holding 100 55\nGET holding 100 1\n' | nc localhost 9020
```

UDP:

```bash
printf 'SET holding 101 66' | nc -u -w1 localhost 9100
```

Commands:

```text
SET <holding|input|coil|discrete> <addr> <value...>
GET <holding|input|coil|discrete> <addr> [qty]
DUMP
HELP
```

Any other TCP/UDP payload is captured as raw data.

## HTTP receiver, outgoing client, and proxy

Capture incoming HTTP requests:

```bash
curl -X POST 'http://localhost:8085/sink/my-app?status=202&reply=accepted' \
  -H 'X-Debug: yes' \
  -d '{"payload":123}'
```

Send an outgoing HTTP request from ProtocolScope and capture request/response:

```bash
curl -X POST 'http://localhost:8085/api/http/send' \
  -H 'Content-Type: application/json' \
  -d '{"method":"POST","url":"http://127.0.0.1:8080/sink/outgoing","headers":{"Content-Type":"application/json"},"body":"{\"hello\":\"world\"}"}'
```

Proxy HTTP traffic:

```bash
curl -X POST 'http://localhost:8085/proxy/api/test?target=http://127.0.0.1:8080/sink/upstream' \
  -H 'Content-Type: application/json' \
  -d '{"x":1}'
```

Or set a default upstream:

```yaml
environment:
  HTTP_UPSTREAM: "http://192.168.1.50:8080"
```

## MQTT

ProtocolScope includes a minimal MQTT 3.x-compatible receiver for development tests. It handles `CONNECT`, `PUBLISH`, `SUBSCRIBE`, `PINGREQ`, and `DISCONNECT`.

Register topic format:

```text
protoscope/register/set/<type>/<addr>
protoscope/register/get/<type>/<addr>/<qty>
```

Example with `mosquitto_pub`:

```bash
mosquitto_pub -h localhost -p 1883 \
  -t 'protoscope/register/set/holding/100' \
  -m '123'
```

The topic and payload are logged in the Web UI. `set/write` topics also update the shared register memory.

## WebSocket

Endpoint:

```text
ws://localhost:8085/ws
```

Send the same commands as TCP:

```text
SET holding 100 42
GET holding 100 1
DUMP
HELP
```

## JSON-RPC

Endpoint: `POST /rpc`.

```bash
curl -X POST 'http://localhost:8085/rpc' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"register.set","params":{"type":"holding","addr":100,"value":77},"id":1}'
```

```bash
curl -X POST 'http://localhost:8085/rpc' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"register.get","params":{"type":"holding","addr":100,"qty":1},"id":2}'
```

## SOAP/XML

Endpoint: `POST /xml` or `POST /soap`.

```bash
curl -X POST 'http://localhost:8085/xml' \
  -H 'Content-Type: application/xml' \
  -d '<SetRegister type="holding" addr="100" value="99"/>'
```

```bash
curl -X POST 'http://localhost:8085/xml' \
  -H 'Content-Type: application/xml' \
  -d '<GetRegister type="holding" addr="100" qty="1"/>'
```

## GraphQL-like JSON

Endpoint: `POST /graphql`.

```bash
curl -X POST 'http://localhost:8085/graphql' \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { setRegister }","variables":{"type":"holding","addr":100,"value":88}}'
```

```bash
curl -X POST 'http://localhost:8085/graphql' \
  -H 'Content-Type: application/json' \
  -d '{"query":"query { getRegister }","variables":{"type":"holding","addr":100,"qty":1}}'
```

## gRPC-like JSON

Endpoint pattern:

```text
POST /grpc/protoscope.registers.v1.RegisterService/Set
POST /grpc/protoscope.registers.v1.RegisterService/Get
POST /grpc/protoscope.registers.v1.RegisterService/Snapshot
```

Example:

```bash
curl -X POST 'http://localhost:8085/grpc/protoscope.registers.v1.RegisterService/Set' \
  -H 'Content-Type: application/json' \
  -d '{"type":"holding","addr":100,"value":42}'
```

## Enable binary gRPC

The default build has no binary gRPC dependency. Full binary gRPC is available through the optional Docker override:

```bash
docker compose -f docker-compose.yml -f docker-compose.grpc.yml up -d --build
```

Test with `grpcurl`:

```bash
grpcurl -plaintext localhost:50051 list

grpcurl -plaintext \
  -d '{"type":"holding","addr":100,"value":42,"source":"grpcurl"}' \
  localhost:50051 protoscope.registers.v1.RegisterService/Set

grpcurl -plaintext \
  -d '{"type":"holding","addr":100,"qty":1}' \
  localhost:50051 protoscope.registers.v1.RegisterService/Get
```

## Configuration

| Environment variable | Default | Description |
|---|---:|---|
| `WEB_ADDR` | `:8080` | Web UI and HTTP API bind address |
| `MODBUS_ADDR` | `:1502` | Modbus TCP bind address |
| `TCP_SINK_ADDR` | `:9000` | Raw TCP bind address |
| `UDP_ADDR` | `:9100` | UDP bind address |
| `MQTT_ADDR` | `:1883` | Minimal MQTT receiver bind address |
| `RPC_ADDR` | `:7070` | Go `net/rpc` bind address |
| `GRPC_ADDR` | `:50051` | Optional binary gRPC bind address |
| `MODBUS_UPSTREAM` | empty | If set, Modbus traffic is proxied to this address |
| `HTTP_UPSTREAM` | empty | Default target for `/proxy/*` |
| `RING_SIZE` | `5000` | Number of events kept in memory |
| `STATE_FILE` | empty | Register state JSON file path |
| `UI_DEFAULT_LANG` | `en` | Default Web UI language: `en`, `ru`, `de`, `es`, `fr`, `pt`, `zh` |

## Testing

Run the default build and race-enabled tests with a current Go 1.26 patch release:

```bash
go mod verify
go vet ./...
go test -race ./...
go build ./...
```

The tests cover register boundaries, persisted coil state, and concurrent access. The binary gRPC build additionally requires protobuf code generation.

## Safety note

ProtocolScope is designed for local development and QA. The Compose files publish ports on the host loopback interface. The receivers and proxy endpoints do not authenticate clients, and event records can contain payloads. Use synthetic traffic in a trusted environment. A direct Go run uses the listen addresses in its configuration rather than the Compose port mappings.

## Roadmap

- Authentication and user sessions.
- SQLite/PostgreSQL event storage.
- Register maps from YAML/JSON.
- Scenario runner and scripted responses.
- Binary protocol plugin interface.
- OPC UA / IEC 60870-5-104 / BACnet adapters.
- Better MQTT subscription state and retained messages.
- OpenAPI spec and generated clients.

## License

MIT. See [LICENSE](LICENSE).
