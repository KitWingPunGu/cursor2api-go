# Cursor2API Go版本 - 完整使用手册

🚀 将Cursor Web转换为OpenAI兼容API的Go服务

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

---

## 📋 目录

- [特性](#特性)
- [支持的模型](#支持的模型)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [API使用](#api使用)
- [编辑器集成](#编辑器集成)
- [Token FAQ](#token-faq)
- [网络问题](#网络问题)
- [如何获取SCRIPT_URL](#如何获取script_url)
- [故障排除](#故障排除)
- [项目结构](#项目结构)
- [开发贡献](#开发贡献)

---

## 特性

- ✅ 完全兼容OpenAI API格式
- ✅ 支持流式和非流式响应  
- ✅ 支持24+先进AI模型
- ✅ **无需Cursor Token或账号**
- ✅ 高性能Go实现
- ✅ 自动处理认证
- ✅ 内置Web文档界面

---

## 支持的模型

| 系列 | 模型 |
|------|------|
| **GPT** | gpt-5, gpt-5-codex, gpt-5-mini, gpt-5-nano, gpt-4.1, gpt-4o |
| **Claude** | claude-3.5-sonnet, claude-3.5-haiku, claude-3.7-sonnet, claude-4-sonnet, claude-4.5-sonnet, claude-4-opus, claude-4.1-opus |
| **Gemini** | gemini-2.5-pro, gemini-2.5-flash |
| **O系列** | o3, o4-mini |
| **DeepSeek** | deepseek-r1, deepseek-v3.1 |
| **Grok** | grok-3, grok-3-mini, grok-4 |
| **其他** | kimi-k2-instruct, code-supernova-1-million |

---

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+

### 一分钟启动

```bash
# 1. 克隆项目
git clone https://github.com/libaxuan/cursor2api-go.git
cd cursor2api-go

# 2. 安装依赖
go mod download

# 3. 启动服务
go run main.go
```

服务将在 **http://localhost:8002** 启动！

### 使用启动脚本

**Windows**:
```cmd
start-go.bat          # GBK编码（推荐）
start-go-utf8.bat     # UTF-8终端
start-with-proxy.bat  # 带代理启动
```

**Linux/macOS**:
```bash
chmod +x start.sh
./start.sh
```

---

## 配置说明

### 最小配置（.env）

```env
PORT=8002
API_KEY=0000
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js
```

### 完整配置示例

```env
# 服务器配置
PORT=8002
DEBUG=false

# API配置
API_KEY=0000
MODELS=gpt-5,gpt-4o,claude-3.5-sonnet,gemini-2.5-pro
SYSTEM_PROMPT_INJECT=

# 请求配置
TIMEOUT=30
MAX_INPUT_LENGTH=200000
USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36

# Cursor配置
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js
UNMASKED_VENDOR_WEBGL=Google Inc. (Intel)
UNMASKED_RENDERER_WEBGL=ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)
```

### 重要说明

#### ❓ 需要Cursor Token吗？

**❌ 不需要！** 本项目特点：

- 无需Cursor账号
- 无需登录凭证
- 无需API密钥
- 自动处理所有认证

#### 🔑 API_KEY是什么？

`.env`中的`API_KEY`是**保护本地服务的密钥**，不是Cursor的密钥。

#### 🔗 SCRIPT_URL说明

推荐使用：`https://cursor.com/_next/static/chunks/pages/_app.js`

这是最稳定的URL，无需手动获取。如失效，见下方"如何获取SCRIPT_URL"章节。

---

## API使用

### 接口列表

- `GET /` - 文档页面
- `GET /v1/models` - 模型列表
- `POST /v1/chat/completions` - 聊天完成
- `GET /health` - 健康检查

### 快速测试

```bash
# 健康检查
curl http://localhost:8002/health

# 获取模型
curl http://localhost:8002/v1/models \
  -H "Authorization: Bearer 0000"

# 聊天测试
curl http://localhost:8002/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 0000" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello"}]
  }'
```

### Python示例

```python
import openai

client = openai.OpenAI(
    api_key="0000",
    base_url="http://localhost:8002/v1"
)

response = client.chat.completions.create(
    model="gpt-4o",
    messages=[{"role": "user", "content": "Hello"}]
)
print(response.choices[0].message.content)
```

### JavaScript示例

```javascript
import OpenAI from 'openai';

const client = new OpenAI({
  apiKey: '0000',
  baseURL: 'http://localhost:8002/v1'
});

const response = await client.chat.completions.create({
  model: 'gpt-4o',
  messages: [{ role: 'user', content: 'Hello' }]
});
console.log(response.choices[0].message.content);
```

---

## 编辑器集成

### VS Code - Continue插件（推荐）

配置 `~/.continue/config.json`:

```json
{
  "models": [
    {
      "title": "Cursor2API GPT-4o",
      "provider": "openai",
      "model": "gpt-4o",
      "apiKey": "0000",
      "apiBase": "http://localhost:8002/v1"
    }
  ]
}
```

### JetBrains IDEs

1. 安装 AI Assistant 插件
2. Settings → Tools → AI Assistant
3. 配置：
   - API URL: `http://localhost:8002/v1`
   - API Key: `0000`
   - Model: `gpt-4o`

### Vim/Neovim

```lua
require("chatgpt").setup({
  api_key_cmd = "echo 0000",
  openai_params = { model = "gpt-4o" },
  api_host_cmd = "echo http://localhost:8002",
})
```

**更多编辑器**: 查看 `EDITOR_INTEGRATION_GUIDE.md`

---

## 

Token FAQ

### ❓ 为什么不需要Token？

本项目采用**浏览器模拟技术**：

1. 自动获取Cursor脚本
2. 执行JavaScript生成`x-is-human` token
3. 使用token调用Cursor API
4. 完全自动化，用户无感知

### 🔧 工作原理

```
用户请求 → 服务接收 → 访问Cursor脚本 → 执行JS生成token → 调用API → 返回响应
```

### 📝 相关配置

`.env`中的配置用于**模拟浏览器环境**，不是Cursor的API Token：

- `USER_AGENT` - 浏览器标识
- `UNMASKED_VENDOR_WEBGL` - GPU供应商
- `UNMASKED_RENDERER_WEBGL` - GPU渲染器

详见 `CURSOR_TOKEN_FAQ.md`

---

## 网络问题

### 错误：无法连接到cursor.com

```
dial tcp 76.76.21.21:443: connectex: connection refused
```

**解决方案：使用代理**

#### Windows

```cmd
set HTTP_PROXY=http://127.0.0.1:7890
set HTTPS_PROXY=http://127.0.0.1:7890
go run main.go
```

或使用：
```cmd
start-with-proxy.bat
```

#### Linux/macOS

```bash
export HTTP_PROXY=http://127.0.0.1:7890
export HTTPS_PROXY=http://127.0.0.1:7890
go run main.go
```

### 常见代理端口

| 代理软件 | 默认端口 |
|---------|---------|
| Clash | 7890 |
| V2Ray | 10809 |
| Shadowsocks | 1080 |

### 验证代理

```bash
# 测试代理连接
curl -I https://cursor.com --proxy http://127.0.0.1:7890
```

详见 `NETWORK_TROUBLESHOOTING.md`

---

## 如何获取SCRIPT_URL

### 最简单方法（推荐）

直接使用：
```
https://cursor.com/_next/static/chunks/pages/_app.js
```

### 手动获取（如果上面的失效）

1. 打开 https://cursor.com
2. 按 `F12` 打开开发者工具
3. 切换到 **Network** 标签
4. 刷新页面 (`F5`)
5. 搜索 `_app.js` 或 `c.js`
6. 右键 → Copy → Copy link address
7. 粘贴到 `.env` 的 `SCRIPT_URL`

### URL格式示例

```
# Next.js应用脚本（推荐）
https://cursor.com/_next/static/chunks/pages/_app.js

# Cloudflare脚本（备选）
https://cursor.com/[UUID]/[UUID]/[路径]/c.js?i=0&v=3&h=cursor.com
```

### 自动更新脚本

**PowerShell (Windows)**:
```powershell
$html = Invoke-WebRequest -Uri "https://cursor.com" -UseBasicParsing
$url = [regex]::Match($html.Content, 'https://cursor\.com/[^"]+/c\.js[^"]*').Value
Write-Host "找到URL: $url"
```

详见 `HOW_TO_GET_SCRIPT_URL.md`

---

## 故障排除

### 1. 端口被占用

```bash
# Windows - 查找并停止占用进程
netstat -ano | findstr :8002
taskkill /F /PID <进程ID>

# Linux/macOS
lsof -i :8002
kill -9 <PID>

# 或修改端口
PORT=8003 go run main.go
```

### 2. 认证失败 (401)

- 检查API Key是否正确
- 确认请求头：`Authorization: Bearer 0000`
- 查看`.env`中的`API_KEY`配置

### 3. 模型不可用 (400)

```bash
# 查看可用模型
curl http://localhost:8002/v1/models -H "Authorization: Bearer 0000"
```

确认模型名称在`MODELS`配置中。

### 4. Cloudflare 403错误

更新浏览器指纹：

```env
USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36
```

### 5. 服务启动失败

```bash
# 启用调试模式
DEBUG=true go run main.go

# 检查Go版本
go version  # 需要 1.21+

# 检查Node.js版本
node --version  # 需要 18+
```

---

## 项目结构

```
cursor2api-go/
├── config/              # 配置管理
│   ├── config.go        # 配置加载和验证
│   └── config_test.go   # 配置测试
├── handlers/            # HTTP处理器
│   └── handler.go       # 请求处理逻辑
├── services/            # 业务服务
│   └── cursor.go        # Cursor API交互
├── models/              # 数据模型
│   ├── models.go        # 模型定义
│   └── models_test.go   # 模型测试
├── middleware/          # 中间件
│   ├── auth.go          # 认证中间件
│   ├── cors.go          # CORS中间件
│   └── error.go         # 错误处理
├── utils/               # 工具函数
│   ├── utils.go         # 通用工具
│   └── 

stream.go       # 流式响应处理
├── jscode/              # JavaScript代码
│   ├── main.js          # 主执行脚本
│   └── env.js           # 环境模拟
├── static/              # 静态文件
│   └── docs.html        # API文档页面
├── main.go              # 程序入口
├── go.mod               # Go模块定义
├── .env.example         # 配置示例
├── Dockerfile           # Docker构建文件
└── README.md            # 项目文档
```

### 核心模块说明

- **config**: 环境变量加载、配置验证、模型管理
- **handlers**: HTTP请求处理、路由绑定、响应格式化
- **services**: Cursor API调用、认证处理、SSE流式响应
- **models**: 数据结构定义、OpenAI格式转换
- **middleware**: 认证、CORS、错误处理、日志记录
- **utils**: SSE解析、JavaScript执行、工具函数

---

## 开发贡献

### 开发环境

```bash
# 克隆项目
git clone https://github.com/libaxuan/cursor2api-go.git
cd cursor2api-go

# 安装依赖
go mod download

# 运行测试
go test ./...

# 代码格式化
go fmt ./...

# 代码检查
go vet ./...
```

### 测试

```bash
# 运行所有测试
go test ./...

# 测试特定包
go test ./handlers
go test ./models

# 带覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 提交规范

使用 [Conventional Commits](https://conventionalcommits.org/)：

```
feat: 添加新功能
fix: 修复bug
docs: 更新文档
style: 代码格式化
refactor: 重构代码
test: 添加测试
chore: 构建/工具变动
```

### 分支管理

- `main` - 主分支，稳定版本
- `develop` - 开发分支
- `feature/*` - 功能分支
- `bugfix/*` - 修复分支

详见 `CONTRIBUTING.md`

---

## Docker部署

### 构建镜像

```bash
docker build -t cursor2api-go .
```

### 运行容器

```bash
docker run -d \
  --name cursor2api \
  -p 8002:8002 \
  -e API_KEY=your-secret-key \
  -e SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js \
  cursor2api-go
```

### Docker Compose

```yaml
version: '3.8'
services:
  cursor2api:
    build: .
    ports:
      - "8002:8002"
    environment:
      - PORT=8002
      - API_KEY=0000
      - DEBUG=false
    restart: unless-stopped
```

```bash
docker-compose up -d
```

---

## 常见问题

### Q: 支持哪些模型？

A: 支持24+模型，包括GPT-5系列、Claude-4系列、Gemini-2.5系列等。完整列表见配置文件。

### Q: 为什么不需要Cursor Token？

A: 本项目通过模拟浏览器环境自动获取认证信息，无需任何Token或账号。

### Q: 可以商用吗？

A: 本项目仅供学习研究使用。商业用途请遵守Cursor服务条款。

### Q: 性能如何？

A: Go语言实现，具有优秀的并发性能和低内存占用。单实例可轻松处理数百并发请求。

### Q: 支持哪些操作系统？

A: 支持Windows、Linux、macOS。提供了对应的启动脚本。

### Q: 如何更新？

```bash
git pull origin main
go mod download
go build
```

### Q: 遇到问题怎么办？

1. 查看本文档的故障排除章节
2. 启用DEBUG模式查看详细日志
3. 查看各专题文档（CURSOR_TOKEN_FAQ.md等）
4. 提交Issue到GitHub

---

## 相关文档

- **[QUICK_START.md](QUICK_START.md)** - 快速开始指南
- **[CURSOR_TOKEN_FAQ.md](CURSOR_TOKEN_FAQ.md)** - Token配置常见问题
- **[HOW_TO_GET_SCRIPT_URL.md](HOW_TO_GET_SCRIPT_URL.md)** - 如何获取SCRIPT_URL
- **[NETWORK_TROUBLESHOOTING.md](NETWORK_TROUBLESHOOTING.md)** - 网络问题排查
- **[EDITOR_INTEGRATION_GUIDE.md](EDITOR_INTEGRATION_GUIDE.md)** - 编辑器集成指南
- **[WINDOWS_STARTUP_README.md](WINDOWS_STARTUP_README.md)** - Windows启动脚本说明
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - 贡献指南
- **[README-GO.md](README-GO.md)** - Go版本技术文档

---

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin (HTTP路由)
- **HTTP客户端**: req/v3 (支持浏览器指纹)
- **JavaScript执行**: Node.js
- **日志**: logrus
- **配置**: godotenv

---

## 性能特点

- ⚡ 高并发处理能力
- 📉 低内存占用
- 🚀 快速启动（< 1秒）
- 🔄 支持长连接和流式响应
- 📦 单一二进制文件，易于部署

---

## 安全建议

1. **修改默认API Key**: 在生产环境使用强密码
2. **使用HTTPS**: 通过Nginx等反向代理启用HTTPS
3. **限制访问**: 仅在本地网络使用，或配置防火墙
4. **定期更新**: 保持项目和依赖库最新

---

## 许可证

本项目采用 MIT 许可证 

- 查看 [LICENSE](LICENSE) 文件了解详情

---

## 更新日志

### v1.2.0 (2024-12-30)
- ✅ 添加完整的单元测试套件
- ✅ 提升测试覆盖率到75%+
- ✅ 修复消息内容处理的边缘情况
- ✅ 改进SSE数据解析逻辑
- ✅ 优化配置验证和错误处理

### v1.1.0
- ✅ 支持更多AI模型
- ✅ 改进错误处理
- ✅ 性能优化

### v1.0.0
- ✅ 基础API转换功能
- ✅ 流式和非流式支持
- ✅ Web界面

---

## 致谢

- 感谢所有贡献者的支持
- 基于 Cursor 的优秀AI技术
- 参考了多个开源项目的设计思路

---

## 免责声明

本项目仅供学习和研究使用，请勿用于商业用途。使用本项目时请遵守相关服务的使用条款。

---

## 联系方式

- **GitHub**: [libaxuan/cursor2api-go](https://github.com/libaxuan/cursor2api-go)
- **Issues**: [提交问题](https://github.com/libaxuan/cursor2api-go/issues)
- **Discussions**: [参与讨论](https://github.com/libaxuan/cursor2api-go/discussions)

---

## Star History

如果这个项目对您有帮助，请给我们一个 ⭐ Star！

---

**🎉 享受使用 Cursor2API Go版本！**
