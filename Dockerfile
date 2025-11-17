FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
WORKDIR /app/cmd/server
RUN go build -o /server

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /server /server
COPY uploads /app/uploads
EXPOSE 8080
ENV PORT=8080
CMD ["/server"]
