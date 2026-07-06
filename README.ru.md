# ProtocolScope

**ProtocolScope** — Docker-first сервис для разработки и тестирования интеграций по разным протоколам.

Он даёт одну общую **память регистров** и много способов читать/писать значения: **Modbus TCP**, **HTTP**, **TCP**, **UDP**, **MQTT**, **WebSocket**, **JSON-RPC**, **Go net/rpc**, **gRPC-like JSON**, **SOAP/XML**, **GraphQL-like JSON** и опциональный полноценный binary **gRPC**. Все запросы, ответы, decoded-операции, raw payload и HEX отображаются в Web UI.

Основной README на английском: [README.md](README.md).

## Что умеет

- Общая память регистров: `holding`, `input`, `coil`, `discrete`.
- Запись через один протокол и чтение через другой.
- Modbus TCP mock/server с FC `1`, `2`, `3`, `4`, `5`, `6`, `15`, `16`.
- Modbus TCP proxy mode для просмотра трафика между приложением и реальным устройством.
- HTTP receiver: `/sink/*`.
- HTTP client и proxy для контроля исходящих запросов и upstream-ответов.
- Raw TCP и UDP receiver с командами `SET`, `GET`, `DUMP`, `HELP`.
- Минимальный MQTT broker/receiver.
- WebSocket endpoint для интерактивных команд.
- JSON-RPC, Go net/rpc, gRPC-like JSON.
- SOAP/XML и GraphQL-like JSON handlers.
- Real-time UI через SSE.
- Экспорт событий в JSON/CSV.
- Сохранение регистров через `STATE_FILE`.

## Мультиязычный UI

- Переключатель языка в верхней панели.
- Поддерживаемые языки UI: английский, русский, немецкий, испанский, французский, португальский и китайский.
- Выбор языка сохраняется в `localStorage`.
- Язык можно принудительно задать через `?lang=en`, `?lang=ru`, `?lang=de`, `?lang=es`, `?lang=fr`, `?lang=pt`, `?lang=zh`.
- Язык по умолчанию задаётся переменной `UI_DEFAULT_LANG`.

## Быстрый запуск

```bash
docker compose up -d --build
```

Открыть UI:

```text
http://localhost:8080
```

Открыть сразу на нужном языке:

```text
http://localhost:8080/?lang=ru
http://localhost:8080/?lang=en
```

Порты по умолчанию:

| Порт | Назначение |
|---:|---|
| `8080` | Web UI, HTTP API, HTTP receiver/proxy, JSON-RPC, gRPC-like JSON, SOAP/XML, GraphQL-like, WebSocket |
| `1502` | Modbus TCP mock/proxy |
| `9000` | Raw TCP receiver и команды регистров |
| `9100/udp` | UDP receiver и команды регистров |
| `1883` | MQTT broker/receiver |
| `7070` | Go `net/rpc` over HTTP |
| `50051` | Опциональный binary gRPC |

## Структура проекта

```text
.
├── main.go                 # запуск приложения и регистрация маршрутов
├── config.go               # конфигурация через env
├── events.go               # журнал событий, статистика, SSE subscribers
├── registers.go            # общая память регистров и сохранение состояния
├── http_api.go             # health/config/events/register/export HTTP API
├── http_transport.go       # HTTP sink, outgoing client, reverse proxy
├── modbus.go               # Modbus TCP mock и proxy
├── tcp.go                  # Raw TCP receiver и команды
├── udp.go                  # UDP receiver и команды
├── mqtt.go                 # минимальный MQTT broker/receiver
├── websocket.go            # WebSocket endpoint
├── streaming.go            # Server-Sent Events
├── rpc_transport.go        # JSON-RPC, gRPC-like JSON, Go net/rpc
├── xml_graphql.go          # SOAP/XML и GraphQL-like handlers
├── grpc_stub.go            # stub без внешних зависимостей
├── grpc_server.go          # optional binary gRPC build
├── ui.go                   # встроенный Web UI
├── ui_i18n.go              # переводы встроенного UI
├── proto/protoscope.proto  # gRPC contract
├── docs/                   # документация, протоколы и i18n
└── examples/               # примеры запросов
```

## Модель регистров

| Тип | Описание | Modbus |
|---|---|---|
| `holding` | 16-bit read/write registers | FC `3`, `6`, `16` |
| `input` | 16-bit read registers, но можно писать через API для симуляции | FC `4` |
| `coil` | boolean read/write values | FC `1`, `5`, `15` |
| `discrete` | boolean read values, но можно писать через API для симуляции | FC `2` |

Пример: записал `holding[100] = 42` через HTTP, потом прочитал через Modbus FC `3`.

## HTTP API

Записать одно значение:

```bash
curl -X POST 'http://localhost:8080/api/registers?type=holding&addr=100&value=42'
```

Записать несколько значений:

```bash
curl -X POST 'http://localhost:8080/api/registers?type=holding&addr=100&values=42,43,44'
```

Прочитать:

