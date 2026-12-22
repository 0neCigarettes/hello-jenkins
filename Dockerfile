FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /hello .

FROM alpine:3.20
RUN adduser -D -u 1001 appuser
COPY --from=build /hello /hello
USER appuser
EXPOSE 8080
CMD ["/hello"]
