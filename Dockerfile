# Stage 1: Builder
FROM golang:latest AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o instapsyche .


FROM alpine:latest
WORKDIR /app


COPY --from=builder /app/instapsyche .
COPY --from=builder /app/assets ./assets

EXPOSE 8080
CMD ["./instapsyche"]