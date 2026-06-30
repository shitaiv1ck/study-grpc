package grpcserver

import (
	"context"
	"grpc/api/proto/adder"
)

type GRPCServer struct {
	adder.UnimplementedAdderServer
}

func (gs *GRPCServer) Add(ctx context.Context, req *adder.AddRequest) (*adder.AddResponse, error) {
	return &adder.AddResponse{Result: req.GetX() + req.GetY()}, nil
}
