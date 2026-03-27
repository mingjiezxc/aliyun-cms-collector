FROM alpine
WORKDIR /app

COPY aliyun-collection ./
COPY config.yml ./



ENTRYPOINT ["sh","-c","./aliyun-collection"]
