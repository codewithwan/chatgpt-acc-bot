FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o /out/bot-app .

FROM mcr.microsoft.com/playwright:v1.49.0-jammy

WORKDIR /app

COPY --from=builder /out/bot-app /app/bot-app

CMD ["./bot-app"]
