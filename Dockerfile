ARG GO_VERSION
FROM golang:${GO_VERSION} AS setup
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
RUN curl https://mise.run | sh
ENV PATH="/root/.local/bin:${PATH}"

FROM setup AS build-hc
COPY mise.toml .
COPY ./server/cmd/healthcheck/ ./server/cmd/healthcheck/
ENV GOOS=linux
RUN mise trust . && mise run build-healthcheck

FROM setup AS build-app
COPY mise.toml .
COPY ./server/main.go ./server/main.go
COPY ./server/cmd/migrations/ ./server/cmd/migrations/
COPY ./server/pkg/ ./server/pkg/
COPY ./server/internal/ ./server/internal/
ENV GOOS=linux
RUN mise trust . && mise run build-main

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build-hc /app/dist/healthcheck ./healthcheck
COPY --from=build-app /app/dist/main ./main
EXPOSE 9000
ENTRYPOINT ["./main"]

