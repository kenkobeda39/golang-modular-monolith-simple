# Stage 1: Build binary
FROM golang:1.26.2-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o product-service ./cmd/main.go

# Stage 2: Run dengan image minimalis alpine
FROM alpine:3.20

WORKDIR /app

# ---- KUNCI PENYELESAIAN: Install tzdata di Alpine ----
RUN apk --no-cache add tzdata

COPY --from=builder /app/product-service .

EXPOSE 8081

CMD ["./product-service"]