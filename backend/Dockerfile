FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN go test ./... && go build -o /api .
FROM alpine:3.22
COPY --from=build /api /api
USER nobody
ENTRYPOINT ["/api"]

