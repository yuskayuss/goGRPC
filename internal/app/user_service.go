package app

import (
	"context"
	"fmt"
	"time"

	pb "backend-go-grpc/api/user/v1"
	"backend-go-grpc/internal/repository"
)

// UserServiceServer adalah struct yang mengimplementasikan metode-metode gRPC.
// Ia bergantung pada UserRepository interface untuk berinteraksi dengan data.
type UserServiceServer struct {
	pb.UnimplementedUserServiceServer
	repo repository.UserRepository
}

// NewUserServiceServer adalah fungsi konstruktor untuk service.
// Parameter `repo` disuntikkan (Dependency Injection) ke dalam service.
func NewUserServiceServer(repo repository.UserRepository) *UserServiceServer {
	return &UserServiceServer{repo: repo}
}

// Register adalah implementasi RPC untuk pendaftaran user.
// Ia memanggil metode CreateUser dari repository untuk menyimpan data.
func (s *UserServiceServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	err := s.repo.CreateUser(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, fmt.Errorf("registration failed: %w", err)
	}
	return &pb.RegisterResponse{
		Message: "Registration successful",
	}, nil
}

// Login adalah implementasi RPC untuk login user.
// Ia memanggil metode GetUserPassword dari repository untuk validasi.
func (s *UserServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	storedPassword, err := s.repo.GetUserPassword(ctx, req.GetUsername())
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}
	if storedPassword != req.GetPassword() {
		return nil, fmt.Errorf("login failed: incorrect password")
	}
	
	// Di proyek nyata, di sini akan ada pembuatan JWT token
	token := fmt.Sprintf("jwt-token-%d", time.Now().Unix())
	
	return &pb.LoginResponse{
		Token:   token,
		Message: "Login successful",
	}, nil
}