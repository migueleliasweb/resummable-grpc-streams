package main

import (
	"context"
	"io"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/migueleliasweb/resummable-grpc-streams/proto/counterv1"
)

const addr = "localhost:8080"

func main() {

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewCounterClient(conn)

	// Start the stream. We can optionally pass a LastCount in CounterRequest.
	stream, err := client.Counter(context.Background(), &pb.CounterRequest{})
	if err != nil {
		log.Fatalf("error calling Counter: %v", err)
	}

	log.Printf("Connected to server at %s. Waiting for stream...", addr)

	for {
		// Receive the next message from the stream
		resp, err := stream.Recv()
		if err == io.EOF {
			log.Println("Stream finished")
			break
		}
		if err != nil {
			log.Fatalf("error receiving from stream: %v", err)
		}

		log.Printf("Received count: %d", resp.Count)
	}
}
