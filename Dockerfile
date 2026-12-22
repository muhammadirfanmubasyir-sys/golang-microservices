FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/service ./cmd/${SERVICE}

FROM alpine:3.20
RUN apk --no-cache add ca-certificates && adduser -D -H app
USER app
COPY --from=build /app/service /service
EXPOSE 8080
ENTRYPOINT ["/service"]
