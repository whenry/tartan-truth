# ---- build stage ----
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Static binary; all web assets are embedded via go:embed.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tartan-truth .

# ---- run stage ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/tartan-truth /tartan-truth
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/tartan-truth"]
