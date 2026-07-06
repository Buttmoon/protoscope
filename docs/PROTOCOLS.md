# Protocols

ProtocolScope uses one shared register memory and exposes it through several transport adapters.

## Register command format

Most text-based transports support:

```text
SET <holding|input|coil|discrete> <addr> <value...>
GET <holding|input|coil|discrete> <addr> [qty]
DUMP
HELP
```

## Protocol coverage

| Protocol | Endpoint / port | Notes |
|---|---|---|
| Modbus TCP | `:1502` | Mock/proxy, FC 1/2/3/4/5/6/15/16 |
| HTTP API | `:8080/api/registers` | JSON and query-string register operations |
| HTTP sink | `:8080/sink/*` | Captures incoming HTTP calls |
| HTTP client | `:8080/api/http/send` | Sends an outgoing request and stores request/response |
| HTTP proxy | `:8080/proxy/*` | Reverse proxy with request/response capture |
| TCP | `:9000` | Raw capture and register commands |
| UDP | `:9100/udp` | Raw datagram capture and register commands |
| MQTT | `:1883` | Minimal broker/receiver for CONNECT/PUBLISH/SUBSCRIBE/PING |
| WebSocket | `:8080/ws` | Text commands over WebSocket |
| SSE | `:8080/events` | Event stream for Web UI |
| JSON-RPC | `:8080/rpc` | `register.set`, `register.get`, `register.snapshot` |
| Go net/rpc | `:7070/_goRPC_` | `Registers.Set`, `Registers.Get`, `Registers.Snapshot` |
| gRPC-like JSON | `:8080/grpc/...` | gRPC-style HTTP JSON method paths |
| binary gRPC | `:50051` | Optional Docker override |
| SOAP/XML | `:8080/xml`, `:8080/soap` | `<SetRegister/>`, `<GetRegister/>` |
| GraphQL-like | `:8080/graphql` | Simple `setRegister`, `getRegister`, `snapshot` operations |

## MQTT topics

```text
protoscope/register/set/<type>/<addr>
protoscope/register/get/<type>/<addr>/<qty>
```

Payload for `set` is a single value or comma-separated values, for example `42` or `42,43,44`.

## XML commands

```xml
<SetRegister type="holding" addr="100" value="42"/>
<GetRegister type="holding" addr="100" qty="1"/>
```

SOAP envelope bodies are also accepted when the command is inside `<Body>`.
