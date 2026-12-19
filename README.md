# Ticket Service

![CI](https://github.com/haneex22/devops-lab7/actions/workflows/ci.yml/badge.svg)

Сервис «Билеты» (вариант 8) из лабораторной работы № 6. Сервис написан на Go
с использованием go-kit и поддерживает два транспорта: HTTP на порту 8080 и
gRPC на порту 9090.

## Методы

- `POST /tickets` — создать билет, возвращает `{"id": "<uuid>"}`;
- `GET /tickets/{id}` — получить билет по идентификатору;
- `PATCH /tickets/{id}/sell` — продать билет.

## Сборка и тесты

```bash
go build ./...
go test -v -race -coverprofile=coverage.out ./...
```

## Docker-образ

Образ собирается для архитектур `linux/amd64` и `linux/arm64`:

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t ticket-service:local .
```

## Запуск

```bash
go run . -http.addr=:8080 -grpc.addr=:9090
```
