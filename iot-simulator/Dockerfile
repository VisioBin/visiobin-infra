FROM golang:1.21-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /simulator .

FROM alpine:latest
WORKDIR /app
COPY --from=build /simulator .
ENTRYPOINT ["/app/simulator"]
