package servers

import (
	"fmt"
	"io"
	"math/rand"
	"time"

	"mini-game/proto/generated/gamepb"
)

func (s *GameServiceServer) LiveGameSync(stream gamepb.GameService_LiveGameSyncServer) error {
	// 生成游戏ID
	gameID := fmt.Sprintf("game_%d", rand.Intn(10000))

	s.mu.Lock()
	s.games[gameID] = &GameSession{
		players: make(map[string]*PlayerState),
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.games, gameID)
		s.mu.Unlock()
	}()

	// 启动广播协程
	go s.broadcastGameState(gameID, stream)

	// 处理客户端发来的动作
	for {
		action, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		s.handlePlayerAction(gameID, action)
	}
}

func (s *GameServiceServer) handlePlayerAction(gameID string, action *gamepb.PlayerAction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.games[gameID]
	if !ok {
		return
	}

	state, exists := session.players[action.PlayerId]
	if !exists {
		state = &PlayerState{
			ID:   action.PlayerId,
			Name: "Player_" + action.PlayerId,
			X:    0,
			Y:    0,
			HP:   100,
			MP:   50,
		}
		session.players[action.PlayerId] = state
	}

	switch action.ActionType {
	case "MOVE":
		state.X = float32(action.X)
		state.Y = float32(action.Y)
	case "ATTACK":
		if target, ok := session.players[action.TargetId]; ok {
			target.HP -= 10
			if target.HP < 0 {
				target.HP = 0
			}
		}
	}
}

func (s *GameServiceServer) broadcastGameState(gameID string, stream gamepb.GameService_LiveGameSyncServer) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			return
		case <-ticker.C:
			s.mu.RLock()
			session, ok := s.games[gameID]
			s.mu.RUnlock()

			if !ok {
				return
			}

			var players []*gamepb.PlayerState
			for _, p := range session.players {
				status := "ALIVE"
				if p.HP <= 0 {
					status = "DEAD"
				}
				players = append(players, &gamepb.PlayerState{
					PlayerId:   p.ID,
					PlayerName: p.Name,
					X:          p.X,
					Y:          p.Y,
					Hp:         p.HP,
					Mp:         p.MP,
					Status:     status,
				})
			}

			update := &gamepb.GameStateUpdate{
				GameId:     gameID,
				ServerTime: time.Now().UnixNano(),
				Players:    players,
				Event:      "TICK",
			}

			if err := stream.Send(update); err != nil {
				return
			}
		}
	}
}
