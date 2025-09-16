# GoChat 测试客户端

这是一个用于测试 GoChat 服务器的客户端程序，可以模拟用户进行注册、登录和 WebSocket 消息收发。

## 功能特性

- ✅ 用户注册
- ✅ 用户登录  
- ✅ WebSocket 连接
- ✅ 消息发送和接收
- ✅ 交互式命令行界面
- ✅ 自动测试模式
- ✅ 支持 HTTPS/WSS 连接（跳过 TLS 验证）

## 编译和运行

### 编译
```bash
cd /home/jijuncheng/gochat/backend/test/client/chat
go build -o test_client test_client.go
```

### 运行

#### 交互式模式
```bash
./test_client
```

#### 自动测试模式
```bash
./test_client auto
```

#### 指定服务器地址
```bash
BASE_URL=https://your-server:8080 ./test_client
```

## 使用方法

### 交互式模式命令

1. **注册用户**
   ```
   register <telephone> <password> <nickname>
   ```
   示例：`register 13800138000 123456 testuser`

2. **登录**
   ```
   login <telephone> <password>
   ```
   示例：`login 13800138000 123456`

3. **连接 WebSocket**
   ```
   connect
   ```

4. **发送消息**
   ```
   send <receive_id> <message>
   ```
   示例：`send user-uuid-here Hello World!`

5. **退出**
   ```
   quit
   ```

### 自动测试模式

自动测试模式会：
1. 自动生成随机用户信息
2. 执行注册流程
3. 执行登录流程
4. 建立 WebSocket 连接
5. 发送测试消息
6. 等待用户按 Enter 退出

## 测试场景

### 基本功能测试
1. 启动服务器
2. 运行测试客户端
3. 注册新用户
4. 登录用户
5. 连接 WebSocket
6. 发送消息给自己（测试回显）

### 多用户测试
1. 启动多个客户端实例
2. 注册不同用户
3. 用户间互相发送消息
4. 验证消息传递

### 压力测试
1. 使用自动测试模式
2. 快速注册多个用户
3. 同时建立多个 WebSocket 连接
4. 发送大量消息

## 配置说明

### 环境变量
- `BASE_URL`: 服务器地址，默认为 `https://localhost:8080`

### 服务器要求
- 服务器必须支持 HTTPS
- WebSocket 端点：`/ws/login?client_id={uuid}`
- 注册端点：`POST /register`
- 登录端点：`POST /login`

## 注意事项

1. 测试客户端会跳过 TLS 证书验证，仅用于测试环境
2. 验证码固定为 "123456"，需要服务器端相应配置
3. 消息类型固定为 0（文本消息）
4. 客户端会自动处理 WebSocket 连接断开和重连

## 故障排除

### 常见问题

1. **连接失败**
   - 检查服务器是否运行
   - 检查 BASE_URL 是否正确
   - 检查防火墙设置

2. **注册失败**
   - 检查手机号是否已存在
   - 检查验证码是否正确

3. **WebSocket 连接失败**
   - 确保用户已登录
   - 检查 client_id 是否正确

4. **消息发送失败**
   - 确保 WebSocket 已连接
   - 检查接收者 ID 是否存在

## 扩展功能

可以根据需要扩展以下功能：
- 文件消息发送
- 群组消息
- 消息历史查询
- 用户状态管理
- 断线重连机制
