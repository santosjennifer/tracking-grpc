package main

import (
	"context"
	"log"
	"time"

	proto "tracking-grpc/proto/gen"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := proto.NewTrackingServiceClient(conn)

	stream, err := client.SendEvents(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for i := 1; i <= 5; i++ {
		stream.Send(&proto.Event{
			EventId:   uuid.NewString(),
			UserId:    "user-1",
			EventName: "page_view",
			Timestamp: time.Now().Unix(),
		})
		time.Sleep(500 * time.Millisecond)
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Server response: %+v", resp)
}
