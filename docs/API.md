# API

## Health

```bash
curl http://localhost:8080/api/health
```

## Config

```bash
curl http://localhost:8080/api/config
```

The config response includes `ui_default_lang` and `ui_languages` for clients that want to build their own UI around ProtocolScope.

## Events

```bash
curl http://localhost:8080/api/events
curl http://localhost:8080/api/stats
curl -X POST http://localhost:8080/api/clear
```

## Registers

Read full snapshot:

```bash
curl http://localhost:8080/api/registers
```

Read range:

```bash
curl 'http://localhost:8080/api/registers?type=holding&addr=100&qty=3'
```

Write through query parameters:

```bash
curl -X POST 'http://localhost:8080/api/registers?type=holding&addr=100&values=42,43,44'
```

Write through JSON body:

```bash
curl -X POST http://localhost:8080/api/registers \
  -H 'Content-Type: application/json' \
  -d '{"type":"holding","addr":100,"values":[42,43,44],"source":"api"}'
```

## HTTP sink

```bash
curl -X POST 'http://localhost:8080/sink/demo?status=202&reply=accepted' -d 'payload'
```

## HTTP outgoing client

```bash
curl -X POST http://localhost:8080/api/http/send \
  -H 'Content-Type: application/json' \
  -d '{"method":"POST","url":"http://127.0.0.1:8080/sink/out","body":"hello"}'
```

## Export

```bash
curl -OJ http://localhost:8080/api/export/json
curl -OJ http://localhost:8080/api/export/csv
```
