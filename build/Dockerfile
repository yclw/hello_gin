FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY app .
COPY config ./config

EXPOSE 8080

CMD ["./app"]
