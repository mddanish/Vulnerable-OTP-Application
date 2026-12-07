FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /vulnotp .

FROM gcr.io/distroless/static-debian12
WORKDIR /data
COPY --from=build /vulnotp /vulnotp
EXPOSE 8080
# Binds to all interfaces inside the container; publish with -p 127.0.0.1:8080:8080.
ENTRYPOINT ["/vulnotp", "-addr", "0.0.0.0:8080", "-db", "/data/vulnotp.db"]
