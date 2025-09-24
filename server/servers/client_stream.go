package servers

import (
	"fmt"
	"io"

	"mini-game/proto/generated/gamepb"
)

func (s *GameServiceServer) UploadGameplayLog(stream gamepb.GameService_UploadGameplayLogServer) error {
	var count int32
	for {
		entry, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				return stream.SendAndClose(&gamepb.UploadSummary{
					TotalEntries: count,
					Status:       "SUCCESS",
				})
			}
			return err
		}
		count++
		fmt.Printf("[LOG] Player %s @ %dms: %s (%.2f, %.2f)\n", entry.PlayerId, entry.TimestampMs, entry.Action, entry.X, entry.Y)
	}
}
