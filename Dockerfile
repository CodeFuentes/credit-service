FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/credit-service ./cmd/api

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/credit-service /credit-service
EXPOSE 8080 6060
ENTRYPOINT ["/credit-service"]
