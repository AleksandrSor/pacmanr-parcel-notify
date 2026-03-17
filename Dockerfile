FROM golang:1.21-alpine3.18 AS build

WORKDIR /src

COPY . .

RUN go mod tidy -e

RUN go build -o ./publish/run

##
## Deploy
##
FROM alpine:3.18
WORKDIR /app

COPY --from=build /src/publish /app

## USER nonroot:nonroot

ENTRYPOINT ["/app/run"]
