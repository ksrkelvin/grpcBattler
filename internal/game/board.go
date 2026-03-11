package game

import (
	"context"
	"errors"
	"grpcbattler/proto"
)

type Board struct {
	Grid [10][10]string
}

func NewBoard() *Board {
	board := &Board{}

	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			board.Grid[i][j] = "~"
		}
	}

	return board
}

func (s *Server) PlaceShip(ctx context.Context, req *proto.PlaceShipRequest) (*proto.Board, error) {
	player, ok := players[req.PlayerId]
	if !ok {
		return nil, errors.New("player not found")
	}

	room, ok := rooms[player.RoomID]
	if !ok {
		return nil, errors.New("room not found")
	}

	board := room.Boards[player.ID]

	for i := 0; i < int(req.Size); i++ {
		x := int(req.X)
		y := int(req.Y)

		if req.Direction == "H" {
			x += i
		} else {
			y += i
		}

		board.Grid[y][x] = "S"
	}

	return convertBoard(board), nil
}

func convertBoard(board *Board) *proto.Board {

	var cells []*proto.Cell

	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {

			cells = append(cells, &proto.Cell{
				X:     int32(x),
				Y:     int32(y),
				State: board.Grid[x][y],
			})
		}
	}

	return &proto.Board{
		Cells: cells,
	}
}
