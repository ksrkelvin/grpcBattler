package main

import (
	"fmt"
	"grpcbattler/internal/game"
	"grpcbattler/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Error to listening: %v", err)
	}

	grpcServer := grpc.NewServer()

	proto.RegisterGameServiceServer(grpcServer, &game.Server{})

	fmt.Println("Server is running on port 50051")

	game.Init()

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
