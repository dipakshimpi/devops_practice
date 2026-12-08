# stage 1 : Builder

FROM golang:1.25 AS builder 

WORKDIR /app

COPY main.go .

RUN go build -o myapp main.go 


#stage 2: runtime 


FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/myapp .

EXPOSE 8080

CMD ["./myapp"]
