# Cursor Token 配置常见问题

## ❓ 需要配置 Cursor Token 吗？

### 简短回答

**不需要！本项目无需任何 Cursor Token 或 API 密钥。**

---

## 🔍 详细说明

### 为什么不需要 Token？

本项目采用**浏览器模拟技术**，完全自动化处理 Cursor Web 的认证过程：

1. **自动获取认证**
   - 服务启动时加载 JavaScript 环境模拟代码
   - 每次请求前自动访问 Cursor 官网获取认证信息
   - 动态生成 `x-is-human` token

2. **无需登录**
   - 不需要 Cursor 账号
   - 不需要登录凭证
   - 不需要 API 密钥

3. **完全透明**
   - 用户无感知
   - 自动处理所有认证流程
   - 无需任何手动配置

---

## 🛠️ 工作原理

### 认证流程

```
用户请求
    ↓
服务接收请求
    ↓
访问 Cursor 脚本 URL ← (SCRIPT_URL 配置)
    ↓
执行 JavaScript 代码 ← (jscode/main.js + env.js)
    ↓
生成 x-is-human token
    ↓
调用 Cursor API
    ↓
返回响应给用户
```

### 关键组件

1. **JavaScript 执行引擎**
   - 位置：`jscode/main.js` 和 `jscode/env.js`
   - 功能：模拟浏览器环境，生成认证信息

2. **浏览器指纹模拟**
   - User-Agent：模拟 Chrome 浏览器
   - WebGL 信息：模拟真实显卡
   - 其他浏览器特征

3. **HTTP 客户端**
   - 使用 `req` 库模拟浏览器请求
   - 自动处理 Cookie 和 Session
   - 支持 Chrome 指纹伪装

---

## ⚙️ 相关配置项

虽然不需要 Token，但以下配置影响认证过程：

### `.env` 文件配置

```env
# Cursor 脚本 URL（用于获取认证信息）
SCRIPT_URL=https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/2d206a39-8ed7-437e-a3be-862e0f06eea3/a-4-a/c.js?i=0&v=3&h=cursor.com

# 浏览器 User-Agent（模拟真实浏览器）
USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36

# WebGL 供应商信息（浏览器指纹）
UNMASKED_VENDOR_WEBGL=Google Inc. (Intel)

# WebGL 渲染器信息（浏览器指纹）
UNMASKED_RENDERER_WEBGL=ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)
```

### 配置说明

| 配置项 | 用途 | 是否必需 | 默认值 |
|--------|------|---------|--------|
| `SCRIPT_URL` | Cursor 认证脚本地址 | 是 | 见 .env 文件 |
| `USER_AGENT` | 浏览器标识 | 是 | Chrome 140 |
| `UNMASKED_VENDOR_WEBGL` | GPU 供应商 | 是 | Google Inc. (Intel) |
| `UNMASKED_RENDERER_WEBGL` | GPU 渲染器 | 是 | ANGLE (Intel...) |

**注意**：这些配置用于**模拟浏览器环境**，不是 Cursor 的 API Token。

---

## 🚫 常见误解

### 误解 1：需要从 Cursor 获取 API Key

❌ **错误**：需要登录 Cursor 账号获取 API 密钥

✅ **正确**：完全不需要，服务自动处理认证

### 误解 2：需要配置 Authorization Token

❌ **错误**：需要在 `.env` 中配置 Cursor 的 Authorization Token

✅ **正确**：`.env` 中的 `API_KEY` 是**本服务的访问密钥**，不是 Cursor 的

### 误解 3：需要 Cursor Pro 订阅

❌ **错误**：需要付费的 Cursor Pro 账号才能使用

✅ **正确**：无需任何 Cursor 账号或订阅

---

## 🔐 API_KEY 说明

### 什么是 API_KEY？

`.env` 文件中的 `API_KEY` 是**本服务的访问控制密钥**，用于：

- 保护你的本地服务不被未授权访问
- 在编辑器中配置时使用
- 与 Cursor 的认证**完全无关**

### 配置示例

```env
# 本服务的访问密钥（可自定义）
API_KEY=0000
```

### 使用示例

```bash
# 使用 API_KEY 访问本服务
curl http://localhost:8002/v1/models \
  -H "Authorization: Bearer 0000"
```

**重要**：
- `0000` 是访问**你的本地服务**的密钥
- 不是 Cursor 的密钥
- 可以修改为任意值

---

## 🔧 故障排除

### 问题：认证失败

**症状**：
```
Error: Failed to fetch x-is-human token
```

