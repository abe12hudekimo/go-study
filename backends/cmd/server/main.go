package main

import (
	"fmt"
	"log"
	"net"

	"go-study/internal/repository"
	"go-study/internal/server"

	"google.golang.org/grpc"
)

const (
	port = 50051
)

func main() {
	// リスナーの作成
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// gRPCサーバーの作成
	s := grpc.NewServer()

	// ユーザーリポジトリの作成
	userRepo := repository.NewMemoryUserRepository()

	// ユーザーサーバーの作成
	userServer := server.NewUserServer(userRepo)

	// サービスの登録
	// proto.RegisterUserServiceServer(s, userServer)

	log.Printf("Server listening on port %d", port)

	// サーバーの起動
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
