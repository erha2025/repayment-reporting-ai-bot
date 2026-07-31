package robots

import (
	"context"
	"os"
	"repayment/etc"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
)

func GetChatModel(ctx context.Context) (*openai.ChatModel, error) {
	// 获取 Siliconflow 配置
	modelCfg := etc.GlobalConfig.GetDefaultModelConfig()

	// 初始化模型
	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  modelCfg.APIKey,
		Model:   modelCfg.Model,
		BaseURL: modelCfg.BaseURL,
		ByAzure: func() bool {
			return os.Getenv("OPENAI_BY_AZURE") == "true"
		}(),
	})
	return model, err
}

func GetChatModelAgent(ctx context.Context, model *openai.ChatModel, name, description, instruction string) (*adk.ChatModelAgent, error) {
	// 创建 ChatModelAgent
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        name,
		Description: description,
		Instruction: instruction,
		Model:       model,
	})
	return agent, err
}
