#!/usr/bin/env bash
set -euo pipefail

GRPC_ADDR="${GRPC_ADDR:-localhost:50051}"

grpcurl -plaintext "$GRPC_ADDR" list

grpcurl -plaintext \
  -d '{"type":"holding","addr":100,"value":42,"source":"grpcurl"}' \
  "$GRPC_ADDR" protoscope.registers.v1.RegisterService/Set

grpcurl -plaintext \
  -d '{"type":"holding","addr":100,"qty":1}' \
  "$GRPC_ADDR" protoscope.registers.v1.RegisterService/Get
