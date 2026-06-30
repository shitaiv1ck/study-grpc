package main

import (
	"context"
	"fmt"
	"grpc/api/proto/adder"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	var x int32
	fmt.Scan(&x)

	var y int32
	fmt.Scan(&y)

	conn, err := grpc.NewClient(":8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}

	c := adder.NewAdderClient(conn)
	res, err := c.Add(context.Background(), &adder.AddRequest{X: x, Y: y})
	if err != nil {
		log.Fatal(err)
	}

	log.Println(res.Result)
}
