FROM golang:1.21 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o alert-aggregator cmd/aggregator/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/alert-aggregator .
COPY --from=builder /app/configs ./configs
ENV TZ=Asia/Shanghai
CMD ["./alert-aggregator"]
