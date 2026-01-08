package main

import (
	"log"
	"net"
	"time"

	"google.golang.org/grpc"

	pb "github.com/migueleliasweb/resummable-grpc-streams/proto/counterv1"
)

type server struct {
	pb.UnimplementedCounterServer
}

func (s *server) Counter(req *pb.CounterRequest, stream pb.Counter_CounterServer) error {
	var count int64 = 0

	if req.LastCount != nil {
		count = *req.LastCount + 1
	}

	log.Printf("Starting stream from count: %d", count)

	for {
		if err := stream.Context().Err(); err != nil {
			log.Printf("Stream context cancelled: %v", err)
			return err
		}

		log.Printf("Count is now: %d", count)

		if err := stream.Send(&pb.CounterResponse{Count: count}); err != nil {
			log.Printf("Failed to send response: %v", err)
			return err
		}

		if count == req.MaxCount {
			log.Println("Reached max count, exiting stream.")
			return nil // Finished
		}

		count++
		time.Sleep(1 * time.Second)
	}
}

func main() {
	lis, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	pb.RegisterCounterServer(s, &server{})

	log.Printf("Server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