**可能原因**：
1. `SCRIPT_URL` 配置错误或过期
2. 网络无法访问 cursor.com
3. JavaScript 执行环境问题

**解决方案**：

1. **检查网络连接**
   ```bash
   curl https://cursor.com
   ```

2. **验证 SCRIPT_URL**
   ```bash
   curl "https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/..."
   ```

3. **查看服务日志**
   ```bash
   # 启用调试模式
   DEBUG=true go run main.go
   ```

4. **更新 SCRIPT_URL**
   - 查看详细教程：[HOW_TO_GET_SCRIPT_URL.md](HOW_TO_GET_SCRIPT_URL.md)
   - 访问 https://cursor.com
   - 打开浏览器开发者工具（F12）
   - Network 标签中查找 `c.js` 文件
   - 复制完整 URL 并更新 `.env` 文件

### 问题：Cloudflare 403 错误

**症状**：
```
Error: Cloudflare 403
```

**原因**：
- Cursor 启用了 Cloudflare 防护
- 浏览器指纹被识别为机器人

**解决方案**：

1. **更新浏览器指纹**
   ```env
   # 使用最新的 Chrome 版本号
   USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36
   ```

2. **调整 WebGL 信息**
   ```env
   # 使用常见的 GPU 配置
   UNMASKED_VENDOR_WEBGL=Google Inc. (NVIDIA)
   UNMASKED_RENDERER_WEBGL=ANGLE (NVIDIA, NVIDIA GeForce GTX 1060 Direct3D11 vs_5_0 ps_5_0)
   ```

3. **添加延迟**
   - 避免频繁请求
   - 增加请求间隔

---

## 📊 与其他项目对比

### 需要 Token 的项目

某些类似项目可能需要：
- ❌ Cursor 账号登录
- ❌ 手动提取 Cookie
- ❌ 配置 Session Token
- ❌ 定期更新凭证

### 本项目的优势

- ✅ 零配置认证
- ✅ 自动刷新 Token
- ✅ 无需账号
- ✅ 完全自动化

---

## 🎯 快速开始检查清单

在使用本服务前，确认以下事项：

- [ ] 已安装 Go 1.21+
- [ ] 已安装 Node.js 18+（用于 JavaScript 执行）
- [ ] 已运行 `go mod download`
- [ ] 已配置 `.env` 文件（使用默认值即可）
- [ ] **不需要**配置任何 Cursor Token
- [ ] **不需要**Cursor 账号
- [ ] **不需要**登录任何服务

启动服务：
```bash
go run main.go
```

测试服务：
```bash
curl http://localhost:8002/health
```

---

## 💡 技术细节

### JavaScript 执行

服务使用 Node.js 执行 JavaScript 代码：

```go
// services/cursor.go
func (s *CursorService) fetchXIsHuman(ctx context.Context) (string, error) {
    // 1. 获取 Cursor 脚本
    resp, err := s.client.R().Get(s.config.ScriptURL)
    
    // 2. 准备 JavaScript 环境
    compiled := s.prepareJS(string(resp.Bytes()))
    
    // 3. 执行 JavaScript 生成 token
    value, err := utils.RunJS(compiled)
    
    return value, nil
}
```

### 浏览器指纹

模拟真实浏览器特征：

```go
// services/cursor.go
func (s *CursorService) chatHeaders(xIsHuman string) map[string]string {
    return map[string]string{
        "User-Agent": s.config.FP.UserAgent,
        "x-is-human": xIsHuman,  // 自动生成的认证 token
        "sec-ch-ua": `"Chromium";v="140"...`,
        // ... 其他浏览器特征
    }
}
```

---

## 📚 相关文档

- [README.md](README.md) - 项目主文档
- [EDITOR_INTEGRATION_GUIDE.md](EDITOR_INTEGRATION_GUIDE.md) - 编辑器集成指南
- [.env.example](.env.example) - 配置示例

---

## ❓ 还有问题？

如果你仍然对 Token 配置有疑问：

1. **查看日志**：启用 `DEBUG=true` 查看详细日志
2. **测试连接**：使用 `curl http://localhost:8002/health`
3. **提交 Issue**：[GitHub Issues](https://github.com/libaxuan/cursor2api-go/issues)

**记住**：本项目的设计理念就是**零 Token 配置**，如果你在寻找配置 Cursor Token 的方法，那说明你可能理解有误。服务会自动处理一切！

---

**最后强调**：

🎉 **无需任何 Cursor Token，直接启动服务即可使用！**
