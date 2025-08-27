FROM golang:1.25 AS setup
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM setup AS build-hc
COPY cmd/healthcheck/ ./cmd/healthcheck/
RUN \
  GOEXPERIMENT=jsonv2 \
  GOEXPERIMENT=greenteagc \
  CGO_ENABLED=0 \
  GOOS=linux \
  go build -o ./healthcheck ./cmd/healthcheck/

FROM setup AS build-app
COPY main.go .
COPY pkg/ ./pkg/
RUN \
  GOEXPERIMENT=jsonv2 \
  GOEXPERIMENT=greenteagc \
  CGO_ENABLED=0 \
  GOOS=linux \
  go build -o ./main .

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build-hc /app/healthcheck ./healthcheck
COPY --from=build-app /app/main ./main
EXPOSE 9000
ENTRYPOINT ["./main"]

