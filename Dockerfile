FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .

RUN go build -o queueserver


FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/queueserver .

EXPOSE 8183

CMD ["./queueserver", "8183"]