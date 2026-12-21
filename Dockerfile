FROM golang:1.27.3 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server .

FROM alpine:3.20
RUN adduser -D app
COPY --from=build /out/server /app/server
EXPOSE 8080
USER app
ENTRYPOINT ["/app/server"]