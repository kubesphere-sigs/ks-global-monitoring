FROM golang:1.24-alpine AS builder
WORKDIR /build
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /mock-prometheus ./main.go

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /mock-prometheus /usr/local/bin/mock-prometheus
EXPOSE 9090
ENTRYPOINT ["mock-prometheus"]
