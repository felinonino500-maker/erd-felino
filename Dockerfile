FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/erdstudio ./cmd/devserver

FROM alpine:3.21
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=build /out/erdstudio /app/erdstudio
COPY public /app/public
USER app
ENV PORT=3000
EXPOSE 3000
ENTRYPOINT ["/app/erdstudio"]
