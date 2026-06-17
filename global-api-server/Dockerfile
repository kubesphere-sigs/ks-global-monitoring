FROM golang:1.24-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /global-api-server ./cmd/global-api-server/

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /global-api-server /usr/local/bin/global-api-server
EXPOSE 8080
ENTRYPOINT ["global-api-server"]
