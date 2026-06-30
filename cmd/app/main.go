package main

import (
	"grpc/api/proto/adder"
	grpcserver "grpc/internal/core/transport/grpc/server"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	s := grpc.NewServer()
	srv := &grpcserver.GRPCServer{}

	adder.RegisterAdderServer(s, srv)

	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	if err := s.Serve(l); err != nil {
		log.Fatal(err)
	}
}
