package main

import (
	"log"
	"context"
	"time"
	pb "github.com/0xaliez/learning-go/grpc-demo/proto"
)

func callSayHelloClientStream(client pb.GreetServiceClient, names *pb.NamesList){
	log.Printf("Client streaming started")

	stream, err := client.SayHelloClientStreaming(context.Background())

	if err != nil {
		log.Fatalf("Error while creating stream: %v", err)
	}

	for _, name := range names.Names{
		req := &pb.HelloRequest{
			Name: name,
		}

		if err := stream.Send(req); err != nil {
			log.Fatalf("Error while sending request: %v", err)
		}

		log.Printf("Sent request with name: %s", name)
		time.Sleep(2 * time.Second)
	}

	res, err := stream.CloseAndRecv()
	log.Printf("Client streaming finished with messages")
	if err != nil {
		log.Fatalf("Error while receiving response: %v", err)
	}
	log.Printf("Response messages: %v", res.Messages)
}