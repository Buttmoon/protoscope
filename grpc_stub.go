//go:build !grpc

package main

import "context"

func startOptionalGRPC(_ context.Context, _ string, _ *RegisterMemory, _ *EventStore) {
	// The default build intentionally has no external dependencies.
	// Build with `-tags grpc` or use Dockerfile.grpc to enable the real gRPC server.
}
