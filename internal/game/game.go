package game

import "grpcbattler/proto"

type Server struct {
	proto.UnimplementedGameServiceServer
}

var players = make(map[string]*Player)
var rooms = make(map[string]*Room)

func Init() {

	rooms["Room1"] = &Room{
		ID:     "Room1",
		Boards: make(map[string]*Board),
	}

	rooms["Room2"] = &Room{
		ID:     "Room2",
		Boards: make(map[string]*Board),
	}

	rooms["Room3"] = &Room{
		ID:     "Room3",
		Boards: make(map[string]*Board),
	}
}
