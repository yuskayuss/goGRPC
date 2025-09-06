// grpc_server.go
package main

import (
	"log"
	"net"
	"net/http"

	pb "backend-go-grpc/api/user/v1"
	"backend-go-grpc/internal/app"
	"backend-go-grpc/internal/repository"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
)

const (
	grpcPort    = ":50052" // Flutter Mobile / native client
	grpcWebPort = ":8080"  // Flutter Web via gRPC-Web
)

func main() {
	userRepo := repository.NewUserRepository()
	userService := app.NewUserServiceServer(userRepo)

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, userService)

	// Listener untuk gRPC TCP (mobile / native)
	go func() {
		lis, err := net.Listen("tcp", grpcPort)
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}
		log.Printf("✅ gRPC TCP server listening at %v", lis.Addr())
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC TCP: %v", err)
		}
	}()

	// Listener untuk gRPC-Web (browser client)
	wrappedGrpc := grpcweb.WrapServer(grpcServer,
		grpcweb.WithOriginFunc(func(origin string) bool { return true }), // allow all CORS
	)

	httpServer := &http.Server{
		Addr: grpcWebPort,
		Handler: http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
			if wrappedGrpc.IsGrpcWebRequest(req) || wrappedGrpc.IsAcceptableGrpcCorsRequest(req) {
				wrappedGrpc.ServeHTTP(resp, req)
				return
			}
			http.NotFound(resp, req)
		}),
	}

	log.Printf("✅ gRPC-Web server listening at http://localhost%s", grpcWebPort)

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("failed to serve gRPC-Web: %v", err)
	}
}
