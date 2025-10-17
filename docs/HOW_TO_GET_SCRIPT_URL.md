# 如何获取 SCRIPT_URL

## 📋 什么是 SCRIPT_URL？

`SCRIPT_URL` 是 Cursor 网站用于生成认证 token 的 JavaScript 文件地址。服务需要这个脚本来模拟浏览器行为并获取访问权限。

---

## 🔍 获取方法

### ⚡ 最简单方法（推荐）

**直接使用这个 URL**：

```env
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js
```

这是 Cursor 的主应用脚本，通常是稳定的。

---

### 方法1：使用浏览器开发者工具

如果上面的 URL 失效，可以手动查找：

#### 步骤1：打开 Cursor 网站

1. 打开 Chrome 或 Edge 浏览器
2. 访问：https://cursor.com
3. 按 `F12` 打开开发者工具

#### 步骤2：切换到 Network（网络）标签

1. 点击开发者工具顶部的 **Network** 标签
2. 确保录制功能已启用（红色圆点）
3. 勾选 **Preserve log**（保留日志）

#### 步骤3：刷新页面

1. 按 `F5` 或 `Ctrl+R` 刷新页面
2. 等待页面完全加载

#### 步骤4：查找脚本文件

在 Network 标签中查找以下任一文件：

**选项 A：查找 _app.js**（推荐）
- 搜索：`_app.js`
- 路径类似：`/_next/static/chunks/pages/_app.js`
- 这是最稳定的选择

**选项 B：查找 c.js**
- 搜索：`c.js`
- 文件名类似：`c.js?i=0&v=3&h=cursor.com`
- 路径包含长串随机字符（UUID）

#### 步骤5：复制完整 URL

1. 找到目标文件后，右键点击
2. 选择 **Copy** → **Copy link address**（复制链接地址）
3. 粘贴到 `.env` 文件的 `SCRIPT_URL` 配置项

### 示例 URL 格式

**格式 1：Next.js 应用脚本**（推荐）
```
https://cursor.com/_next/static/chunks/pages/_app.js
```

**格式 2：Cloudflare 脚本**
```
https://cursor.com/[UUID1]/[UUID2]/[路径]/c.js?i=0&v=3&h=cursor.com
```

实际例子：
```
https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/2d206a39-8ed7-437e-a3be-862e0f06eea3/a-4-a/c.js?i=0&v=3&h=cursor.com
```

---

## 🖼️ 图文教程

### 开发者工具界面

```
┌─────────────────────────────────────────────────────────┐
│ Elements  Console  Sources  [Network]  Performance ... │
├─────────────────────────────────────────────────────────┤
│ 🔴 ⊗  ⚙️  [Filter: c.js]  [✓] Preserve log            │
├──────────┬──────────┬──────┬──────┬──────┬─────────────┤
│ Name     │ Status   │ Type │ Size │ Time │ Waterfall   │
├──────────┼──────────┼──────┼──────┼──────┼─────────────┤
│ c.js?... │ 200      │ js   │ 45KB │ 120ms│ ████        │  ← 找这个
│ main.js  │ 200      │ js   │ 120KB│ 200ms│ ██████      │
│ ...      │ ...      │ ...  │ ...  │ ...  │ ...         │
└──────────┴──────────┴──────┴──────┴──────┴─────────────┘
```

### 右键菜单

```
┌─────────────────────────────┐
│ Copy                     ▶  │
│   Copy link address         │  ← 选择这个
│   Copy as fetch             │
│   Copy as cURL              │
├─────────────────────────────┤
│ Open in new tab             │
│ Save as...                  │
└─────────────────────────────┘
```

---

## 🔄 方法2：使用命令行工具

### 使用 curl + grep

```bash
# 下载页面并查找脚本 URL
curl -s https://cursor.com | grep -oP 'https://cursor\.com/[^"]+/c\.js[^"]*' | head -1
```

### 使用 PowerShell（Windows）

