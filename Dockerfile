FROM golang:1.22-alpine AS build
WORKDIR /src
COPY ./src ./src
WORKDIR /src/src
RUN go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/app /app/app
EXPOSE 31337
USER 65532:65532
ENTRYPOINT ["/app/app"]
