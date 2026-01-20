FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . ./
RUN CGO_ENABLED=0 go build -o /out/swagger-mcp-server ./cmd/swagger-mcp-server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/swagger-mcp-server /app/swagger-mcp-server
ENTRYPOINT ["/app/swagger-mcp-server"]
