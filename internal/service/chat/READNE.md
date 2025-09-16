# Websocket chat server

## 通信过程

客户端建立ws连接 + 服务器心跳维持

服务器为每一个ws连接配置一个client 并连接到websocket服务器

发送固定格式的数据