```powershell
# 下载页面内容
$html = Invoke-WebRequest -Uri "https://cursor.com" -UseBasicParsing

# 查找脚本 URL
$html.Content | Select-String -Pattern 'https://cursor\.com/[^"]+/c\.js[^"]*' -AllMatches | 
    ForEach-Object { $_.Matches } | 
    Select-Object -First 1 -ExpandProperty Value
```

---

## ⚙️ 方法3：查看页面源代码

1. 访问 https://cursor.com
2. 右键点击页面 → **查看网页源代码**（或按 `Ctrl+U`）
3. 按 `Ctrl+F` 搜索：`c.js`
4. 查找类似以下的代码：

```html
<script src="https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/2d206a39-8ed7-437e-a3be-862e0f06eea3/a-4-a/c.js?i=0&v=3&h=cursor.com"></script>
```

5. 复制 `src` 属性中的完整 URL

---

## 📝 配置到 .env 文件

获取 URL 后，更新 `.env` 文件：

```env
# Cursor配置
SCRIPT_URL=https://cursor.com/你获取的完整URL
```

### 完整示例

```env
# 服务器配置
PORT=8002
DEBUG=true

# API配置
API_KEY=0000
MODELS=gpt-4o,claude-3.5-sonnet

# 请求配置
TIMEOUT=30
USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36

# Cursor配置
# 推荐使用这个（最稳定）
SCRIPT_URL=https://cursor.com/_next/static/chunks/pages/_app.js

# 或者使用 Cloudflare 脚本（如果上面的不工作）
# SCRIPT_URL=https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/2d206a39-8ed7-437e-a3be-862e0f06eea3/a-4-a/c.js?i=0&v=3&h=cursor.com
```

---

## ⚠️ 注意事项

### URL 会变化

- Cursor 可能定期更新这个 URL
- 如果服务突然无法工作，首先检查 SCRIPT_URL 是否过期
- 建议定期（每月）检查更新

### 验证 URL 是否有效

```bash
# 测试 URL 是否可访问
curl -I "你的SCRIPT_URL"

# 应该返回 200 OK
HTTP/2 200
content-type: application/javascript
```

### 常见错误

❌ **错误的 URL 格式**：
```
https://cursor.com/c.js  # 太短，缺少 UUID
```

✅ **正确的 URL 格式**：
```
https://cursor.com/[UUID]/[UUID]/[路径]/c.js?参数
```

---

## 🔧 故障排除

### 问题1：找不到 c.js 文件

**解决方案**：
1. 清除浏览器缓存后重试
2. 使用无痕模式打开 cursor.com
3. 尝试不同的浏览器（Chrome、Edge、Firefox）

### 问题2：URL 返回 404

**原因**：URL 已过期

**解决方案**：
1. 重新按照上述步骤获取最新 URL
2. 检查是否完整复制（包括所有参数）

### 问题3：服务报错 "Failed to fetch script"

**检查清单**：
- [ ] URL 是否完整（包括 `?i=0&v=3&h=cursor.com`）
- [ ] 网络是否能访问 cursor.com
- [ ] URL 是否包含特殊字符需要转义

**测试命令**：
```bash
# 测试 URL 可访问性
curl "你的SCRIPT_URL"

# 应该返回 JavaScript 代码
```

---

## 🤖 自动化脚本

### 自动获取最新 SCRIPT_URL

创建 `update_script_url.sh`（Linux/macOS）：

```bash
#!/bin/bash

echo "正在获取最新的 SCRIPT_URL..."

# 下载页面并提取 URL
URL=$(curl -s https://cursor.com | grep -oP 'https://cursor\.com/[^"]+/c\.js[^"]*' | head -1)

if [ -z "$URL" ]; then
    echo "❌ 未找到 SCRIPT_URL"
    exit 1
fi

echo "✅ 找到 URL: $URL"

# 更新 .env 文件
if [ -f .env ]; then
    # 备份原文件
    cp .env .env.backup
    
    # 更新 SCRIPT_URL
    sed -i "s|SCRIPT_URL=.*|SCRIPT_URL=$URL|" .env
    
    echo "✅ 已更新 .env 文件"
    echo "📁 原文件已备份为 .env.backup"
else
    echo "❌ 未找到 .env 文件"
    exit 1
fi
```

