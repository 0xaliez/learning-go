package main

import (
	"context"
	pb "github.com/0xaliez/learning-go/grpc-demo/proto"

)

func(s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error){
	return &pb.HelloResponse{
		Message: "Hello",
	}, nil
}