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

ProtocolScope is intended for internal development networks. Place it behind VPN, firewall rules, or reverse proxy authentication before exposing it outside a trusted network.
