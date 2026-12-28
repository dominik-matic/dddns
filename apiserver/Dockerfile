# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.24.5 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags "-s -w" -o /server ./cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /server /server
EXPOSE 53530
USER nonroot:nonroot
ENTRYPOINT ["/server"]
