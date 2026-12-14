FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bin/api ./cmd/api

FROM alpine:latest
RUN apk add --no-cache wget && adduser -D -u 1000 appuser
WORKDIR /app
COPY --from=build /bin/api /bin/api
COPY --from=build /app/migrations /migrations
COPY --from=build /app/seed /app/seed
USER appuser
EXPOSE 3030
ENTRYPOINT ["/bin/api"]
