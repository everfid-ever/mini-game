package clients

import (
	"context"
	"fmt"
	"time"

	"mini-game/proto/generated/gamepb"
)

func ClientStream(client gamepb.GameServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream, err := client.UploadGameplayLog(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to start upload: %v\n", err)
		return
	}

	// 模拟上传 5 条日志
	actions := []struct {
		Action string
		X, Y   float32
	}{
		{"MOVE", 10.5, 20.3},
		{"MOVE", 15.2, 22.1},
		{"ATTACK", 0, 0},
		{"USE_ITEM", 15.2, 22.1},
		{"MOVE", 18.9, 25.0},
	}

	for i, a := range actions {
		entry := &gamepb.GameplayLogEntry{
			PlayerId:    "player_001",
			TimestampMs: time.Now().UnixMilli(),
			Action:      a.Action,
			X:           float32(a.X),
			Y:           float32(a.Y),
		}
		if err := stream.Send(entry); err != nil {
			fmt.Printf("Send error: %v\n", err)
			return
		}
		fmt.Printf("📤 Sent log %d: %s\n", i+1, a.Action)
		time.Sleep(800 * time.Millisecond)
	}

	summary, err := stream.CloseAndRecv()
	if err != nil {
		fmt.Printf("❌ Upload failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Upload complete: %d entries, status: %s\n", summary.TotalEntries, summary.Status)
}
