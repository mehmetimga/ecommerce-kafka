FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

# Copy shared library
COPY shared-library/ /shared-library/

# Copy service files
COPY services/stock-service/go.mod services/stock-service/go.sum* ./
RUN go mod download

COPY services/stock-service/ .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 3008

CMD ["./main"]