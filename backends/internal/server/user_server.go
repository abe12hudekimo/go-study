package server

import (
	"context"
	"fmt"
	"time"

	"go-study/internal/models"
	"go-study/internal/repository"
	"go-study/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UserServer gRPCユーザーサーバー
type UserServer struct {
	proto.UnimplementedUserServiceServer
	userRepo repository.UserRepository
}

// NewUserServer 新しいユーザーサーバーを作成
func NewUserServer(userRepo repository.UserRepository) *UserServer {
	return &UserServer{
		userRepo: userRepo,
	}
}

// CreateUser ユーザーを作成
func (s *UserServer) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.CreateUserResponse, error) {
	// リクエストの検証
	if req.Name == "" || req.Email == "" || req.Age <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "invalid request parameters")
	}

	// ユーザーモデルの作成
	user := &models.User{
		Name:  req.Name,
		Email: req.Email,
		Age:   req.Age,
	}

	// ユーザーの作成
	if err := s.userRepo.Create(user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create user: %v", err)
	}

	// レスポンスの作成
	response := &proto.CreateUserResponse{
		User: &proto.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Age:       user.Age,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
		Message: "User created successfully",
	}

	return response, nil
}

// GetUser ユーザーを取得
func (s *UserServer) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.GetUserResponse, error) {
	// リクエストの検証
	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user ID is required")
	}

	// ユーザーの取得
	user, err := s.userRepo.GetByID(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	// レスポンスの作成
	response := &proto.GetUserResponse{
		User: &proto.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Age:       user.Age,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
		Message: "User retrieved successfully",
	}

	return response, nil
}

// UpdateUser ユーザーを更新
func (s *UserServer) UpdateUser(ctx context.Context, req *proto.UpdateUserRequest) (*proto.UpdateUserResponse, error) {
	// リクエストの検証
	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user ID is required")
	}

	// 更新データの作成
	updates := &models.UpdateUserRequest{
		Name:  req.Name,
		Email: req.Email,
		Age:   req.Age,
	}

	// ユーザーの更新
	user, err := s.userRepo.Update(req.Id, updates)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to update user: %v", err)
	}

	// レスポンスの作成
	response := &proto.UpdateUserResponse{
		User: &proto.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Age:       user.Age,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
		Message: "User updated successfully",
	}

	return response, nil
}

// DeleteUser ユーザーを削除
func (s *UserServer) DeleteUser(ctx context.Context, req *proto.DeleteUserRequest) (*proto.DeleteUserResponse, error) {
	// リクエストの検証
	if req.Id == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user ID is required")
	}

	// ユーザーの削除
	if err := s.userRepo.Delete(req.Id); err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to delete user: %v", err)
	}

	// レスポンスの作成
	response := &proto.DeleteUserResponse{
		Message: fmt.Sprintf("User %s deleted successfully", req.Id),
	}

	return response, nil
}

// ListUsers ユーザー一覧を取得
func (s *UserServer) ListUsers(ctx context.Context, req *proto.ListUsersRequest) (*proto.ListUsersResponse, error) {
	// デフォルト値の設定
	page := req.Page
	if page <= 0 {
		page = 1
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}

	// ユーザー一覧の取得
	users, total, err := s.userRepo.List(page, limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list users: %v", err)
	}

	// レスポンスの作成
	protoUsers := make([]*proto.User, 0, len(users))
	for _, user := range users {
		protoUser := &proto.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Age:       user.Age,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		}
		protoUsers = append(protoUsers, protoUser)
	}

	response := &proto.ListUsersResponse{
		Users:   protoUsers,
		Total:   total,
		Message: fmt.Sprintf("Retrieved %d users", len(users)),
	}

	return response, nil
}
