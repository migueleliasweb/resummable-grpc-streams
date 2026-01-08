package main

import (
	"context"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	pb "github.com/migueleliasweb/resummable-grpc-streams/proto/counterv1"
)

const addr = "localhost:8080"

func main() {

	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second, // Ping the server if no activity for 10s
			Timeout:             2 * time.Second,  // Wait 2s for ping ack before considering dead
			PermitWithoutStream: true,             // Send pings even if no active stream
		}))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewCounterClient(conn)

	streamFinished := false
	lastCount := int64(0)
	maxCount := int64(20)

	for {
		log.Printf("Requesting counter with lastCount = %d\n", lastCount)

		stream, err := client.Counter(context.Background(), &pb.CounterRequest{
			MaxCount:  maxCount,
			LastCount: &lastCount,
		})

		if err != nil {
			log.Printf("error calling Counter: %v", err)
			time.Sleep(time.Second * 5)
			continue
		}

		log.Printf("Connected to server at %s. Waiting for stream...", addr)

		for {
			resp, err := stream.Recv()

			if err == io.EOF {
				log.Println("Stream finished")
				streamFinished = true
				break
			}

			if err != nil {
				log.Printf("error receiving from stream: %v\n", err)
				break
			}

			log.Printf("Received count: %d", resp.Count)
			lastCount = resp.Count
		}

		if streamFinished {
			log.Println("Exiting successfully.")
			break
		}

		log.Printf("Waiting 5s before restarting the stream...")
		time.Sleep(time.Second * 5)
	}
}
