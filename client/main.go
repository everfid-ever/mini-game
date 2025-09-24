package main

import (
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"mini-game/client/clients"
	"mini-game/proto/generated/gamepb"
	"mini-game/utils"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [unary|server|client|bidi]")
		os.Exit(1)
	}

	utils.InitLogger(true)

	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := gamepb.NewGameServiceClient(conn)

	switch os.Args[1] {
	case "unary":
		clients.Unary(client)
	case "server":
		clients.ServerStream(client)
	case "client":
		clients.ClientStream(client)
	case "bidi":
		clients.BiDirectional(client)
	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}
