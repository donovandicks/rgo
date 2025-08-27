FROM golang:1.25 AS setup
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM setup AS build-hc
COPY cmd/healthcheck/ ./cmd/healthcheck/
ENV GOOS=linux \
    CGO_ENABLED=0 \
    GOEXPERIMENT=jsonv2,greenteagc
RUN go build -ldflags="-s -w" -o ./healthcheck ./cmd/healthcheck/

FROM setup AS build-app
COPY main.go .
COPY pkg/ ./pkg/
COPY internal/ ./internal/
ENV GOOS=linux \
    CGO_ENABLED=0 \
    GOEXPERIMENT=jsonv2,greenteagc
RUN go build -ldflags="-s -w" -o ./main .

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build-hc /app/healthcheck ./healthcheck
COPY --from=build-app /app/main ./main
EXPOSE 9000
ENTRYPOINT ["./main"]

