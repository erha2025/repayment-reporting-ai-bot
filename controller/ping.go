package controller

import (
	"repayment/etc"
	"repayment/robots"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}

func TestChatAgent(c *gin.Context) {
	ctx := c.Request.Context()
	//初始化模型
	model, err := robots.GetChatModel(ctx)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	//初始化智能体
	agent, err := robots.GetChatModelAgent(ctx, model, etc.ChatAgentName, etc.ChatAgentDescription, etc.ChatAgentInstruction)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	// 创建 Runner
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: false,
	})
	// 执行对话
	input := []adk.Message{
		schema.UserMessage("Hello, please introduce yourself."),
	}

	// ========== 非流式修改重点 ==========
	// Run 在非流式下会阻塞，一次性返回单个 event，不用 for 循环迭代
	eventStream := runner.Run(ctx, input)
	event, ok := eventStream.Next()
	if !ok {
		c.JSON(500, gin.H{
			"error": "runner no event returned",
		})
		return
	}

	// 捕获运行错误
	if event.Err != nil {
		c.JSON(500, gin.H{
			"error": event.Err.Error(),
		})
		return
	}

	// 取出完整应答消息
	msg, err := event.Output.MessageOutput.GetMessage()
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": msg.Content,
	})
}
