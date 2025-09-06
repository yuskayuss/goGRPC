package main

import (
	"context"
	"log"
	"time"

	pb "backend-go-grpc/api/user/v1" // Pastikan ini sesuai dengan nama modul Anda

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
    address = "localhost:50052"
)

func main() {
    conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("did not connect: %v", err)
    }
    defer conn.Close()
    c := pb.NewUserServiceClient(conn)

    // Panggil RPC Register
    registerUser(c, "johndoe", "password123")

    // Panggil RPC Login
    loginUser(c, "johndoe", "password123")
}

func registerUser(c pb.UserServiceClient, username, password string) {
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    res, err := c.Register(ctx, &pb.RegisterRequest{
        Username: username,
        Password: password,
    })
    if err != nil {
        log.Fatalf("Error registering user: %v", err)
    }
    log.Printf("Registration successful: %s", res.GetMessage())
}

func loginUser(c pb.UserServiceClient, username, password string) {
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    res, err := c.Login(ctx, &pb.LoginRequest{
        Username: username,
        Password: password,
    })
    if err != nil {
        log.Fatalf("Error logging in: %v", err)
    }
    log.Printf("Login successful: %s (Token: %s)", res.GetMessage(), res.GetToken())
}