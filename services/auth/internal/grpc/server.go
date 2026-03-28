package grpc

import (
	"context"
	"log"
	"net"

	"kate/proto_gen/auth"
	"kate/services/auth/internal/service"

	"google.golang.org/grpc"
)

type grpcServer struct {
	auth.UnimplementedAuthServiceServer
	authSvc *service.AuthService
}

func (s *grpcServer) Verify(ctx context.Context, req *auth.VerifyRequest) (*auth.VerifyResponse, error) {
	valid, subject := s.authSvc.VerifyToken(req.Token)
	return &auth.VerifyResponse{
		Valid:   valid,
		Subject: subject,
	}, nil
}

func StartGrpcServer(port string, authSvc *service.AuthService) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	auth.RegisterAuthServiceServer(s, &grpcServer{authSvc: authSvc})
	log.Printf("gRPC server listening on port %s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
