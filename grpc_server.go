//go:build grpc

package main

import (
	"context"
	"fmt"
	"log"
	"net"

	registerspb "protoscope/proto/registerspb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type grpcRegisterServer struct {
	registerspb.UnimplementedRegisterServiceServer
	mem   *RegisterMemory
	store *EventStore
}

func startOptionalGRPC(_ context.Context, addr string, mem *RegisterMemory, store *EventStore) {
	if addr == "" || addr == "disabled" || addr == "off" {
		return
	}
	go func() {
		if err := serveGRPC(addr, mem, store); err != nil {
			log.Fatalf("grpc: %v", err)
		}
	}()
}

func serveGRPC(addr string, mem *RegisterMemory, store *EventStore) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := grpc.NewServer()
	registerspb.RegisterRegisterServiceServer(srv, &grpcRegisterServer{mem: mem, store: store})
	reflection.Register(srv)
	log.Printf("binary gRPC: %s", addr)
	return srv.Serve(ln)
}

func (s *grpcRegisterServer) Set(ctx context.Context, req *registerspb.RegisterWriteRequest) (*registerspb.RegisterReply, error) {
	return s.write(ctx, req)
}

func (s *grpcRegisterServer) SetMany(ctx context.Context, req *registerspb.RegisterWriteRequest) (*registerspb.RegisterReply, error) {
	return s.write(ctx, req)
}

func (s *grpcRegisterServer) write(_ context.Context, req *registerspb.RegisterWriteRequest) (*registerspb.RegisterReply, error) {
	addr, err := checkedUint16(req.GetAddr(), "addr")
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	values32 := req.GetValues()
	if len(values32) == 0 {
		values32 = []uint32{req.GetValue()}
	}
	values, err := checkedUint16Slice(values32, "values")
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	source := req.GetSource()
	if source == "" {
		source = "grpc"
	}
	k, err := s.mem.SetMany(req.GetType(), addr, values, source)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	s.store.Add(CaptureEvent{Protocol: "grpc", Mode: "binary", Direction: "write", RegisterType: k, Address: int(addr), Quantity: len(values), Values: valuesToStrings(values), Status: "ok", Method: "RegisterService.Set"})
	return &registerspb.RegisterReply{Ok: true, Type: k, Addr: uint32(addr), Values: uint32Slice(values)}, nil
}

func (s *grpcRegisterServer) Get(_ context.Context, req *registerspb.RegisterReadRequest) (*registerspb.RegisterReply, error) {
	addr, err := checkedUint16(req.GetAddr(), "addr")
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	qty, err := checkedUint16(req.GetQty(), "qty")
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	k, values, err := s.mem.GetMany(req.GetType(), addr, qty)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	s.store.Add(CaptureEvent{Protocol: "grpc", Mode: "binary", Direction: "read", RegisterType: k, Address: int(addr), Quantity: len(values), Values: valuesToStrings(values), Status: "ok", Method: "RegisterService.Get"})
	return &registerspb.RegisterReply{Ok: true, Type: k, Addr: uint32(addr), Values: uint32Slice(values)}, nil
}

func (s *grpcRegisterServer) Snapshot(context.Context, *registerspb.SnapshotRequest) (*registerspb.SnapshotReply, error) {
	snap := s.mem.Snapshot()
	s.store.Add(CaptureEvent{Protocol: "grpc", Mode: "binary", Direction: "read", Status: "ok", Method: "RegisterService.Snapshot"})
	return &registerspb.SnapshotReply{
		Ok:       true,
		Holding:  pbBank(snap["holding"]),
		Input:    pbBank(snap["input"]),
		Coil:     pbBank(snap["coil"]),
		Discrete: pbBank(snap["discrete"]),
	}, nil
}

func checkedUint16(v uint32, name string) (uint16, error) {
	if v > 0xffff {
		return 0, fmt.Errorf("%s must be <= 65535", name)
	}
	return uint16(v), nil
}

func checkedUint16Slice(values []uint32, name string) ([]uint16, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("%s must not be empty", name)
	}
	out := make([]uint16, len(values))
	for i, v := range values {
		vv, err := checkedUint16(v, fmt.Sprintf("%s[%d]", name, i))
		if err != nil {
			return nil, err
		}
		out[i] = vv
	}
	return out, nil
}

func uint32Slice(values []uint16) []uint32 {
	out := make([]uint32, len(values))
	for i, v := range values {
		out[i] = uint32(v)
	}
	return out
}

func pbBank(in map[string]RegisterCell) map[string]*registerspb.RegisterCell {
	out := make(map[string]*registerspb.RegisterCell, len(in))
	for k, v := range in {
		out[k] = &registerspb.RegisterCell{Value: uint32(v.Value), UpdatedAt: v.UpdatedAt, UpdatedBy: v.UpdatedBy}
	}
	return out
}
