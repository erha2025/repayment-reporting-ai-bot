package controller

import (
	"encoding/json"
	"fmt"
	"time"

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

	// 模拟大模型响应流程
	go simulateLLMResponse(req, sse, done)

	// 等待完成信号
	<-done
}

// simulateLLMResponse 模拟大模型响应
func simulateLLMResponse(req ChatRequest, sse func(string, interface{}), done chan struct{}) {
	defer close(done)

	// 思考过程
	time.Sleep(500 * time.Millisecond)
	sse("thinking", fmt.Sprintf("用户问的是: %s。我需要查询报备信息...", req.Query))

	// 思考更多
	time.Sleep(800 * time.Millisecond)
	sse("thinking", "让我分析一下需要调用的工具和参数...")

	// 工具调用
	time.Sleep(500 * time.Millisecond)
	sse("tool_call", map[string]interface{}{
		"name": "query_report",
		"arguments": map[string]interface{}{
			"session_id": req.SessionID,
			"query":      req.Query,
		},
	})

	// 工具返回结果
	time.Sleep(1000 * time.Millisecond)
	sse("tool_result", map[string]interface{}{
		"status": "success",
		"data": []map[string]interface{}{
			{
				"report_id":   "RPT001",
				"report_name": "2026年7月财务报备",
				"status":      "已提交",
				"submit_time": "2026-07-07 10:30:00",
			},
			{
				"report_id":   "RPT002",
				"report_name": "2026年Q2经营报备",
				"status":      "审核中",
				"submit_time": "2026-07-01 15:20:00",
			},
		},
	})

	// 最终回答
	time.Sleep(500 * time.Millisecond)
	sse("answer", fmt.Sprintf("根据您的查询，已找到以下报备信息：\n\n1. RPT001 - 2026年7月财务报备（状态：已提交）\n2. RPT002 - 2026年Q2经营报备（状态：审核中）\n\n如需查看详细信息，请告知。"))

	// 完成
	time.Sleep(200 * time.Millisecond)
	sse("done", "对话结束")
}
