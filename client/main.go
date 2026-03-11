package main

import (
	"context"
	"grpcbattler/client/game"
	"grpcbattler/proto"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := proto.NewGameServiceClient(conn)

	ctx := context.Background()

	game.GameLoop(ctx, client)

}
