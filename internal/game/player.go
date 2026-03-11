package game

import (
	"context"
	"errors"
	"grpcbattler/proto"

	"github.com/google/uuid"
)

type Player struct {
	ID     string
	Name   string
	RoomID string
}

func (s *Server) CreatePlayer(ctx context.Context, req *proto.CreatePlayerRequest) (*proto.Player, error) {
	id := uuid.New().String()
	player := &Player{
		ID:   id,
		Name: req.Name,
	}

	players[id] = player

	return &proto.Player{
		Id:   player.ID,
		Name: player.Name,
	}, nil
}

func (s *Server) GetPlayer(ctx context.Context, req *proto.PlayerRequest) (*proto.Player, error) {
	player := players[req.PlayerId]

	return &proto.Player{
		Id:   player.ID,
		Name: player.Name,
	}, nil
}

func (s *Server) Attack(ctx context.Context, req *proto.AttackRequest) (*proto.AttackResult, error) {
	player, ok := players[req.PlayerId]
	if !ok {
		return nil, errors.New("player not found")
	}

	room, ok := rooms[player.RoomID]
	if !ok {
		return nil, errors.New("room not found")
	}

	if room.turn != player.ID {
		return nil, errors.New("Not your turn")
	}

	var enemy string

	if room.Player1 == player.ID {
		enemy = room.Player2
	} else {
		enemy = room.Player1
	}

	board := room.Boards[enemy]

	x := int(req.X)
	y := int(req.Y)

	cell := board.Grid[y][x]

	result := &proto.AttackResult{
		X: req.X,
		Y: req.Y,
	}

	if cell == "S" {
		board.Grid[y][x] = "X"
		result.Hit = true
	} else {
		board.Grid[y][x] = "O"
		result.Hit = false
	}

	room.turn = enemy

	return result, nil
}
