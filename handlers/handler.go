package handlers

import (
	"cursor2api-go/config"
	"cursor2api-go/middleware"
	"cursor2api-go/models"
	"cursor2api-go/services"
	"cursor2api-go/utils"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Handler 处理器结构
type Handler struct {
	config        *config.Config
	cursorService *services.CursorService
}

// NewHandler 创建新的处理器
func NewHandler(cfg *config.Config) *Handler {
	cursorService := services.NewCursorService(cfg)

	return &Handler{
		config:        cfg,
		cursorService: cursorService,
	}
}

// ListModels 列出可用模型
func (h *Handler) ListModels(c *gin.Context) {
	modelNames := h.config.GetModels()
	modelList := make([]models.Model, 0, len(modelNames))

	for _, modelID := range modelNames {
		modelList = append(modelList, models.Model{
			ID:      modelID,
			Object:  "model",
			Created: time.Now().Unix(),
			OwnedBy: "cursor2api",
		})
	}

	response := models.ModelsResponse{
		Object: "list",
		Data:   modelList,
	}

	c.JSON(http.StatusOK, response)
}

// ChatCompletions 处理聊天完成请求
func (h *Handler) ChatCompletions(c *gin.Context) {
	var request models.ChatCompletionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		logrus.WithError(err).Error("Failed to bind request")
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"Invalid request format",
			"invalid_request_error",
			"invalid_json",
		))
		return
	}

	// 验证模型
	if !h.config.IsValidModel(request.Model) {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"Invalid model specified",
			"invalid_request_error",
			"model_not_found",
		))
		return
	}

	// 验证消息
	if len(request.Messages) == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"Messages cannot be empty",
			"invalid_request_error",
			"missing_messages",
		))
		return
	}

	// 调用Cursor服务
	chatGenerator, err := h.cursorService.ChatCompletion(c.Request.Context(), &request)
	if err != nil {
		logrus.WithError(err).Error("Failed to create chat completion")
		middleware.HandleError(c, err)
		return
	}

	// 根据是否流式返回不同响应
	if request.Stream {
		utils.SafeStreamWrapper(utils.StreamChatCompletion, c, chatGenerator)
	} else {
		utils.NonStreamChatCompletion(c, chatGenerator)
	}
}

