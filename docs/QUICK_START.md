# 🚀 快速开始指南

## 一分钟启动

```bash
# 1. 克隆项目
git clone https://github.com/KitWingPunGu/cursor2api-go.git
cd cursor2api-go

# 2. 安装依赖
go mod download

# 3. 启动服务（使用默认配置）
go run main.go
```

服务将在 `http://localhost:8002` 启动！

---

## 📝 配置说明

### 最小配置（.env 文件）

```env
# 服务端口
PORT=8002

# API 访问密钥（你自己设置的，用于保护本地服务）
API_KEY=0000

# Cursor 脚本 URL（直接用这个，最稳定）
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js
```

### ⚠️ 重要说明

**关于 SCRIPT_URL**：
- ✅ **推荐使用**：`https://cursor.com/_next/static/chunks/pages/_app.js`
- 这是 Cursor 的主应用脚本，最稳定
- **无需手动获取**，直接复制使用即可
- 如果失效，查看 [HOW_TO_GET_SCRIPT_URL.md](HOW_TO_GET_SCRIPT_URL.md)

**关于 Token**：
- ❌ **不需要** Cursor Token
- ❌ **不需要** Cursor 账号
- ❌ **不需要** 登录任何服务
- ✅ 服务会自动处理所有认证
- 详见 [CURSOR_TOKEN_FAQ.md](CURSOR_TOKEN_FAQ.md)

---

## 🧪 测试服务

### 1. 健康检查

```bash
curl http://localhost:8002/health
```

预期输出：
```json
{
  "status": "ok",
  "timestamp": 1234567890,
  "version": "go-1.0.0"
}
```

### 2. 获取模型列表

```bash
curl http://localhost:8002/v1/models \
  -H "Authorization: Bearer 0000"
```

### 3. 测试聊天

```bash
curl http://localhost:8002/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 0000" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello"}]
  }'
```

---

## 🔧 常见问题

### 问题1：端口被占用

```
Error: listen tcp :8002: bind: Only one usage of each socket address...
```

**解决方案**：

```bash
# 查找占用进程
netstat -ano | findstr :8002

# 停止进程（替换 PID）
taskkill /F /PID <进程ID>

# 或者修改 .env 中的端口
PORT=8003
```

### 问题2：找不到 SCRIPT_URL

**解决方案**：

直接使用这个 URL（99% 情况下都能用）：
```env
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js
```

如果还是不行，查看详细教程：[HOW_TO_GET_SCRIPT_URL.md](HOW_TO_GET_SCRIPT_URL.md)

### 问题3：认证失败

```
Error: 401 Unauthorized
```

**解决方案**：

检查 API Key 是否正确：
```bash
# 你的 .env 中设置的是什么，就用什么
# 例如 API_KEY=0000，则使用：
curl http://localhost:8002/v1/models \
  -H "Authorization: Bearer 0000"
```

---

## 📱 在编辑器中使用

配置任何支持 OpenAI API 的编辑器：

- **API 地址**：`http://localhost:8002`
- **API 密钥**：`0000`（或你在 .env 中设置的值）
- **模型**：`gpt-4o`、`claude-3.5-sonnet` 等

详细配置指南：[EDITOR_INTEGRATION_GUIDE.md](EDITOR_INTEGRATION_GUIDE.md)

---

## 📚 完整文档

- [README.md](README.md) - 项目完整说明
- [CURSOR_TOKEN_FAQ.md](CURSOR_TOKEN_FAQ.md) - Token 配置常见问题
- [HOW_TO_GET_SCRIPT_URL.md](HOW_TO_GET_SCRIPT_URL.md) - 如何获取 SCRIPT_URL
- [EDITOR_INTEGRATION_GUIDE.md](EDITOR_INTEGRATION_GUIDE.md) - 编辑器集成指南

---

## 🎯 支持的模型

| 系列 | 模型 |
|------|------|
| **GPT** | gpt-5, gpt-5-codex, gpt-5-mini, gpt-4.1, gpt-4o |
| **Claude** | claude-3.5-sonnet, claude-4-opus, claude-4.5-sonnet |
| **Gemini** | gemini-2.5-pro, gemini-2.5-flash |
| **DeepSeek** | deepseek-r1, deepseek-v3.1 |
| **Grok** | grok-3, grok-4 |
| **其他** | o3, o4-mini, kimi-k2-instruct |

完整列表见 `.env` 文件的 `MODELS` 配置。

---

## 💡 小贴士

1. **修改 API Key**：在 `.env` 中修改 `API_KEY`，重启服务
2. **调试模式**：设置 `DEBUG=true` 查看详细日志
3. **更换端口**：修改 `PORT=8003` 使用其他端口
4. **添加模型**：在 `MODELS` 中添加逗号分隔的模型名

---

**🎉 就这么简单！现在开始使用吧！**

有问题？查看 [常见问题文档](CURSOR_TOKEN_FAQ.md) 或提交 [Issue](https://github.com/KitWingPunGu/cursor2api-go/issues)
