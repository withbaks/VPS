FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /model-stub .

FROM alpine:3.20
RUN apk add --no-cache curl
COPY --from=build /model-stub /model-stub
ENV PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=2s --retries=5 \
  CMD curl -fsS http://127.0.0.1:8080/health || exit 1
CMD ["/model-stub"]
