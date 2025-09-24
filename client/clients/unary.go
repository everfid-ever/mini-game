package clients

import (
	"context"
	"fmt"
	"time"

	"mini-game/proto/generated/gamepb"
)

func Unary(client gamepb.GameServiceClient) {
	fmt.Print("Enter player ID (e.g., player_001): ")
	var playerID string
	fmt.Scanln(&playerID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.GetPlayerStats(ctx, &gamepb.GetPlayerStatsRequest{PlayerId: playerID})
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("🎮 Player: %s\n", resp.PlayerName)
	fmt.Printf("🏆 Wins: %d | Losses: %d\n", resp.Wins, resp.Losses)
	fmt.Printf("⚔️  Kills: %d | Deaths: %d | KDR: %.2f\n", resp.Kills, resp.Deaths, resp.Kdr)
	fmt.Println("✅ Unary call completed.")
}
