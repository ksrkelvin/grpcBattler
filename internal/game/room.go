package game

import (
	"context"
	"errors"
	"grpcbattler/proto"
)

type Room struct {
	ID string

	Player1 string
	Player2 string

	Started bool
	turn    string

	Boards map[string]*Board
}

func (s *Server) ListRooms(ctx context.Context, e *proto.Empty) (*proto.RoomList, error) {
	var result proto.RoomList

	for _, room := range rooms {

		r := &proto.Room{
			Id:      room.ID,
			Started: room.Started,
		}

		if room.Player1 != "" {
			r.Players = append(r.Players, room.Player1)
		}
		if room.Player2 != "" {
			r.Players = append(r.Players, room.Player2)
		}
		result.Rooms = append(result.Rooms, r)
	}

	return &result, nil
}

func (s *Server) JoinRoom(ctx context.Context, req *proto.JoinRoomRequest) (*proto.Room, error) {
	room, ok := rooms[req.RoomId]
	if !ok {
		return nil, errors.New("room not found")
	}

	player, ok := players[req.PlayerId]
	if !ok {
		return nil, errors.New("player not found")
	}

	if room.Player1 == "" {
		room.Player1 = player.ID
		room.Boards[player.ID] = NewBoard()
	} else if room.Player2 == "" {
		room.Player2 = player.ID
		room.Boards[player.ID] = NewBoard()
	} else {
		return nil, errors.New("Room full")
	}

	player.RoomID = room.ID

	if room.Player1 != "" && room.Player2 != "" {
		room.Started = true
		room.turn = room.Player1
	}

	return &proto.Room{
		Id:      room.ID,
		Started: room.Started,
		Players: []string{room.Player1, room.Player2},
	}, nil
}

func (s *Server) GetBoard(ctx context.Context, req *proto.PlayerRequest) (*proto.Board, error) {
	player, ok := players[req.PlayerId]
	if !ok {
		return nil, errors.New("player not found")
	}

	room, ok := rooms[player.RoomID]
	if !ok {
		return nil, errors.New("room not found")
	}

	board := room.Boards[player.ID]
	return convertBoard(board), nil
}
