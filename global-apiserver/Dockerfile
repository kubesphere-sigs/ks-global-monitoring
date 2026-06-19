FROM golang:1.24-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /global-apiserver ./cmd/global-apiserver/

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /global-apiserver /usr/local/bin/global-apiserver
EXPOSE 8080
ENTRYPOINT ["global-apiserver"]
