FROM golang:1.27.3-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/weathermap .

FROM alpine:3.20
RUN adduser -D -H appuser
USER appuser
COPY --from=build /out/weathermap /weathermap
ARG APP_PORT=3000
EXPOSE ${APP_PORT}
ENTRYPOINT ["/weathermap"]
