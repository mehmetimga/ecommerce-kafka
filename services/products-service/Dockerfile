FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Copy shared library
COPY shared-library/ /shared-library/

# Copy service files
COPY services/products-service/go.mod services/products-service/go.sum* ./
RUN go mod download

COPY services/products-service/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 3009

CMD ["./main"]