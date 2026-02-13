# syntax=docker/dockerfile:1
FROM golang:1.25.7-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/shortener ./cmd/url-shortener

FROM gcr.io/distroless/static-debian12:nonroot
ENV ADDR=:8080
COPY --from=build /out/shortener /shortener
ENTRYPOINT ["/shortener"]