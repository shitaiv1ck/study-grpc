# Simple gRPC server and client

```
grpc
├─ Makefile
├─ README.md
├─ api
│  └─ proto
│     └─ adder
│        ├─ adder.pb.go
│        ├─ adder.proto
│        └─ adder_grpc.pb.go
├─ cmd
│  ├─ app
│  │  └─ main.go
│  └─ client
│     └─ main.go
├─ go.mod
├─ go.sum
└─ internal
   └─ core
      └─ transport
         └─ grpc
            └─ server
               └─ server.go

```