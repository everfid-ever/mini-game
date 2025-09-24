package clients

import (
	"context"
	"fmt"

	"mini-game/proto/generated/gamepb"
)

func ServerStream(client gamepb.GameServiceClient) {
	fmt.Print("Enter game mode (e.g., ranked): ")
	var mode string
	fmt.Scanln(&mode)

	stream, err := client.SubscribeLeaderboard(context.Background(), &gamepb.SubscribeLeaderboardRequest{GameMode: mode})
	if err != nil {
		fmt.Printf("❌ Failed to subscribe: %v\n", err)
		return
	}

	fmt.Println("📡 Subscribed to leaderboard. Updates every 5s...")
	for {
		update, err := stream.Recv()
		if err != nil {
			fmt.Printf("Stream ended: %v\n", err)
			return
		}

		fmt.Printf("\n=== 🏆 Leaderboard Update [%d] ===\n", update.Timestamp)
		for _, rank := range update.Ranks {
			fmt.Printf(" #%d %s - %d pts\n", rank.Rank, rank.PlayerName, rank.Score)
		}
	}
}
