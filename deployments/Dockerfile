FROM golang:1.24-bookworm AS builder

WORKDIR /build

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o /tetris-server ./cmd/tetris-server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /tetris-server /tetris-server

EXPOSE 8080

ENTRYPOINT ["/tetris-server"]
