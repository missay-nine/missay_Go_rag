# GoRAG 面试助手

一个基于 **Go + Gin + DashScope（阿里百炼）** 的轻量级本地 RAG 问答仓库。

这个项目的目标很直接：  
把你上传的 `.md` / `.txt` 文档，变成一个可以**检索、提问、返回答案和引用片段**的小型知识库系统。

它当前更适合：

- 本地知识库问答
- 面试资料整理与提问
- 项目文档检索
- 个人笔记问答
- RAG 学习 / 演示 / 二次开发

---

## 1. 仓库介绍

这个仓库当前是一个 **Go 编写的 RAG Demo / MVP 项目**，同时已经开始往“适合后端面试展示”的方向升级。

它提供了一套完整但足够轻量的流程：

1. 上传文档
2. 解析文档内容
3. 按规则切块
4. 调用 embedding 模型生成向量
5. 将向量保存到本地向量库
6. 用户提问时先检索相关片段
7. 再把检索结果交给大模型生成回答
8. 最后返回答案和来源片段

你可以把它理解成一个：

> **适合本地跑通、方便继续改造的 Go 版 RAG 问答后端仓库**

---

## 2. 这个仓库有什么用

这个仓库的核心用途，是把“静态文档”变成“可对话知识库”。

### 常见用途

- **面试助手**  
  上传八股文、项目经验、技术笔记，然后围绕这些资料提问。

- **团队知识库原型**  
  把团队内部的 Markdown / 文本资料接进来，快速做一个问答原型。

- **个人文档检索系统**  
  用来问自己的学习笔记、产品说明、设计记录、开发文档。

- **RAG 技术验证**
  用来测试切块、召回、Prompt、相似度阈值这些 RAG 基础策略。

- **二次开发底座**
  如果你后面要接：
  - 数据库
  - 云存储
  - 更复杂的权限系统
  - 多用户系统
  - 更强的前端界面  
  这个仓库可以作为起点继续扩展。

---

## 3. 技术栈

### 后端

- **Go 1.24+**
- **Gin**：HTTP 服务与路由
- **可选 MySQL**：用户与文档元数据存储
- **可选 JWT 鉴权**：注册 / 登录 / 用户隔离

### RAG 能力

- **DashScope Compatible Mode API**
  - embedding：文本向量化
  - chat completion：基于检索结果生成回答

### 存储

- **本地文件存储**：保存上传的原始文档
- **本地 JSON 元数据仓库**：默认文档信息存储
- **MySQL 元数据仓库**：升级模式下保存用户 / 文档信息
- **本地 JSON 向量仓库**：保存文档切块和向量

### 前端

- **原生 HTML + JavaScript 单页**

### 工程化

- **PowerShell 脚本**：启动 / 检查 / 构建
- **Makefile**：常用命令入口
- **Docker**：容器化运行
- **GitHub Actions**：基础 CI 配置（已补好，但你现在可先不使用）

---

## 4. 核心功能

当前版本支持：

- 用户注册 / 登录 / 获取当前用户（开启鉴权模式后）
- 上传 `.md` / `.txt` 文档
- 解析 Markdown / 纯文本
- 按片段切块
- 调用 embedding 接口完成向量化
- 基于本地向量库做 TopK 检索
- 根据相似度阈值过滤低质量召回
- 文档按用户隔离访问（开启鉴权模式后）
- 调用 LLM 生成回答
- 返回回答和来源片段
- 删除文档及其相关元数据 / 向量数据

> 当前项目仍偏 MVP，但已经具备本地可跑、可测、可继续迭代的基础结构。

---

## 5. 适用场景

这个仓库适合以下几类人：

- 想学习 RAG 基础流程的人
- 想快速做一个本地问答知识库的人
- 想用 Go 写后端、接百炼模型的人
- 想在现有基础上继续做业务化改造的人

如果你要做的是：

- 企业级高并发生产系统
- 完整权限体系
- 多租户 SaaS
- 分布式向量数据库
- 大规模文档处理平台

那这个仓库更适合作为 **原型 / 起点**，不是终态。

---

## 6. 整体流程

```text
上传文档
  -> 文档解析
  -> 文本切块
  -> Embedding 向量化
  -> 本地向量存储
  -> 用户提问
  -> Query 向量化
  -> 相似度检索
  -> Prompt 拼装
  -> LLM 生成回答
  -> 返回答案 + 来源片段
```

