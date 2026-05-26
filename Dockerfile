FROM golang:1.22-alpine

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd

RUN adduser -D -g '' appuser
USER appuser

EXPOSE 8080

CMD ["./main"]
