FROM golang:1.27 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o artifact-cache ./cmd/server

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/artifact-cache .

EXPOSE 8080

CMD ["./artifact-cache"]
