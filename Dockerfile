# Jõuluvana.tv
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/jouluvana-web ./cmd/web

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app
COPY --from=build /out/jouluvana-web /app/jouluvana-web
ENV HOST=0.0.0.0
ENV PORT=5032
ENV DATA_DIR=/data
ENV TZ=Europe/Tallinn
ENV LIVEAVATAR_SANDBOX=1
VOLUME /data
EXPOSE 5032
CMD ["/app/jouluvana-web"]
