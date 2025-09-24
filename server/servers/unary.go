package servers

import (
	"context"
	"fmt"

	"mini-game/proto/generated/gamepb"
)

func (s *GameServiceServer) GetPlayerStats(ctx context.Context, req *gamepb.GetPlayerStatsRequest) (*gamepb.GetPlayerStatsResponse, error) {
	if stats, ok := s.playerStats[req.PlayerId]; ok {
		return stats, nil
	}
	return nil, fmt.Errorf("player not found: %s", req.PlayerId)
}
