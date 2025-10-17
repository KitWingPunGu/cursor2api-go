# 🌐 网络问题排查指南

## 错误信息

```
dial tcp 76.76.21.21:443: connectex: No connection could be made because 
the target machine actively refused it.
```

这表示**无法连接到 cursor.com**。

---

## 🔍 诊断步骤

### 1. 测试网络连接

```bash
# 测试是否能访问 cursor.com
curl -I https://cursor.com

# 测试 DNS 解析
ping cursor.com
```

如果失败，说明需要使用代理。

---

## ✅ 解决方案

### 方案1：使用代理启动（推荐）

#### Windows

使用提供的代理启动脚本：

```bash
start-with-proxy.bat
```

或手动设置：

```cmd
# 设置代理（修改端口为你的代理端口）
set HTTP_PROXY=http://127.0.0.1:7890
set HTTPS_PROXY=http://127.0.0.1:7890

# 启动服务
go run main.go
```

#### Linux/macOS

```bash
# 设置代理
export HTTP_PROXY=http://127.0.0.1:7890
export HTTPS_PROXY=http://127.0.0.1:7890

# 启动服务
go run main.go
```

### 方案2：PowerShell 启动

```powershell
# 设置代理
$env:HTTP_PROXY="http://127.0.0.1:7890"
$env:HTTPS_PROXY="http://127.0.0.1:7890"

# 启动服务
go run main.go
```

---

## 🔧 常见代理端口

| 代理软件 | 默认端口 |
|---------|---------|
| **Clash** | 7890 |
| **V2Ray** | 10809 |
| **SSR** | 1080 |
| **Shadowsocks** | 1080 |

---

## 📝 验证代理配置

### 1. 测试代理是否工作

```bash
# Windows
curl -I https://cursor.com --proxy http://127.0.0.1:7890

# Linux/macOS
curl -I https://cursor.com -x http://127.0.0.1:7890
```

### 2. 检查代理软件

确保：
- ✅ 代理软件正在运行
- ✅ 代理端口正确
- ✅ 代理允许访问 cursor.com
- ✅ 代理模式设置正确（全局或规则）

---

## 🚀 完整启动流程

### Windows 完整命令

```cmd
@echo off
REM 1. 设置代理（修改为你的端口）
set HTTP_PROXY=http://127.0.0.1:7890
set HTTPS_PROXY=http://127.0.0.1:7890

REM 2. 测试连接
echo 测试代理连接...
curl -I https://cursor.com --proxy %HTTP_PROXY%

REM 3. 启动服务
echo 启动服务...
go run main.go
```

### Linux/macOS 完整命令

```bash
#!/bin/bash
# 1. 设置代理
export HTTP_PROXY=http://127.0.0.1:7890
export HTTPS_PROXY=http://127.0.0.1:7890

# 2. 测试连接
echo "测试代理连接..."
curl -I https://cursor.com

# 3. 启动服务
echo "启动服务..."
go run main.go
```

---

## 🐛 其他问题

### 问题1：代理认证

如果代理需要用户名密码：

```bash
# 格式：http://用户名:密码@地址:端口
set HTTP_PROXY=http://username:password@127.0.0.1:7890
set HTTPS_PROXY=http://username:password@127.0.0.1:7890
```

### 问题2：SOCKS5 代理

如果使用 SOCKS5 代理：

```bash
# 使用 socks5:// 协议
set HTTP_PROXY=socks5://127.0.0.1:1080
set HTTPS_PROXY=socks5://127.0.0.1:1080
```

### 问题3：代理不生效

检查：
1. 环境变量是否正确设置
2. 代理软件是否允许本地应用访问
3. 防火墙是否阻止连接

---

## 📊 代理配置对比

| 方法 | 优点 | 缺点 |
|------|------|------|
| **环境变量** | 简单，临时 | 每次启动都要设置 |
| **启动脚本** | 自动化 | 需要创建脚本 |
| **系统代理** | 全局生效 | 影响所有应用 |

---

## ✅ 成功标志

启动成功后，你应该看到：

```
time="2025-10-17T14:20:00+08:00" level=info msg="Using proxy: http://127.0.0.1:7890"
time="2025-10-17T14:20:00+08:00" level=info msg="Starting Cursor2API server on port 8002"
```

测试 API：

```bash
curl http://localhost:8002/health
```

应该返回：

```json
{
  "status": "ok",
  "timestamp": 1234567890,
  "version": "go-1.0.0"
}
```

---

## 🆘 仍然无法解决？

1. **检查防火墙**：确保允许 Go 程序访问网络
2. **检查 DNS**：尝试使用 `8.8.8.8` 或 `1.1.1.1`
3. **更换代理**：尝试不同的代理服务器
4. **查看日志**：设置 `DEBUG=true` 查看详细错误

---

## 📚 相关文档

- [QUICK_START.md](QUICK_START.md) - 快速开始
- [README.md](README.md) - 项目说明
- [CURSOR_TOKEN_FAQ.md](CURSOR_TOKEN_FAQ.md) - 常见问题

---

**记住**：cursor.com 在某些地区可能需要代理才能访问！
