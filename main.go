package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	ticketv1 "example.com/ticket-service/api/ticket/v1"
	"example.com/ticket-service/grpctransport"
	tickethttp "example.com/ticket-service/http"
	"example.com/ticket-service/implementation"
	"example.com/ticket-service/repository"
	"example.com/ticket-service/transport"
)

func main() {
	httpAddr := flag.String("http.addr", ":8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", ":9090", "gRPC listen address")
	flag.Parse()

	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo)
	endpoints := transport.MakeEndpoints(svc)

	httpServer := &http.Server{
		Addr:              *httpAddr,
		Handler:           tickethttp.NewHandler(endpoints),
		ReadHeaderTimeout: 5 * time.Second,
	}

	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *grpcAddr, err)
	}
	grpcServer := grpc.NewServer()
	ticketv1.RegisterTicketServiceServer(grpcServer, grpctransport.NewServer(endpoints))
	reflection.Register(grpcServer)

	errs := make(chan error, 2)
	go func() {
		log.Printf("Ticket service HTTP listening on %s", *httpAddr)
		errs <- httpServer.ListenAndServe()
	}()
	go func() {
		log.Printf("Ticket service gRPC listening on %s", *grpcAddr)
		errs <- grpcServer.Serve(lis)
	}()
	log.Fatal(<-errs)
}
