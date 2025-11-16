FROM golang:1.25 AS setup
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
RUN curl https://mise.run | sh
ENV PATH="/root/.local/bin:${PATH}"

FROM setup AS build-hc
COPY mise.toml .
COPY cmd/healthcheck/ ./cmd/healthcheck/
ENV GOOS=linux
RUN mise trust . && mise run build_healthcheck

FROM setup AS build-app
COPY mise.toml .
COPY main.go .
COPY cmd/migrations/ ./cmd/migrations/
COPY pkg/ ./pkg/
COPY internal/ ./internal/
ENV GOOS=linux
RUN mise trust . && mise run build_main

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build-hc /app/dist/healthcheck ./healthcheck
COPY --from=build-app /app/dist/main ./main
EXPOSE 9000
ENTRYPOINT ["./main"]

