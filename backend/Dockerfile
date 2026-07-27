FROM golang:alpine

RUN go install github.com/air-verse/air@latest
RUN go install github.com/bufbuild/buf/cmd/buf@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["air", "-c", ".air.toml"]
