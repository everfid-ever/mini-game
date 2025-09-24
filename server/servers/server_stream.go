package servers

import (
	"time"

	"mini-game/proto/generated/gamepb"
)

func (s *GameServiceServer) SubscribeLeaderboard(req *gamepb.SubscribeLeaderboardRequest, stream gamepb.GameService_SubscribeLeaderboardServer) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case <-ticker.C:
			ranks, ok := s.leaderboard[req.GameMode]
			if !ok {
				continue
			}
			update := &gamepb.LeaderboardUpdate{
				Ranks:     ranks,
				Timestamp: time.Now().Unix(),
			}
			if err := stream.Send(update); err != nil {
				return err
			}
		}
	}
}
