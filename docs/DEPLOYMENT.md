# Deployment

## Docker Compose

```bash
docker compose up -d --build
```

## With binary gRPC

```bash
docker compose -f docker-compose.yml -f docker-compose.grpc.yml up -d --build
```

## Environment

See `.env.example`.

Common UI language settings:

```yaml
environment:
  UI_DEFAULT_LANG: en # en, ru, de, es, fr, pt, zh
```

The browser UI also accepts `?lang=ru` or any other supported language code and stores the user choice in `localStorage`.

Recommended persistent state:

```yaml
environment:
  STATE_FILE: /data/registers.json
volumes:
  - protoscope-data:/data
```

## Network security

The Compose mappings bind to 127.0.0.1. The host HTTP, Modbus and raw TCP ports are 8085, 8899 and 9020 respectively. Listeners inside the container use their configured internal ports. Keep the tool on a trusted test network and use synthetic traffic. The event store can retain request and response payloads.
