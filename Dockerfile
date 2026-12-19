FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /ticket-service .

FROM scratch
COPY --from=build /ticket-service /ticket-service
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/ticket-service", "-http.addr=:8080", "-grpc.addr=:9090"]
