# micro_demo1 项目结构说明

本文件描述了 go-zero 生成的 API 服务项目结构及其各目录的用途。

```text
. (项目根目录)
│  go.mod                   # Go 模块定义文件，管理依赖
│  go.sum                   # 依赖包的版本校验锁文件
│  microdemo1.go            # [入口] 主程序入口文件 (main 函数所在)，负责启动服务
│  micro_demo1.api          # [定义] API 描述文件 (DSL)，用于定义路由、请求/响应结构体
│  
├─etc                       # [配置] 配置文件目录
│      microdemo1-api.yaml  # 具体的配置文件 (YAML 格式)，定义监听端口、数据库连接等
│      
└─internal                  # [内部] 业务逻辑代码目录 (仅限本项目内部引用)
    ├─config
    │      config.go        # [配置模型] 配置文件的 Go 结构体映射，与 yaml 文件对应
    │
    ├─handler
    │      microdemo1handler.go # [控制层] 处理 HTTP 请求，解析参数并调用 Logic
    │      routes.go            # [路由] 注册路由路径与 Handler 的对应关系
    │
    ├─logic
    │      microdemo1logic.go   # [业务层] 核心业务逻辑实现 (Service)，处理具体功能
    │
    ├─svc
    │      servicecontext.go    # [上下文] 依赖注入容器 (ServiceContext)，管理 DB、Redis 等资源连接
    │
    └─types
            types.go            # [模型] 由 .api 文件生成的请求 (Request) 和响应 (Response) 结构体
```

## 核心开发流程

1.  **定义接口**：
    修改 `micro_demo1.api` 文件，定义新的路由或修改现有结构。

2.  **生成代码**：
    运行以下命令更新 Go 代码：
    ```bash
    goctl api go -api micro_demo1.api -dir .
    ```

3.  **写业务**：
    在 `internal/logic/` 目录下编写具体的业务逻辑代码（例如 `microdemo1logic.go`）。

4.  **改配置**：
    在 `etc/microdemo1-api.yaml` 中添加配置项，并在 `internal/config/config.go` 中添加对应的 Go 结构体字段。
