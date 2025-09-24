package servers

import (
	"sync"

	"mini-game/proto/generated/gamepb"
)

type GameServiceServer struct {
	gamepb.UnimplementedGameServiceServer

	playerStats map[string]*gamepb.GetPlayerStatsResponse
	leaderboard map[string][]*gamepb.PlayerRank
	games       map[string]*GameSession
	mu          sync.RWMutex
}

type GameSession struct {
	players map[string]*PlayerState
}

type PlayerState struct {
	ID   string
	Name string
	X, Y float32
	HP   int32
	MP   int32
}

func NewGameServiceServer() *GameServiceServer {
	s := &GameServiceServer{
		playerStats: make(map[string]*gamepb.GetPlayerStatsResponse),
		leaderboard: make(map[string][]*gamepb.PlayerRank),
		games:       make(map[string]*GameSession),
	}

	// 初始化玩家数据
	s.playerStats["player_001"] = &gamepb.GetPlayerStatsResponse{
		PlayerName: "Alice",
		Wins:       120,
		Losses:     80,
		Kills:      543,
		Deaths:     302,
		Kdr:        1.8,
	}
	s.playerStats["player_002"] = &gamepb.GetPlayerStatsResponse{
		PlayerName: "Bob",
		Wins:       95,
		Losses:     105,
		Kills:      412,
		Deaths:     489,
		Kdr:        0.84,
	}

	// 初始化排行榜
	s.leaderboard["ranked"] = []*gamepb.PlayerRank{
		{PlayerName: "ProGamer", Score: 2500, Rank: 1},
		{PlayerName: "NoobSlayer", Score: 2350, Rank: 2},
		{PlayerName: "Alice", Score: 2200, Rank: 3},
	}

	return s
}
