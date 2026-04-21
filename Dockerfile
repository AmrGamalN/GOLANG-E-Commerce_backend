FROM golang:1.25

WORKDIR /app

COPY go.mod ./

RUN go mod tidy

COPY src .

EXPOSE 3000

ENTRYPOINT ["go", "run"]
CMD ["./src/main.go"]