### Windows PowerShell 版本

创建 `update_script_url.ps1`：

```powershell
Write-Host "正在获取最新的 SCRIPT_URL..." -ForegroundColor Yellow

try {
    $html = Invoke-WebRequest -Uri "https://cursor.com" -UseBasicParsing
    $url = [regex]::Match($html.Content, 'https://cursor\.com/[^"]+/c\.js[^"]*').Value
    
    if ($url) {
        Write-Host "✅ 找到 URL: $url" -ForegroundColor Green
        
        if (Test-Path .env) {
            # 备份
            Copy-Item .env .env.backup
            
            # 更新
            $content = Get-Content .env
            $content = $content -replace 'SCRIPT_URL=.*', "SCRIPT_URL=$url"
            $content | Set-Content .env
            
            Write-Host "✅ 已更新 .env 文件" -ForegroundColor Green
            Write-Host "📁 原文件已备份为 .env.backup" -ForegroundColor Cyan
        } else {
            Write-Host "❌ 未找到 .env 文件" -ForegroundColor Red
        }
    } else {
        Write-Host "❌ 未找到 SCRIPT_URL" -ForegroundColor Red
    }
} catch {
    Write-Host "❌ 错误: $_" -ForegroundColor Red
}
```

使用方法：
```bash
# Linux/macOS
chmod +x update_script_url.sh
./update_script_url.sh

# Windows
powershell -ExecutionPolicy Bypass -File update_script_url.ps1
```

---

## 📊 URL 结构解析

```
https://cursor.com/149e9513-01fa-4fb0-aad4-566afd725d1b/2d206a39-8ed7-437e-a3be-862e0f06eea3/a-4-a/c.js?i=0&v=3&h=cursor.com
│              │                                      │                                      │     │      │
│              └─ UUID 1 (随机生成)                   └─ UUID 2 (随机生成)                   │     │      │
│                                                                                            │     │      │
└─ 域名                                                                                      │     │      │
                                                                                             │     │      │
                                                                                    路径标识 ─┘     │      │
                                                                                                   │      │
                                                                                          脚本文件 ─┘      │
                                                                                                          │
                                                                                                 查询参数 ─┘
```

### 参数说明

- `i=0` - 实例 ID
- `v=3` - 版本号
- `h=cursor.com` - 主机名

---

## ✅ 验证配置

配置完成后，验证是否正确：

```bash
# 1. 测试 URL 可访问
curl -I "$SCRIPT_URL"

# 2. 启动服务
go run main.go

# 3. 测试 API
curl http://localhost:8002/health
```

如果一切正常，你应该看到：
```json
{
  "status": "ok",
  "timestamp": 1234567890,
  "version": "go-1.0.0"
}
```

---

## 📚 相关文档

- [CURSOR_TOKEN_FAQ.md](CURSOR_TOKEN_FAQ.md) - Token 配置常见问题
- [EDITOR_INTEGRATION_GUIDE.md](EDITOR_INTEGRATION_GUIDE.md) - 编辑器集成指南
- [README.md](README.md) - 项目主文档

---

## 💡 小贴士

1. **保存多个 URL**：Cursor 可能有多个有效的脚本 URL，可以都记录下来备用
2. **定期检查**：建议每月检查一次 URL 是否仍然有效
3. **自动化**：使用上面的自动化脚本定期更新
4. **监控日志**：如果看到 "Failed to fetch script" 错误，立即更新 URL

---

**快速参考**：

```bash
# 获取 → 配置 → 测试
1. F12 → Network → 刷新 → 找 c.js → 复制 URL
2. 粘贴到 .env 的 SCRIPT_URL
3. go run main.go
```

🎉 完成！
