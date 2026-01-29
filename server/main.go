package main

import (
	"io"
	"log"
	"net"

	proto "tracking-grpc/proto/gen"

	"google.golang.org/grpc"
)

type TrackingServer struct {
	proto.UnimplementedTrackingServiceServer
}

func (s *TrackingServer) SendEvents(
	stream proto.TrackingService_SendEventsServer,
) error {

	count := 0

	for {
		event, err := stream.Recv()

		if err == io.EOF {
			return stream.SendAndClose(&proto.IngestResponse{
				TotalEvents: int32(count),
				Status:      "OK",
			})
		}

		if err != nil {
			return err
		}

		log.Printf("Event received: %s (%s) - %d", event.EventName, event.EventId, event.Timestamp)
		count++
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	proto.RegisterTrackingServiceServer(
		grpcServer,
		&TrackingServer{},
	)

	log.Println("gRPC server running on port 50051")
	grpcServer.Serve(lis)
}
