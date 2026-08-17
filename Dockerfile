FROM golang:1.24-alpine AS compiler
WORKDIR /workspace
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -o /studio-api ./cmd/server
FROM alpine:3.21
RUN adduser -D -u 10001 studio
USER studio
COPY --from=compiler /studio-api /studio-api
EXPOSE 8080
CMD ["/studio-api"]
