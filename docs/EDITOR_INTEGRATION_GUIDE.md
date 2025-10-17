# 编辑器集成指南

本指南介绍如何在各种代码编辑器和IDE中使用 Cursor2API 服务。

## 目录

- [前置要求](#前置要求)
- [VS Code](#vs-code)
- [JetBrains IDEs](#jetbrains-ides)
- [Sublime Text](#sublime-text)
- [Vim/Neovim](#vimneovim)
- [Emacs](#emacs)
- [其他编辑器](#其他编辑器)
- [常见问题](#常见问题)

---

## 前置要求

在配置编辑器之前，请确保：

1. **服务已启动**：运行 `go run main.go` 或使用启动脚本
2. **服务地址**：默认为 `http://localhost:8002`
3. **API密钥**：默认为 `0000`（可在 `.env` 文件中修改）
4. **可用模型**：查看 `.env` 文件中的 `MODELS` 配置

### ⚠️ 重要说明：关于 Cursor Token

**本项目无需配置 Cursor Token！**

- ✅ 服务会自动模拟浏览器行为访问 Cursor Web
- ✅ 自动获取和刷新认证信息（x-is-human token）
- ✅ 无需登录 Cursor 账号
- ✅ 无需提供任何 Cursor API 密钥

服务通过执行 JavaScript 代码自动生成必要的认证信息，完全模拟真实浏览器环境。

---

## VS Code

### 方法1：Continue 插件（推荐）

**安装步骤**：

1. 安装 [Continue](https://marketplace.visualstudio.com/items?itemName=Continue.continue) 插件
2. 打开 Continue 配置文件（`~/.continue/config.json`）
3. 添加自定义模型配置：

```json
{
  "models": [
    {
      "title": "Cursor2API GPT-4o",
      "provider": "openai",
      "model": "gpt-4o",
      "apiKey": "0000",
      "apiBase": "http://localhost:8002/v1"
    },
    {
      "title": "Cursor2API Claude",
      "provider": "openai",
      "model": "claude-3.5-sonnet",
      "apiKey": "0000",
      "apiBase": "http://localhost:8002/v1"
    }
  ]
}
```

### 方法2：CodeGPT 插件

1. 安装 [CodeGPT](https://marketplace.visualstudio.com/items?itemName=DanielSanMedium.dscodegpt) 插件
2. 打开设置（Ctrl+,）搜索 "CodeGPT"
3. 配置：
   - **API Provider**: OpenAI
   - **API Key**: `0000`
   - **API URL**: `http://localhost:8002/v1/chat/completions`
   - **Model**: `gpt-4o`

### 方法3：Codeium 插件

1. 安装 [Codeium](https://marketplace.visualstudio.com/items?itemName=Codeium.codeium) 插件
2. 在设置中配置自定义 API 端点
3. 设置：
   - **Base URL**: `http://localhost:8002`
   - **API Key**: `0000`

---

## JetBrains IDEs

适用于 IntelliJ IDEA、PyCharm、WebStorm、GoLand 等。

### 方法1：AI Assistant 插件

1. 安装 **AI Assistant** 插件
2. 打开 Settings → Tools → AI Assistant
3. 配置自定义 OpenAI 服务：
   - **API URL**: `http://localhost:8002/v1`
   - **API Key**: `0000`
   - **Model**: `gpt-4o`

### 方法2：GitHub Copilot（使用代理）

1. 安装 GitHub Copilot 插件
2. 配置 HTTP 代理指向本地服务
3. 修改 `idea.properties` 添加：
   ```properties
   http.proxyHost=localhost
   http.proxyPort=8002
   ```

### 方法3：Tabnine 插件

1. 安装 Tabnine 插件
2. 在 Tabnine 设置中配置自定义端点
3. 设置 API 地址为 `http://localhost:8002`

---

## Sublime Text

### 使用 LSP-AI 插件

1. 安装 Package Control
2. 安装 `LSP` 和 `LSP-AI` 插件
3. 创建配置文件 `LSP-AI.sublime-settings`：

```json
{
  "clients": {
    "lsp-ai": {
      "enabled": true,
      "command": ["lsp-ai"],
      "settings": {
        "completion": {
          "model": "gpt-4o",
          "endpoint": "http://localhost:8002/v1/chat/completions",
          "api_key": "0000"
        }
      }
    }
  }
}
```

---

## Vim/Neovim

### 方法1：coc.nvim + coc-ai

**安装**：

```vim
" 在 init.vim 或 .vimrc 中添加
Plug 'neoclide/coc.nvim', {'branch': 'release'}
```

**配置 coc-settings.json**：

```json
{
  "ai.openai.apiKey": "0000",
  "ai.openai.endpoint": "http://localhost:8002/v1",
  "ai.openai.model": "gpt-4o"
}
```

### 方法2：copilot.vim（使用代理）

```vim
" 在 init.vim 中添加
Plug 'github/copilot.vim'

" 配置代理
let g:copilot_proxy = 'http://localhost:8002'
```

### 方法3：ChatGPT.nvim

```lua
-- 在 init.lua 中配置
require("chatgpt").setup({
  api_key_cmd = "echo 0000",
  openai_params = {
    model = "gpt-4o",
    max_tokens = 2000,
  },
  openai_edit_params = {
    model = "gpt-4o",
  },
  api_host_cmd = "echo http://localhost:8002",
})
```

---

## Emacs

### 使用 gptel 包

**安装**：

```elisp
;; 在 init.el 中添加
(use-package gptel
  :ensure t
  :config
  (setq gptel-api-key "0000")
  (setq gptel-default-mode 'org-mode)
  (setq gptel-model "gpt-4o")
  (setq gptel-backend
        (gptel-make-openai "Cursor2API"
          :host "localhost:8002"
          :endpoint "/v1/chat/completions"
          :stream t
          :key "0000"
          :models '("gpt-4o" "claude-3.5-sonnet" "gpt-5"))))
```

**使用**：

- `M-x gptel` - 打开聊天缓冲区
- `C-c RET` - 发送查询

---

## 其他编辑器

### Zed Editor

1. 打开设置文件 `settings.json`
2. 添加配置：

```json
{
  "assistant": {
    "version": "1",
    "provider": {
      "name": "openai",
      "api_url": "http://localhost:8002/v1",
      "api_key": "0000",
      "default_model": "gpt-4o"
    }
  }
}
```

### Atom

1. 安装 `atom-gpt` 包
2. 在设置中配置：
   - **API Endpoint**: `http://localhost:8002/v1/chat/completions`
   - **API Key**: `0000`
   - **Model**: `gpt-4o`

### Nova

1. 安装 OpenAI 扩展
2. 配置自定义端点：
   - **Base URL**: `http://localhost:8002/v1`
   - **API Key**: `0000`

---

## 通用 HTTP 客户端测试

### cURL 示例

**获取模型列表**：

```bash
curl http://localhost:8002/v1/models \
  -H "Authorization: Bearer 0000"
```

**非流式聊天**：

```bash
curl http://localhost:8002/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 0000" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello"}],
    "stream": false
  }'
```

**流式聊天**：

```bash
curl http://localhost:8002/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 0000" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello"}],
    "stream": true
  }'
```

### Python 示例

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

### JavaScript/Node.js 示例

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

## 常见问题

### 0. 需要配置 Cursor Token 吗？

**问题**：如何获取和配置 Cursor 的 API Token？

**答案**：
- ❌ **不需要配置任何 Cursor Token**
- ✅ 服务自动处理所有认证过程
- ✅ 通过模拟浏览器环境自动获取认证信息
- ✅ 无需 Cursor 账号或登录

**工作原理**：
1. 服务启动时加载 JavaScript 环境模拟代码
2. 每次请求前自动访问 Cursor 脚本获取认证 token
3. 使用生成的 token 调用 Cursor API
4. 完全透明，用户无需任何配置

**相关配置**（`.env` 文件）：
```env
# Cursor 脚本 URL（自动获取认证信息）
SCRIPT_URL=https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/...

# 浏览器指纹配置（模拟真实浏览器）
USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64)...
UNMASKED_VENDOR_WEBGL=Google Inc. (Intel)
UNMASKED_RENDERER_WEBGL=ANGLE (Intel, Intel(R) UHD Graphics 620...)
```

这些配置用于模拟浏览器环境，**不是** Cursor 的 API Token。

### 1. 连接失败

**问题**：编辑器无法连接到 API

**解决方案**：
- 确认服务正在运行：`curl http://localhost:8002/health`
- 检查端口是否被占用
- 确认防火墙设置

### 2. 认证失败

**问题**：401 Unauthorized 错误

**解决方案**：
- 检查 API Key 是否正确（默认 `0000`）
- 确认 Authorization 头格式：`Bearer YOUR_API_KEY`
- 查看 `.env` 文件中的 `API_KEY` 配置

### 3. 模型不可用

**问题**：400 Bad Request - Invalid model

**解决方案**：
- 查看可用模型：`curl http://localhost:8002/v1/models -H "Authorization: Bearer 0000"`
- 确认模型名称拼写正确
- 检查 `.env` 文件中的 `MODELS` 配置

### 4. 响应超时

**问题**：请求超时无响应

**解决方案**：
- 增加 `.env` 中的 `TIMEOUT` 值（默认30秒）
- 检查网络连接
- 查看服务器日志排查错误

### 5. 流式响应问题

**问题**：流式响应不工作

**解决方案**：
- 确认客户端支持 SSE（Server-Sent Events）
- 检查请求中 `"stream": true` 参数
- 使用支持流式的客户端库

### 6. 跨域问题（CORS）

**问题**：浏览器中出现 CORS 错误

**解决方案**：
- 服务已启用 CORS，允许所有来源
- 如需限制，修改 `middleware/cors.go`
- 使用服务器端请求而非浏览器直接请求

---

## 配置建议

### 性能优化

1. **调整超时时间**：根据模型响应速度调整 `TIMEOUT`
2. **限制输入长度**：设置合理的 `MAX_INPUT_LENGTH`
3. **选择合适模型**：较小模型响应更快

### 安全建议

1. **修改默认 API Key**：在 `.env` 中设置强密码
2. **限制访问**：仅在本地网络使用，或配置防火墙
3. **使用 HTTPS**：生产环境建议使用反向代理（如 Nginx）

### 多用户配置

如需支持多个 API Key：

```go
// 在 middleware/auth.go 中添加多密钥支持
var validKeys = []string{"key1", "key2", "key3"}
```

---

## 高级用法

### 自定义系统提示

在 `.env` 中设置：

```env
SYSTEM_PROMPT_INJECT=你是一个专业的代码助手，专注于提供高质量的代码建议。
```

### 使用反向代理

**Nginx 配置示例**：

```nginx
server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8002;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Docker 部署

```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o cursor2api-go
EXPOSE 8002
CMD ["./cursor2api-go"]
```

```bash
docker build -t cursor2api-go .
docker run -p 8002:8002 --env-file .env cursor2api-go
```

---

## 支持的模型列表

| 模型系列 | 模型名称 | 适用场景 |
|---------|---------|---------|
| GPT-5 | gpt-5, gpt-5-codex, gpt-5-mini, gpt-5-nano | 最新一代模型 |
| GPT-4 | gpt-4.1, gpt-4o | 通用对话和代码 |
| Claude | claude-3.5-sonnet, claude-4-opus | 长文本处理 |
| Gemini | gemini-2.5-pro, gemini-2.5-flash | Google 模型 |
| DeepSeek | deepseek-r1, deepseek-v3.1 | 推理和代码 |
| Grok | grok-3, grok-4 | xAI 模型 |
| 其他 | o3, o4-mini, kimi-k2-instruct | 专用模型 |

---

## 获取帮助

- **GitHub Issues**: [提交问题](https://github.com/libaxuan/cursor2api-go/issues)
- **文档**: 查看 [README.md](README.md)
- **健康检查**: `curl http://localhost:8002/health`
- **API 文档**: 访问 `http://localhost:8002/`

---

## 更新日志

- **v1.0** - 初始版本，支持基础 OpenAI API 兼容
- **v1.1** - 添加更多模型支持
- **v1.2** - 完善测试覆盖，优化性能

---

**提示**：本指南持续更新中，如有新的编辑器集成方案，欢迎贡献！
