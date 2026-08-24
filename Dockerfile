ARG GO_VERSION=1.26.1

FROM golang:${GO_VERSION}-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/todo ./pkg/server

FROM alpine:3.22

WORKDIR /app

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=

RUN mkdir -p /data

COPY --from=builder /out/todo ./todo
COPY web ./web

EXPOSE 7540
VOLUME ["/data"]

CMD ["./todo"]
