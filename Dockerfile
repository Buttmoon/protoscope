FROM golang:1.26-alpine AS build
ENV GOTOOLCHAIN=go1.26.12
WORKDIR /src
COPY go.mod go.sum ./
COPY *.go ./
COPY proto ./proto
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags='-s -w' -o /out/protoscope .

FROM alpine:3.23
RUN adduser -D -H appuser && mkdir -p /data && chown -R appuser:appuser /data
USER appuser
COPY --from=build /out/protoscope /usr/local/bin/protoscope
EXPOSE 8080 1502 9000 9100/udp 1883 7070
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/protoscope"]
