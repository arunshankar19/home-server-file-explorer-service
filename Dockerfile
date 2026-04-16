FROM golang:1.25.5 AS builder
WORKDIR /file-explorer
ENV GOPRIVATE=github.com/arunshankar19
COPY go.mod go.mod
COPY go.sum go.sum
RUN --mount=type=secret,id=netrc \
    cp /run/secrets/netrc ~/.netrc && \
    chmod 600 ~/.netrc && \
    go mod download
COPY . .
RUN GOOS=linux CGO_ENABLED=0 go build -o file-explorer-app ./app/

FROM alpine:3.22
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /file-explorer
COPY --chown=appuser:appgroup --from=builder /file-explorer/file-explorer-app .
USER appuser
CMD ["./file-explorer-app"]
