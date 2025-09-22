FROM golang:1.25 AS setup
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM setup AS build-hc
COPY Makefile .
COPY cmd/healthcheck/ ./cmd/healthcheck/
ENV GOOS=linux
RUN make build_hc

FROM setup AS build-app
COPY Makefile .
COPY main.go .
COPY cmd/migrations/ ./cmd/migrations/
COPY pkg/ ./pkg/
COPY internal/ ./internal/
ENV GOOS=linux
RUN make build_main

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build-hc /app/dist/healthcheck ./healthcheck
COPY --from=build-app /app/dist/main ./main
EXPOSE 9000
ENTRYPOINT ["./main"]

