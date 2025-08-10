package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	address = "localhost:50051"
)

func main() {
	// gRPCサーバーへの接続
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	// クライアントの作成
	// client := proto.NewUserServiceClient(conn)

	// コンテキストの作成
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// サンプルリクエストの実行
	fmt.Println("gRPC Client Sample")
	fmt.Println("==================")
	fmt.Println("Server address:", address)
	fmt.Println("Note: This is a template. Protocol Buffers need to be compiled first.")
	fmt.Println("Run 'make proto' to generate Go code from .proto files.")

	// 実際のAPIコールは、Protocol Buffersがコンパイルされた後に有効になります
	// 例：
	// user, err := client.CreateUser(ctx, &proto.CreateUserRequest{
	//     Name:  "John Doe",
	//     Email: "john@example.com",
	//     Age:   30,
	// })
	// if err != nil {
	//     log.Fatalf("could not create user: %v", err)
	// }
	// log.Printf("User created: %v", user)
}
