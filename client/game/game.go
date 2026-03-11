package game

import (
	"context"
	"fmt"
	"grpcbattler/proto"
	"log"
)

var playerID string

func GameLoop(ctx context.Context, client proto.GameServiceClient) {

	for {

		fmt.Println("\n===== BATTLESHIP =====")
		fmt.Println("1 - Criar jogador")
		fmt.Println("2 - Listar salas")
		fmt.Println("3 - Entrar na sala")
		fmt.Println("4 - Posicionar navio")
		fmt.Println("5 - Atacar")
		fmt.Println("6 - Ver tabuleiro")
		fmt.Println("0 - Sair")

		var option int
		fmt.Scanln(&option)

		switch option {

		case 1:
			createPlayer(ctx, client)

		case 2:
			listRooms(ctx, client)

		case 3:
			joinRoom(ctx, client)

		case 4:
			placeShip(ctx, client)

		case 5:
			attack(ctx, client)

		case 6:
			showBoard(ctx, client)

		case 0:
			return
		}
	}
}

func createPlayer(ctx context.Context, client proto.GameServiceClient) {

	fmt.Print("Nome: ")
	var name string
	fmt.Scanln(&name)

	res, err := client.CreatePlayer(ctx, &proto.CreatePlayerRequest{
		Name: name,
	})

	if err != nil {
		log.Println(err)
		return
	}

	playerID = res.Id

	fmt.Println("Jogador criado:", res.Name)
	fmt.Println("ID:", playerID)
}

func listRooms(ctx context.Context, client proto.GameServiceClient) {

	res, err := client.ListRooms(ctx, &proto.Empty{})

	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println("\nSalas:")

	for _, r := range res.Rooms {

		fmt.Println("Sala:", r.Id)
		fmt.Println("Players:", r.Players)
		fmt.Println("Started:", r.Started)
		fmt.Println()
	}
}

func joinRoom(ctx context.Context, client proto.GameServiceClient) {

	fmt.Print("ID da sala: ")
	var room string
	fmt.Scanln(&room)

	res, err := client.JoinRoom(ctx, &proto.JoinRoomRequest{
		PlayerId: playerID,
		RoomId:   room,
	})

	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println("Entrou na sala:", res.Id)
}

func placeShip(ctx context.Context, client proto.GameServiceClient) {

	var x, y, size int32
	var direction string

	fmt.Print("X: ")
	fmt.Scanln(&x)

	fmt.Print("Y: ")
	fmt.Scanln(&y)

	fmt.Print("Tamanho: ")
	fmt.Scanln(&size)

	fmt.Print("Direção (horizontal/vertical): ")
	fmt.Scanln(&direction)

	board, err := client.PlaceShip(ctx, &proto.PlaceShipRequest{
		PlayerId:  playerID,
		X:         x,
		Y:         y,
		Size:      size,
		Direction: direction,
	})

	if err != nil {
		log.Println(err)
		return
	}

	renderBoard(board)
}

func attack(ctx context.Context, client proto.GameServiceClient) {

	var x, y int32

	fmt.Print("X: ")
	fmt.Scanln(&x)

	fmt.Print("Y: ")
	fmt.Scanln(&y)

	res, err := client.Attack(ctx, &proto.AttackRequest{
		PlayerId: playerID,
		X:        x,
		Y:        y,
	})

	if err != nil {
		log.Println(err)
		return
	}

	if res.Hit {
		fmt.Println("💥 HIT!")
	} else {
		fmt.Println("💦 MISS")
	}
}

func showBoard(ctx context.Context, client proto.GameServiceClient) {

	board, err := client.GetBoard(ctx, &proto.PlayerRequest{
		PlayerId: playerID,
	})

	if err != nil {
		log.Println(err)
		return
	}

	renderBoard(board)
}

func renderBoard(board *proto.Board) {

	grid := [10][10]string{}

	for _, c := range board.Cells {
		grid[c.X][c.Y] = c.State
	}

	fmt.Println()

	fmt.Print("  ")
	for i := 0; i < 10; i++ {
		fmt.Print(i, " ")
	}

	fmt.Println()

	for y := 0; y < 10; y++ {

		fmt.Print(y, " ")

		for x := 0; x < 10; x++ {

			cell := grid[x][y]

			if cell == "" {
				cell = "~"
			}

			fmt.Print(cell, " ")
		}

		fmt.Println()
	}
}
