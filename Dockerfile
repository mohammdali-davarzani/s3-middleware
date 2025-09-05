FROM golang:1.22 AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /main .

RUN pwd && ls 

FROM debian:stable-slim 

WORKDIR /

COPY --from=build /app/docs ./docs

COPY --from=build /main /main

EXPOSE 8081

# USER nonroot:nonroot

CMD ["/main"]
