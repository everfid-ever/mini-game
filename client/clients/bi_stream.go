package clients

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"mini-game/proto/generated/gamepb"
)

func BiDirectional(client gamepb.GameServiceClient) {
	stream, err := client.LiveGameSync(context.Background())
	if err != nil {
		fmt.Printf("❌ Failed to start game: %v\n", err)
		return
	}

	done := make(chan struct{})

	// 接收游戏状态
	go func() {
		defer close(done)
		for {
			update, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					fmt.Println("🏁 Game session ended by server.")
					return
				}
				fmt.Printf("⚠️  Receive error: %v\n", err)
				return
			}

			fmt.Printf("\n=== 🎮 Game State [%s] ===\n", update.GameId)
			for _, p := range update.Players {
				fmt.Printf(" [%s] %s: Pos(%.1f,%.1f) HP=%d MP=%d [%s]\n",
					p.PlayerId, p.PlayerName, p.X, p.Y, p.Hp, p.Mp, p.Status)
			}
			fmt.Println()
		}
	}()

	// 发送玩家操作
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("🎮 输入指令:")
	fmt.Println("  MOVE <x> <y>     → 移动位置")
	fmt.Println("  ATTACK <target>  → 攻击目标")
	fmt.Println("  QUIT             → 退出游戏")
	fmt.Println()

	for {
		fmt.Print("🕹️  Action> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		if line == "QUIT" {
			stream.CloseSend()
			break
		}

		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}

		action := &gamepb.PlayerAction{
			PlayerId: "player_001",
		}

		switch parts[0] {
		case "MOVE":
			if len(parts) != 3 {
				fmt.Println("❌ 用法: MOVE <x> <y>")
				continue
			}
			action.ActionType = "MOVE"
			x, _ := strconv.ParseFloat(parts[1], 32)
			y, _ := strconv.ParseFloat(parts[2], 32)
			action.X = float32(x)
			action.Y = float32(y)
		case "ATTACK":
			if len(parts) != 2 {
				fmt.Println("❌ 用法: ATTACK <target_id>")
				continue
			}
			action.ActionType = "ATTACK"
			action.TargetId = parts[1]
		default:
			fmt.Printf("❓ 未知指令: %s\n", parts[0])
			continue
		}

		if err := stream.Send(action); err != nil {
			fmt.Printf("❌ 发送失败: %v\n", err)
			break
		}
	}

	<-done
	fmt.Println("👋 感谢游玩！")
}