开启鉴权升级模式后，还会变成：

```text
用户注册 / 登录
  -> 获取 JWT
  -> 携带 Token 上传文档
  -> 文档绑定 user_id
  -> 提问时仅检索当前用户文档
```

---

## 7. 目录结构

```text
.
├─ .github/workflows/      # CI
├─ config/                 # 环境变量加载与配置校验
├─ data/                   # 运行时数据目录（文档、metadata、vectors）
├─ internal/
│  ├─ apperr/              # 统一业务错误类型
│  ├─ authctx/             # 认证上下文
│  ├─ document/            # 文档解析
│  ├─ handler/             # HTTP handler
│  ├─ middleware/          # 中间件
│  ├─ model/               # 领域模型
│  ├─ ports/               # 接口定义
│  ├─ rag/                 # chunk / prompt / embedding / llm
│  ├─ security/            # JWT / 密码加密
│  ├─ service/             # 应用服务
│  └─ store/               # 本地文件 / metadata / vector 存储
├─ migrations/             # MySQL 初始化脚本
├─ scripts/                # PowerShell 启动/检查/构建脚本
├─ web/                    # 前端单页
├─ Dockerfile              # 容器构建
├─ Makefile                # 常用命令入口
├─ main.go                 # 程序入口
└─ 改善计划.md              # 分批次优化计划
```

---

## 8. 环境要求

- Go 1.24+
- 一个可用的 DashScope / 阿里百炼 API Key
- 如果要容器化运行：Docker

---

## 9. 配置方式

项目通过环境变量读取配置。

### 必填

```powershell
$env:DASHSCOPE_API_KEY="你的百炼Key"
```

### 可选配置

| 环境变量 | 默认值 | 说明 |
|---|---:|---|
| `APP_HTTP_PORT` | `8080` | HTTP 服务端口 |
| `APP_AUTH_ENABLED` | `false` | 是否开启 JWT 鉴权模式 |
| `APP_JWT_SECRET` | - | 鉴权模式下必填的 JWT 密钥 |
| `APP_JWT_ISSUER` | `missay_Go_rag` | JWT issuer |
| `APP_JWT_TTL_HOURS` | `72` | JWT 过期时长（小时） |
| `DASHSCOPE_BASE_URL` | `https://dashscope.aliyuncs.com/compatible-mode/v1` | DashScope 兼容接口地址 |
| `DASHSCOPE_EMBEDDING_MODEL` | `text-embedding-v3` | embedding 模型 |
| `DASHSCOPE_CHAT_MODEL` | `qwen-plus` | chat 模型 |
| `DATA_DIR` | `data` | 数据根目录 |
| `DATA_DOCS_DIR` | `data/docs` | 上传文档保存目录 |
| `DATA_METADATA_PATH` | `data/metadata/documents.json` | 文档元数据文件 |
| `DB_DRIVER` | `mysql` | 当前数据库驱动 |
| `DB_DSN` | - | MySQL 连接串，开启鉴权模式时必填 |
| `DB_AUTO_MIGRATE` | `true` | 启动时自动建表 |
| `DB_MAX_OPEN_CONNS` | `10` | DB 最大连接数 |
| `DB_MAX_IDLE_CONNS` | `5` | DB 最大空闲连接数 |
| `DB_CONN_MAX_LIFETIME_MIN` | `30` | DB 连接最长存活时间（分钟） |
| `RAG_TOP_K` | `5` | 检索返回片段数 |
| `RAG_MIN_SCORE` | `0.15` | 检索最小相似度阈值 |
| `RAG_CHUNK_SIZE` | `300` | 切块大小（按 rune 近似） |
| `RAG_CHUNK_OVERLAP` | `50` | 相邻切块重叠长度 |
| `HTTP_TIMEOUT_SEC` | `30` | 外部 API 请求超时秒数 |
| `GIN_MODE` | `debug` | Gin 运行模式，生产环境建议设为 `release` |

你也可以参考仓库里的 `.env.example` 自行配置。

> 注意：当前项目**不会自动读取 `.env` 文件**，仍需你自己在终端导入环境变量，或通过 IDE / Docker / 系统环境变量注入。

---

## 10. 本地启动

### 方式一：直接运行

```powershell
$env:DASHSCOPE_API_KEY="你的百炼Key"
go run .
```

### 方式二：使用 PowerShell 脚本

