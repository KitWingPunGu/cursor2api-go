# 配置管理功能使用指南

## 功能概述

已为 Cursor2API-Go 项目添加了可视化的配置管理界面，可以通过网页方便地管理 `.env` 配置文件。

## 新增功能

### 1. 前端配置页面
- **路径**: `/config`
- **文件**: `static/config.html`
- **功能**: 
  - 可视化编辑所有配置项
  - 实时加载当前配置
  - 表单验证
  - 保存配置到 `.env` 文件

### 2. 配置管理API

#### 获取当前配置
```
GET /api/config
```

**响应示例**:
```json
{
  "port": 8002,
  "debug": true,
  "api_key": "0000",
  "models": "gpt-4o,claude-3.5-sonnet",
  "system_prompt_inject": "",
  "timeout": 30,
  "max_input_length": 200000,
  "script_url": "https://cursor.com/...",
  "fp": {
    "userAgent": "Mozilla/5.0...",
    "unmaskedVendorWebgl": "Google Inc. (Intel)",
    "unmaskedRendererWebgl": "ANGLE..."
  }
}
```

#### 保存配置
```
POST /api/config
Content-Type: application/json

{
  "port": 8002,
  "debug": true,
  "api_key": "your-api-key",
  "models": "gpt-4o,claude-3.5-sonnet",
  "system_prompt_inject": "",
  "timeout": 30,
  "max_input_length": 200000,
  "script_url": "https://cursor.com/...",
  "user_agent": "Mozilla/5.0...",
  "unmasked_vendor_webgl": "Google Inc. (Intel)",
  "unmasked_renderer_webgl": "ANGLE..."
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "配置保存成功，请重启服务以应用新配置"
}
```

## 使用方法

### 方法一：通过Web界面

1. 启动服务器：
```bash
go run main.go
```

2. 打开浏览器访问首页：
```
http://localhost:8002/
```

3. 点击导航栏的 **"⚙️ 配置管理"** 按钮

4. 在配置页面中：
   - 查看和编辑各项配置
   - 点击 **"保存配置"** 按钮保存
   - 保存成功后重启服务以应用新配置

### 方法二：直接访问配置页面

直接访问：
```
http://localhost:8002/config
```

## 配置项说明

### 🖥️ 服务器配置
- **端口号**: 服务器监听端口 (1-65535)
- **调试模式**: 是否启用详细日志输出

### 🔑 API配置
- **API密钥**: 保护本地服务的密钥（强烈建议修改默认值）
- **支持的模型列表**: 用逗号分隔，如：`gpt-4o,claude-3.5-sonnet`
- **系统提示词注入**: 可选，为所有请求添加系统提示词
- **请求超时时间**: API请求的超时时间（秒）
- **最大输入长度**: 消息的最大字符数

### 🎯 Cursor配置
- **脚本URL**: Cursor的JavaScript脚本地址

### 🔍 浏览器指纹配置
- **User-Agent**: 模拟的浏览器标识
- **WebGL供应商**: GPU供应商信息
- **WebGL渲染器**: GPU渲染器信息

## 代码结构

### 新增文件
```
static/config.html          # 配置管理前端页面
CONFIG_GUIDE.md            # 本使用指南
```

### 修改文件
```
main.go                    # 添加配置管理路由
handlers/handler.go        # 添加配置管理API方法
static/docs.html          # 添加配置入口链接
```

### 新增的Handler方法
- [`GetConfig()`](handlers/handler.go:247): 获取当前配置
- [`SaveConfig()`](handlers/handler.go:264): 保存配置到 .env 文件
- [`ServeConfigPage()`](handlers/handler.go:352): 提供配置页面

### 新增的路由
```go
// 配置管理页面
router.GET("/config", handler.ServeConfigPage)

// 配置管理API
api := router.Group("/api")
{
    api.GET("/config", handler.GetConfig)
    api.POST("/config", handler.SaveConfig)
}
```

## 注意事项

1. **重启服务**: 保存配置后必须重启服务才能应用新配置
2. **备份配置**: 修改配置前建议备份当前的 `.env` 文件
3. **API密钥**: 强烈建议修改默认的 API_KEY（`0000`）
4. **权限问题**: 确保程序有写入 `.env` 文件的权限
5. **配置验证**: 
   - 端口范围：1-65535
   - 超时时间：必须为正数
   - API密钥：不能为空

## 测试步骤

1. 启动服务器：
```bash
go run main.go
```

2. 测试配置获取API：
```bash
curl http://localhost:8002/api/config
```

3. 测试配置保存API：
```bash
curl -X POST http://localhost:8002/api/config \
  -H "Content-Type: application/json" \
  -d '{
    "port": 8002,
    "debug": true,
    "api_key": "my-secret-key",
    