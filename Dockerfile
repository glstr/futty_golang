FROM golang:1.24-alpine

WORKDIR /app
COPY ./back_end/ ./
COPY ./data ./data
ENV GOPROXY https://goproxy.cn
RUN go build -o /snow .

EXPOSE 8882
CMD [ "/snow" ]