```powershell
$env:DASHSCOPE_API_KEY="你的百炼Key"
.\scripts\run.ps1
```

也可以带参数覆盖：

```powershell
.\scripts\run.ps1 -Port 8090 -ChatModel qwen-plus
```

### 开启 MySQL + JWT 鉴权模式

```powershell
$env:DASHSCOPE_API_KEY="你的百炼Key"
$env:APP_AUTH_ENABLED="true"
$env:APP_JWT_SECRET="replace-with-a-strong-secret"
$env:DB_DSN="user:pass@tcp(127.0.0.1:3306)/gorag?charset=utf8mb4&parseTime=true&loc=Local"
go run .
```

启动后访问：

- 首页：`http://localhost:8080/`
- 健康检查：`http://localhost:8080/healthz`

---

## 11. API 快速示例

### 注册

```powershell
curl -X POST "http://localhost:8080/api/auth/register" `
  -H "Content-Type: application/json" `
  -d "{\"username\":\"alice\",\"email\":\"alice@example.com\",\"password\":\"secret123\"}"
```

### 登录

```powershell
curl -X POST "http://localhost:8080/api/auth/login" `
  -H "Content-Type: application/json" `
  -d "{\"identifier\":\"alice@example.com\",\"password\":\"secret123\"}"
```

> 当 `APP_AUTH_ENABLED=true` 时，下面的文档和问答接口都需要携带 `Authorization: Bearer <token>`。

### 上传文档

```powershell
curl -X POST "http://localhost:8080/api/documents/upload" `
  -H "Authorization: Bearer <token>" `
  -F "file=@data/example.md"
```

### 获取文档列表

```powershell
curl "http://localhost:8080/api/documents" `
  -H "Authorization: Bearer <token>"
```

### 提问

```powershell
curl -X POST "http://localhost:8080/api/ask" `
  -H "Authorization: Bearer <token>" `
  -H "Content-Type: application/json" `
  -d "{\"question\":\"Go 语言的 GMP 调度模型是什么？\"}"
```

### 删除文档

```powershell
curl -X DELETE "http://localhost:8080/api/documents/<document-id>" `
  -H "Authorization: Bearer <token>"
```

---

## 12. 开发命令

### PowerShell

```powershell
.\scripts\check.ps1      # go test + go vet
.\scripts\build.ps1      # 构建 bin/gorag.exe
.\scripts\run.ps1        # 启动服务
```

### Makefile

```bash
make test
make vet
make check
make build
make run
make docker-build
```

---

## 13. Docker 运行

### 构建镜像

```powershell
docker build -t missay-go-rag .
```

### 运行容器

```powershell
docker run --rm -p 8080:8080 `
  -e DASHSCOPE_API_KEY=你的百炼Key `
  -e DASHSCOPE_CHAT_MODEL=qwen-plus `
  -v ${PWD}\\data:/app/data `
  missay-go-rag
```

容器内默认：

- 监听端口：`8080`
- 数据目录：`/app/data`
- `GIN_MODE=release`

---

## 14. 当前已完成的关键优化

- 修复前端页面与脚本错误
- 统一前后端 JSON 字段命名
- 增加统一业务错误类型与状态码映射
- 增加上传失败回滚逻辑
- 本地 JSON 存储兼容 UTF-8 BOM
- 向量存储写入改为“先持久化成功，再更新内存”
- 增加 service / handler / store / parser / chunker / prompt 的基础测试
- 增加 `RAG_MIN_SCORE` 配置，减少低相关内容进入 prompt
- 改进 Markdown `# / ## / ###` 标题解析
- 让 chunk size / overlap 语义更直观
- 增加启动/检查/构建脚本
- 增加 Dockerfile 与 `.dockerignore`
- 增加 GitHub Actions CI 配置
- 增加可选 MySQL 存储、JWT 鉴权与用户隔离基础能力

---

## 15. 后续规划

按这个顺序做日常回归：

1. `.\scripts\check.ps1`
2. 启动服务
3. 上传一份 `.md`
4. 查看 `/api/documents`
5. 提一个明显能命中的问题
6. 再提一个明显不相关的问题，观察 `RAG_MIN_SCORE` 效果

后面还要继续完善，优先考虑：

- `改善计划.md`
- `main.go`
- `internal/service/document.go`
- `internal/service/qa.go`
- `internal/rag/*`
