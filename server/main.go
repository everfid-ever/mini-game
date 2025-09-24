package main

import (
	"log/slog"
	"net"

	"google.golang.org/grpc"
	"mini-game/proto/generated/gamepb"
	"mini-game/server/servers"
	"mini-game/utils"
)

func main() {
	utils.InitLogger(true)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		slog.Error("failed to listen", "error", err)
		return
	}

	s := grpc.NewServer()
	gamepb.RegisterGameServiceServer(s, servers.NewGameServiceServer())

	slog.Info("🎮 Game Server running on :50051")
	if err := s.Serve(lis); err != nil {
		slog.Error("failed to serve", "error", err)
	}
}
