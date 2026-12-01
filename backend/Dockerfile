# syntax=docker/dockerfile:1

FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ragdesk ./cmd/ragdesk

FROM gcr.io/distroless/static-debian12:nonroot AS ragdesk
WORKDIR /
COPY --from=build /out/ragdesk /ragdesk
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/ragdesk"]
CMD ["serve"]

# Keep named targets for compose compatibility.
FROM ragdesk AS api
CMD ["serve"]

FROM ragdesk AS worker
CMD ["worker"]
