package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"repayment/etc"

	"github.com/gin-gonic/gin"
)

// ChatRequest 聊天请求结构体
type ChatRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Query     string `json:"query" binding:"required"`
}

// SSEEvent SSE事件结构体
type SSEEvent struct {
	Type    string      `json:"type"`
	Content interface{} `json:"content"`
}

// Chat 处理聊天请求，使用SSE流式响应
func Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "无效的请求参数",
		})
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// 用于通知完成的channel
	done := make(chan struct{})

	// 使用SSE流式输出
	sse := func(eventType string, content interface{}) {
		data, _ := json.Marshal(SSEEvent{
			Type:    eventType,
			Content: content,
		})
		eventData := fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, data)
		c.Writer.Write([]byte(eventData))
		c.Writer.Flush()
	}

	// 调用 Siliconflow API
	go callSiliconflowAPI(req, sse, done)

	// 等待完成信号
	<-done
}

// callSiliconflowAPI 调用 Siliconflow API
func callSiliconflowAPI(req ChatRequest, sse func(string, interface{}), done chan struct{}) {
	defer close(done)

	// 获取 Siliconflow 配置
	modelCfg := etc.GlobalConfig.GetSiliconflowModelConfig()

	// 构建请求
	url := modelCfg.BaseURL + "/chat/completions"
	requestBody := map[string]interface{}{
		"model":      modelCfg.Model,
		"messages":   []map[string]string{{"role": "user", "content": req.Query}},
		"max_tokens": modelCfg.MaxTokens,
		"stream":     true,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		sse("error", "请求序列化失败: "+err.Error())
		return
	}

	// 创建 HTTP 请求
	httpReq, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		sse("error", "创建请求失败: "+err.Error())
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+modelCfg.APIKey)

	// 发送请求
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		sse("error", "请求失败: "+err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		sse("error", fmt.Sprintf("API错误: %s", string(body)))
		return
	}

	// 流式读取响应
	buf := make([]byte, 4096)
	var fullContent strings.Builder

	for {
		n, err := resp.Body.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			sse("error", "读取响应失败: "+err.Error())
			return
		}

		// 解析 SSE 数据
		data := string(buf[:n])
		lines := strings.Split(data, "\n")

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			jsonStr := line[6:]
			if jsonStr == "[DONE]" {
				// 完成
				if fullContent.Len() > 0 {
					sse("answer", fullContent.String())
				}
				sse("done", "对话结束")
				return
			}

			// 解析 JSON 响应
			var chunk map[string]interface{}
			if err := json.Unmarshal([]byte(jsonStr), &chunk); err != nil {
				continue
			}

			// 提取 delta 内容
			if choices, ok := chunk["choices"].([]interface{}); ok && len(choices) > 0 {
				if choice, ok := choices[0].(map[string]interface{}); ok {
					if delta, ok := choice["delta"].(map[string]interface{}); ok {
						if content, ok := delta["content"].(string); ok && content != "" {
							fullContent.WriteString(content)
							// 实时推送内容
							sse("thinking", content)
						}
					}
				}
			}
		}
	}

	// 如果循环正常结束，发送完成
	if fullContent.Len() > 0 {
		sse("answer", fullContent.String())
	}
	sse("done", "对话结束")
}