```bash
curl 'http://localhost:8080/api/registers?type=holding&addr=100&qty=3'
```

Snapshot:

```bash
curl 'http://localhost:8080/api/registers'
```

## Modbus TCP

Подключение любым Modbus TCP client:

```text
host: localhost
port: 1502
unit id: 1
function: 3 / Read Holding Registers
address: 100
quantity: 1
```

Proxy mode:

```yaml
environment:
  MODBUS_UPSTREAM: "192.168.1.50:502"
```

Схема:

```text
client/app -> ProtocolScope:1502 -> real Modbus device:502
```

## TCP / UDP

TCP:

```bash
printf 'SET holding 100 55\nGET holding 100 1\n' | nc localhost 9000
```

UDP:

```bash
printf 'SET holding 101 66' | nc -u -w1 localhost 9100
```

Команды:

```text
SET <holding|input|coil|discrete> <addr> <value...>
GET <holding|input|coil|discrete> <addr> [qty]
DUMP
HELP
```

## HTTP receiver / client / proxy

Входящий HTTP-запрос:

```bash
curl -X POST 'http://localhost:8080/sink/my-app?status=202&reply=accepted' \
  -H 'X-Debug: yes' \
  -d '{"payload":123}'
```

Исходящий HTTP-запрос из ProtocolScope:

```bash
curl -X POST 'http://localhost:8080/api/http/send' \
  -H 'Content-Type: application/json' \
  -d '{"method":"POST","url":"http://127.0.0.1:8080/sink/outgoing","headers":{"Content-Type":"application/json"},"body":"{\"hello\":\"world\"}"}'
```

HTTP proxy:

```bash
curl -X POST 'http://localhost:8080/proxy/api/test?target=http://127.0.0.1:8080/sink/upstream' \
  -H 'Content-Type: application/json' \
  -d '{"x":1}'
```

## MQTT

Topic для записи:

```text
protoscope/register/set/<type>/<addr>
```

Пример:

```bash
mosquitto_pub -h localhost -p 1883 \
  -t 'protoscope/register/set/holding/100' \
  -m '123'
```

Topic для чтения:

```text
protoscope/register/get/<type>/<addr>/<qty>
```

## WebSocket

Endpoint:

```text
ws://localhost:8080/ws
```

Команды такие же, как TCP:

```text
SET holding 100 42
GET holding 100 1
DUMP
HELP
```

## JSON-RPC

```bash
curl -X POST 'http://localhost:8080/rpc' \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"register.set","params":{"type":"holding","addr":100,"value":77},"id":1}'
```

## SOAP/XML

```bash
curl -X POST 'http://localhost:8080/xml' \
  -H 'Content-Type: application/xml' \
  -d '<SetRegister type="holding" addr="100" value="99"/>'
```

## GraphQL-like JSON

```bash
curl -X POST 'http://localhost:8080/graphql' \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { setRegister }","variables":{"type":"holding","addr":100,"value":88}}'
```

## Binary gRPC

Обычная сборка не тянет binary gRPC. Для включения:

```bash
docker compose -f docker-compose.yml -f docker-compose.grpc.yml up -d --build
```

Проверка:

```bash
grpcurl -plaintext localhost:50051 list

grpcurl -plaintext \
  -d '{"type":"holding","addr":100,"value":42,"source":"grpcurl"}' \
  localhost:50051 protoscope.registers.v1.RegisterService/Set
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---:|---|
| `WEB_ADDR` | `:8080` | Web UI и HTTP API |
| `MODBUS_ADDR` | `:1502` | Modbus TCP |
| `TCP_SINK_ADDR` | `:9000` | TCP receiver |
| `UDP_ADDR` | `:9100` | UDP receiver |
| `MQTT_ADDR` | `:1883` | MQTT receiver |
| `RPC_ADDR` | `:7070` | Go net/rpc |
| `GRPC_ADDR` | `:50051` | optional binary gRPC |
| `MODBUS_UPSTREAM` | empty | upstream для Modbus proxy |
| `HTTP_UPSTREAM` | empty | upstream для `/proxy/*` |
| `RING_SIZE` | `5000` | сколько событий держать в памяти |
| `STATE_FILE` | empty | файл состояния регистров |
| `UI_DEFAULT_LANG` | `en` | язык Web UI по умолчанию: `en`, `ru`, `de`, `es`, `fr`, `pt`, `zh` |

## Важно по безопасности

Сервис рассчитан на локальную разработку и внутренние стенды. Не выставляй его в интернет без авторизации, TLS, firewall/rate limit и ограничения сетевого доступа.

## Roadmap

- Авторизация.
- SQLite/PostgreSQL для событий.
- Карты регистров из YAML/JSON.
- Сценарии ответов.
- Плагинная система для binary-протоколов.
- OPC UA / IEC 60870-5-104 / BACnet adapters.
- Улучшенный MQTT broker с retained messages.
- OpenAPI spec.

## License

MIT. См. [LICENSE](LICENSE).
