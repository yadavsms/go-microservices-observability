FROM golang:1.25-alpine

WORKDIR /app

COPY shared/ shared/

COPY payment-service/ .

RUN sed -i 's|replace shared => ../shared|replace shared => ./shared|g' go.mod

RUN go mod download

RUN go build -o payment-service .

CMD ["./payment-service"]