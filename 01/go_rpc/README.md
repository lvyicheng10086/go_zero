# go-zero gRPC 示例项目

这是一个基于 [go-zero](https://github.com/zeromicro/go-zero) 框架的简单 gRPC 客户端/服务端示例。本项目旨在帮助你理解 go-zero 中 gRPC 服务的构建、运行和调用流程。

## 目录结构

```text
go_rpc/
├── greet.proto         # Protobuf 服务定义文件
├── grpc-client/        # gRPC 客户端代码
│   ├── client.go       # 客户端入口
│   └── greet/          # 生成的 pb 代码 (客户端用)
└── grpc-server/        # gRPC 服务端代码 (go-zero 生成)
    ├── etc/            # 配置文件
    ├── greet/          # 生成的 pb 代码 (服务端用)
    ├── internal/       # 内部逻辑
    │   ├── config/     # 配置加载
    │   ├── logic/      # 业务逻辑 (主要代码写在这里)
    │   ├── server/     # gRPC server 实现
    │   └── svc/        # 服务上下文 (依赖注入)
    └── greet.go        # 服务端入口
```

## 快速开始

### 1. 启动服务端 (Server)

服务端监听在 `8080` 端口。

打开终端，进入 `grpc-server` 目录：

```bash
cd grpc-server
go mod tidy
go run greet.go
```

当看到终端输出 `Starting rpc server at 0.0.0.0:8080...` 即表示服务端启动成功。

### 2. 运行客户端 (Client)

客户端会连接本地 8080 端口并发送 Ping 请求。

打开一个新的终端窗口，进入 `grpc-client` 目录：

```bash
cd grpc-client
go mod tidy
go run client.go
```

**预期输出:**
```text
pong:""
```
*(注意：因为当前服务端逻辑尚未实现，默认返回空字符串)*

## 核心概念解析

### 1. Protobuf 定义 (`greet.proto`)
这是 gRPC 的核心，定义了服务接口 `Greet` 和方法 `Ping`，以及传输的数据结构。
```protobuf
service Greet {
  rpc Ping(Request) returns(Response);
}
```

### 2. 服务端逻辑 (`PingLogic`)
**文件位置:** `grpc-server/internal/logic/pinglogic.go`

这是你主要写业务代码的地方。`go-zero` 已经为你自动生成了框架代码，你只需要在 `Ping` 方法中填充逻辑。

**当前代码:**
```go
func (l *PingLogic) Ping(in *greet.Request) (*greet.Response, error) {
    // todo: add your logic here and delete this line
    return &greet.Response{}, nil
}
```

### 3. 动手试一试：修改业务逻辑

让我们修改服务端代码，让它返回更有意义的数据。

1.  打开 `grpc-server/internal/logic/pinglogic.go`
2.  修改 `Ping` 方法如下：

```go
func (l *PingLogic) Ping(in *greet.Request) (*greet.Response, error) {
    // 获取客户端发来的 Ping 字段，并拼接字符串返回
    return &greet.Response{
        Pong: "Hello " + in.Ping + ", from go-zero server!",
    }, nil
}
```

3.  按 `Ctrl+C` 停止服务端，然后重新运行 `go run greet.go`。
4.  再次运行客户端 `go run client.go`，你应该能看到类似以下的输出：

```text
pong:"Hello ping, from go-zero server!"
```

### 4. 服务上下文 (`ServiceContext`)
**文件位置:** `grpc-server/internal/svc/servicecontext.go`

用于管理全局资源（如数据库连接、Redis、其他 RPC 客户端等）。
*   **依赖注入**: 在 `ServiceContext` 中初始化资源。
*   **使用**: 在 `Logic` 中可以通过 `l.svcCtx` 访问这些资源。

### 5. 客户端调用 (`Client`)
**文件位置:** `grpc-client/client.go`

使用标准 gRPC 库连接服务端。
```go
// 1. 建立连接
conn, err := grpc.NewClient("127.0.0.1:8080", ...)

// 2. 创建客户端存根
client := greet.NewGreetClient(conn)

// 3. 发起调用
resp, err := client.Ping(context.Background(), &greet.Request{Ping: "ping"})
```

## 进阶提示

如果你修改了 `greet.proto` 文件（例如增加了新的方法），你需要使用 `goctl` 重新生成代码：

```bash
# 在 go_rpc 目录下执行
goctl rpc protoc greet.proto --go_out=./grpc-server --go-grpc_out=./grpc-server --zrpc_out=./grpc-server
```

---
祝你 go-zero 学习愉快！
