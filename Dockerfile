FROM golang:1.25-alpine AS build

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o event-booker ./cmd/event-booker
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o migrate ./cmd/migration


FROM alpine:3.19

WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=build /src/event-booker /app/event-booker
COPY --from=build /src/migrate /app/migrate
COPY --from=build /src/migrations /app/migrations
COPY --from=build /src/config /app/config
COPY --from=build /src/web /app/web

EXPOSE 8099
