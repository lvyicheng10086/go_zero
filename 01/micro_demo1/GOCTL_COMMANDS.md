# Goctl 常用指令速查手册

本文档整理了 `goctl` 在日常开发中的高频指令，涵盖 API、RPC、Model 及部署相关操作。

## 1. API 服务 (HTTP)

### 创建服务
初始化一个新的 API 服务项目。
```bash
# 注意：服务名不支持中划线，建议使用全小写
goctl api new <service_name>
# 示例
goctl api new my-service  # ❌ 错误：不支持中划线
goctl api new myservice   # ✅ 正确
```

### 生成/更新代码
编写好 `.api` 文件后，生成 Go 代码。
```bash
# 在当前目录下生成
goctl api go --api <xxx>.api --dir .

# 常用参数：
# --style gozero  : 文件命名风格 (gozero|go_zero|GoZero)
# --home <path>   : 指定模板路径 (用于自定义模板)
```

### 其它工具
```bash
# 格式化 api 文件
goctl api format --api <xxx>.api

# 生成 Swagger/OpenAPI 文档
goctl api plugin -plugin goctl-swagger="swagger -filename rest.swagger.json" -api <xxx>.api -dir .

# 生成 TypeScript 代码 (前端联调)
goctl api ts -api <xxx>.api -dir ./ts
```

## 2. RPC 服务 (gRPC)

### 创建服务
```bash
goctl rpc new <service_name>
```

### 生成代码 (Protoc 模式)
推荐使用 `protoc` 模式生成 RPC 代码。
```bash
# 生成 zrpc 代码，同时生成 pb 和 grpc 代码
goctl rpc protoc <xxx>.proto --go_out=. --go-grpc_out=. --zrpc_out=.

# 如果需要支持 validate 校验插件
goctl rpc protoc <xxx>.proto --go_out=. --go-grpc_out=. --zrpc_out=. --validate_out=lang=go:.
```

## 3. 数据模型 (Model)

### 从 SQL 文件生成
适用于先设计数据库表结构，导出 SQL 文件的场景。
```bash
# -c 表示开启缓存 (Cache)，生产环境建议开启
goctl model mysql ddl -src <xxx>.sql -dir ./internal/model -c
```

### 从数据库连接生成
适用于数据库已存在的场景。
```bash
goctl model mysql datasource -url="user:password@tcp(127.0.0.1:3306)/database" -table="*" -dir ./internal/model -c
```

## 4. 部署与工程化

### Docker
```bash
# 生成 Dockerfile
goctl docker -go <main_file>.go -exe <exe_name>
```

### Kubernetes
```bash
# 生成 K8s 部署文件
goctl kube deploy -name <service_name> -namespace <ns> -image <image_name> -o <output>.yaml -port <port>
```

## 5. 环境与维护

```bash
# 检查并安装依赖工具 (protoc, protoc-gen-go 等)
goctl env check --install --verbose --force

# 升级 goctl 到最新版
goctl upgrade

# 查看版本
goctl --version
```
