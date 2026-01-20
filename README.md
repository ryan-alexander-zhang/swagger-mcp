# Swagger MCP Server (Go)

该项目提供一个基于 Model Context Protocol (MCP) 的 Swagger/OpenAPI 工具服务，支持解析 JSON/YAML 格式的 Swagger 文档并向模型暴露接口列表与接口详情。

## 功能概览

- 解析 Swagger/OpenAPI 文档（JSON 或 YAML）。
- 通过 MCP `tools` 接口获取接口列表与详细信息（参数/请求体/响应/状态码）。
- 支持在 Docker 中启动 server。
- 提供 demo prompt 示例，便于快速验证。

## 目录结构（生产推荐布局）

```
.
├── cmd/
│   └── swagger-mcp-server/   # 可执行入口
├── internal/
│   ├── mcp/                  # MCP 协议与工具实现
│   └── swagger/              # Swagger/OpenAPI 解析
├── Dockerfile
├── go.mod
└── README.md
```

## 构建与运行

### 本地构建

```bash
go build -o swagger-mcp-server ./cmd/swagger-mcp-server
```

### 运行

```bash
./swagger-mcp-server --spec ./internal/swagger/testdata/simple.yaml
```

> 也可以使用环境变量 `SWAGGER_SPEC_PATH` 指定 OpenAPI 文件路径。

### Docker 运行

```bash
docker build -t swagger-mcp .

docker run --rm -i \
  -v $(pwd)/internal/swagger/testdata/simple.yaml:/app/spec.yaml \
  swagger-mcp --spec /app/spec.yaml
```

## MCP 工具说明

### 1) `swagger.list_endpoints`

列出 API 接口摘要信息。

**返回示例：**

```json
[
  {
    "method": "GET",
    "path": "/pets",
    "summary": "List pets",
    "operationId": "listPets"
  },
  {
    "method": "POST",
    "path": "/pets",
    "summary": "Create a pet",
    "operationId": "createPet"
  }
]
```

### 2) `swagger.get_endpoint_details`

获取单个接口的详细信息。

**输入参数：**

```json
{
  "method": "POST",
  "path": "/pets"
}
```

**返回内容：**

包含参数 schema、请求体 schema、响应 schema、状态码等信息。

## Demo Prompt 示例

以下示例可在支持 MCP 的客户端中使用（例如 Cursor/Claude Desktop/自定义客户端）：

```
你是一个 API 解析助手。请调用 MCP 工具 `swagger.list_endpoints`，列出所有接口后，
再对每个接口调用 `swagger.get_endpoint_details` 获取详细信息，
最后汇总输出接口的参数、请求体与响应信息。
```

## 测试

```bash
go test ./...
```

## 参考

- Swagger/OpenAPI 规范
- Model Context Protocol (MCP) 最新协议说明