// ServeDocs 服务API文档页面
func (h *Handler) ServeDocs(c *gin.Context) {
	// 尝试读取docs.html文件
	docsPath := "static/docs.html"
	if _, err := os.Stat(docsPath); os.IsNotExist(err) {
		// 如果文件不存在，返回简单的HTML页面
		simpleHTML := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Cursor2API - Go Version</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            border-bottom: 2px solid #007bff;
            padding-bottom: 10px;
        }
        .info {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 8px;
            margin: 20px 0;
            border-left: 4px solid #007bff;
        }
        code {
            background: #e9ecef;
            padding: 2px 6px;
            border-radius: 4px;
            font-family: 'Courier New', monospace;
        }
        .endpoint {
            background: #e3f2fd;
            padding: 10px;
            margin: 10px 0;
            border-radius: 5px;
            border-left: 3px solid #2196f3;
        }
        .status-ok {
            color: #28a745;
            font-weight: bold;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Cursor2API - Go Version</h1>
        
        <div class="info">
            <p><strong>Status:</strong> <span class="status-ok">✅ Running</span></p>
            <p><strong>Version:</strong> Go Implementation</p>
            <p><strong>Description:</strong> OpenAI-compatible API proxy for Cursor AI</p>
        </div>
        
        <div class="info">
            <h3>📡 Available Endpoints:</h3>
            <div class="endpoint">
                <strong>GET</strong> <code>/v1/models</code><br>
                <small>List available AI models</small>
            </div>
            <div class="endpoint">
                <strong>POST</strong> <code>/v1/chat/completions</code><br>
                <small>Create chat completion (supports streaming)</small>
            </div>
            <div class="endpoint">
                <strong>GET</strong> <code>/health</code><br>
                <small>Health check endpoint</small>
            </div>
        </div>
        
        <div class="info">
            <h3>🔐 Authentication:</h3>
            <p>Use Bearer token authentication:</p>
            <code>Authorization: Bearer YOUR_API_KEY</code>
            <p><small>Default API key: <code>0000</code> (change via API_KEY environment variable)</small></p>
        </div>
        
        <div class="info">
            <h3>💻 Example Usage:</h3>
            <pre><code>curl -X POST http://localhost:8002/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 0000" \
  -d '{
    "model": "gpt-4o",
    "messages": [
      {"role": "user", "content": "Hello!"}
    ]
  }'</code></pre>
        </div>
        
        <div class="info">
            <p><strong>Repository:</strong> <a href="https://github.com/cursor2api/cursor2api-go">cursor2api-go</a></p>
            <p><strong>Documentation:</strong> OpenAI API compatible</p>
        </div>
    </div>
</body>
</html>`
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(simpleHTML))
		return
	}

	// 读取并返回文档文件
	c.File(docsPath)
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"version":   "go-1.0.0",
	})
}

// ConfigRequest 配置请求结构
type ConfigRequest struct {
	Port                  int    `json:"port"`
	Debug                 bool   `json:"debug"`
	APIKey                string `json:"api_key"`
	Models                string `json:"models"`
	SystemPromptInject    string `json:"system_prompt_inject"`
	Timeout               int    `json:"timeout"`
	MaxInputLength        int    `json:"max_input_length"`
	ScriptURL             string `json:"script_url"`
	UserAgent             string `json:"user_agent"`
	UnmaskedVendorWebgl   string `json:"unmasked_vendor_webgl"`
	UnmaskedRendererWebgl string `json:"unmasked_renderer_webgl"`
}

// GetConfig 获取当前配置
func (h *Handler) GetConfig(c *gin.Context) {
	response := gin.H{
		"port":                 h.config.Port,
		"debug":                h.config.Debug,
		"api_key":              h.config.APIKey,
		"models":               h.config.Models,
		"system_prompt_inject": h.config.SystemPromptInject,
		"timeout":              h.config.Timeout,
		"max_input_length":     h.config.MaxInputLength,
		"script_url":           h.config.ScriptURL,
		"fp": gin.H{
			"userAgent":             h.config.FP.UserAgent,
			"unmaskedVendorWebgl":   h.config.FP.UNMASKED_VENDOR_WEBGL,
			"unmaskedRendererWebgl": h.config.FP.UNMASKED_RENDERER_WEBGL,
		},
	}
	c.JSON(http.StatusOK, response)
}

// SaveConfig 保存配置到.env文件
func (h *Handler) SaveConfig(c *gin.Context) {
	var req ConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.WithError(err).Error("Failed to bind config request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"message": err.Error(),
		})
		return
	}

	// 验证配置
	if req.Port <= 0 || req.Port > 65535 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid port",
			"message": "Port must be between 1 and 65535",
		})
		return
	}

	if req.APIKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid API key",
			"message": "API key cannot be empty",
		})
		return
	}

	if req.Timeout <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid timeout",
			"message": "Timeout must be positive",
		})
		return
	}

	if req.MaxInputLength <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid max input length",
			"message": "Max input length must be positive",
		})
		return
	}

	// 构建.env文件内容
	envContent := fmt.Sprintf(`# 服务器配置
PORT=%d
DEBUG=%t

# API配置
API_KEY=%s
MODELS=%s
SYSTEM_PROMPT_INJECT=%s

# 请求配置
TIMEOUT=%d
MAX_INPUT_LENGTH=%d
USER_AGENT=%s

# Cursor配置
SCRIPT_URL=%s
UNMASKED_VENDOR_WEBGL=%s
UNMASKED_RENDERER_WEBGL=%s
`,
		req.Port,
		req.Debug,
		req.APIKey,
		req.Models,
		req.SystemPromptInject,
		req.Timeout,
		req.MaxInputLength,
		req.UserAgent,
		req.ScriptURL,
		req.UnmaskedVendorWebgl,
		req.UnmaskedRendererWebgl,
	)

	// 写入.env文件
	if err := os.WriteFile(".env", []byte(envContent), 0644); err != nil {
		logrus.WithError(err).Error("Failed to write .env file")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save configuration",
			"message": err.Error(),
		})
		return
	}

	logrus.Info("Configuration saved successfully")
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "配置保存成功，请重启服务以应用新配置",
	})
}

// ServeConfigPage 提供配置管理页面
func (h *Handler) ServeConfigPage(c *gin.Context) {
	configPath := "static/config.html"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "配置页面不存在",
		})
		return
	}
	c.File(configPath)
}
