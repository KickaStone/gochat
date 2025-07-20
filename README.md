# gochat


## 自签名证书

在项目根目录下

```shell
mkdir cert && cd cert
openssl req -x509 -newkey rsa:4096 -keyout chat.example.com.key -out chat.example.com.crt -days 365 -nodes -subj "/C=CN/ST=State/L=City/O=Organization/OU=Unit/CN=chat.example.com"
```

## 使用docker启动

```shell
./build-docker-dev.sh build
./build-docekr-dev.sh dev
```