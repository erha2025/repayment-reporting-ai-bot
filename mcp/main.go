package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	mcpgolang "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	port := flag.Int("port", 9800, "HTTP listen port")
	flag.Parse()

	mcpServer := server.NewMCPServer(
		"mock-business-tools",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	registerAllMockTools(mcpServer)

	httpServer := server.NewStreamableHTTPServer(mcpServer)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Mock MCP server starting on %s/mcp", addr)
	if err := httpServer.Start(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}

	select {}
}

func registerAllMockTools(s *server.MCPServer) {
	s.AddTools(
		makeOutboundCallTool(),
		queryOrderByIdcardTool(),
		sendSMSTool(),
		verifyReportMaterialsTool(),
		queryRepaymentReportStatusTool(),
		queryKnowledgeBaseTool(),
		queryRepaymentReportMethodTool(),
		sendWecomMessageTool(),
		sendWecomGroupMessageTool(),
	)
}

// ── helpers ──────────────────────────────────────────

func getStringArg(req mcpgolang.CallToolRequest, key string) string {
	args := req.GetArguments()
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	return s
}

func getArrayArg(req mcpgolang.CallToolRequest, key string) []any {
	args := req.GetArguments()
	if args == nil {
		return nil
	}
	v, ok := args[key]
	if !ok {
		return nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	return arr
}

// ── Tool 1: make_outbound_call ───────────────────────

func makeOutboundCallTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("make_outbound_call",
			mcpgolang.WithDescription("根据用户提供的手机号和通知内容，发起外呼电话拨打。适用于语音通知、提醒、确认等场景。"),
			mcpgolang.WithString("mobile",
				mcpgolang.Required(),
				mcpgolang.Description("目标手机号码，需包含国家区号（如中国大陆为+86）或直接填写11位手机号"),
			),
			mcpgolang.WithString("content",
				mcpgolang.Required(),
				mcpgolang.Description("外呼电话的通知内容文本，将作为语音播报的文案"),
			),
		),
		Handler: handleMakeOutboundCall,
	}
}

func handleMakeOutboundCall(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	mobile := getStringArg(req, "mobile")
	content := getStringArg(req, "content")

	callID := fmt.Sprintf("mock-call-%d", time.Now().UnixNano())
	result := map[string]string{
		"call_id": callID,
		"status":  "calling",
		"message": fmt.Sprintf("外呼已发起，正在拨打 %s，播报内容：%s", mobile, content),
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Tool 2: query_order_by_idcard ────────────────────

func queryOrderByIdcardTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("query_order_by_idcard",
			mcpgolang.WithDescription("根据用户身份证号查询关联的订单信息，返回订单预留手机号、资方类型、打款金额及打款备注要求。适用于身份核验、订单核对、放款信息确认等场景。"),
			mcpgolang.WithString("idNum",
				mcpgolang.Required(),
				mcpgolang.Description("用户身份证号，18位中国大陆居民身份证号码"),
			),
		),
		Handler: handleQueryOrderByIdcard,
	}
}

func handleQueryOrderByIdcard(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	idNum := getStringArg(req, "idNum")

	result := map[string]string{
		"order_id":    fmt.Sprintf("ORD%s", time.Now().Format("202607150001")),
		"mobile":      "+86138****1234",
		"fund_type":   "银行消费贷",
		"loan_amount": "50000.00",
		"remark":      "首期放款，请核实身份后再行操作",
		"id_num":      idNum,
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Tool 3: send_sms ─────────────────────────────────

func sendSMSTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("send_sms",
			mcpgolang.WithDescription("根据提供的手机号、短信模板ID和短信内容，向指定手机号发送短信。适用于验证码下发、业务通知、提醒触达等场景。"),
			mcpgolang.WithString("mobile",
				mcpgolang.Required(),
				mcpgolang.Description("接收短信的目标手机号，建议包含国家区号（如+86）或直接使用11位手机号"),
			),
			mcpgolang.WithString("templateId",
				mcpgolang.Required(),
				mcpgolang.Description("短信平台分配的模板ID，用于匹配已审核的短信模板"),
			),
			mcpgolang.WithString("content",
				mcpgolang.Required(),
				mcpgolang.Description("短信正文内容，若使用模板变量则填写变量填充后的完整文本或变量JSON"),
			),
		),
		Handler: handleSendSMS,
	}
}

func handleSendSMS(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	mobile := getStringArg(req, "mobile")
	templateId := getStringArg(req, "templateId")
	content := getStringArg(req, "content")

	msgID := fmt.Sprintf("mock-sms-%d", time.Now().UnixNano())
	result := map[string]string{
		"msg_id":      msgID,
		"status":      "sent",
		"mobile":      mobile,
		"template_id": templateId,
		"content":     content,
		"message":     "短信已发送成功",
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Tool 4: verify_report_materials ──────────────────

func verifyReportMaterialsTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("verify_report_materials",
			mcpgolang.WithDescription("对用户提交的报备资料进行核对校验，包括提报文本与提报文件的完整性和合规性审查。核对不通过时返回具体错误信息。适用于资质审核、材料预审、合规检查等场景。"),
			mcpgolang.WithString("notifyText",
				mcpgolang.Required(),
				mcpgolang.Description("用户提交的提报文本内容，用于核对文本信息的完整性与合规性"),
			),
			mcpgolang.WithArray("fileList",
				mcpgolang.Required(),
				mcpgolang.Description("用户提交的提报文件列表，每个元素包含文件信息，用于核对文件的完整性与合规性"),
				mcpgolang.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"fileName": map[string]any{"type": "string", "description": "文件名称"},
						"fileUrl":  map[string]any{"type": "string", "description": "文件访问地址"},
						"fileType": map[string]any{"type": "string", "description": "文件类型，如 pdf、jpg、png、docx 等"},
					},
					"required": []string{"fileName", "fileUrl"},
				}),
			),
		),
		Handler: handleVerifyReportMaterials,
	}
}

func handleVerifyReportMaterials(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	notifyText := getStringArg(req, "notifyText")
	fileListRaw := getArrayArg(req, "fileList")

	var issues []string
	if notifyText == "" {
		issues = append(issues, "提报文本内容为空，请补充完善")
	}
	if len(fileListRaw) == 0 {
		issues = append(issues, "未提交任何文件，请上传相关资料")
	}

	passed := len(issues) == 0
	fileCount := len(fileListRaw)

	var textCheck, fileCheck string
	if passed {
		textCheck = "文本信息完整合规"
		fileCheck = fmt.Sprintf("共提交%d份文件，均符合要求", fileCount)
	} else {
		textCheck = "文本信息存在不足"
		fileCheck = fmt.Sprintf("共提交%d份文件，需要补充", fileCount)
	}

	result := map[string]any{
		"passed":      passed,
		"text_check":  textCheck,
		"file_check":  fileCheck,
		"issues":      issues,
		"notify_text": notifyText,
		"file_count":  fileCount,
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Tool 5: send_wecom_message ───────────────────────

func sendWecomMessageTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("send_wecom_message",
			mcpgolang.WithDescription("使用指定的企业微信（企微）账号，向指定好友发送消息。适用于业务通知、客户触达、内部沟通等场景。"),
			mcpgolang.WithString("sendAccount",
				mcpgolang.Required(),
				mcpgolang.Description("发送者企微账号标识，如企微用户ID、工号或登录账号"),
			),
			mcpgolang.WithString("receiveAccount",
				mcpgolang.Required(),
				mcpgolang.Description("接收者企微账号标识，即目标好友的企微用户ID或账号"),
			),
			mcpgolang.WithString("content",
				mcpgolang.Required(),
				mcpgolang.Description("待发送的消息内容文本"),
			),
		),
		Handler: handleSendWecomMessage,
	}
}

func handleSendWecomMessage(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	sendAccount := getStringArg(req, "sendAccount")
	receiveAccount := getStringArg(req, "receiveAccount")
	content := getStringArg(req, "content")

	msgID := fmt.Sprintf("mock-wecom-%d", time.Now().UnixNano())
	result := map[string]string{
		"msg_id":          msgID,
		"status":          "sent",
		"send_account":    sendAccount,
		"receive_account": receiveAccount,
		"content":         content,
		"message":         "企微消息已发送",
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Tool 6: send_wecom_group_message ─────────────────

func sendWecomGroupMessageTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("send_wecom_group_message",
			mcpgolang.WithDescription("使用指定的企业微信（企微）账号，向指定群聊发送消息。适用于群通知、业务广播、团队协作等场景。"),
			mcpgolang.WithString("sendAccount",
				mcpgolang.Required(),
				mcpgolang.Description("发送者企微账号标识，如企微用户ID、工号或登录账号"),
			),
			mcpgolang.WithString("groupName",
				mcpgolang.Required(),
				mcpgolang.Description("目标群聊的名称，用于定位需要发送消息的企微群"),
			),
			mcpgolang.WithString("content",
				mcpgolang.Required(),
				mcpgolang.Description("待发送的消息内容文本"),
			),
		),
		Handler: handleSendWecomGroupMessage,
	}
}

func handleSendWecomGroupMessage(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	sendAccount := getStringArg(req, "sendAccount")
	groupName := getStringArg(req, "groupName")
	content := getStringArg(req, "content")

	msgID := fmt.Sprintf("mock-wecom-group-%d", time.Now().UnixNano())
	result := map[string]string{
		"msg_id":       msgID,
		"status":       "sent",
		"send_account": sendAccount,
		"group_name":   groupName,
		"content":      content,
		"message":      "企微群消息已发送",
	}
	data, _ := json.Marshal(result)
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(string(data))},
	}, nil
}

// ── Voice 通道专属工具（来自 voice_demo/mcp_server） ─────

// ── Tool 7: query_repayment_report_status ─────────────

func queryRepaymentReportStatusTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("query_repayment_report_status",
			mcpgolang.WithDescription("根据用户身份证号查询还款报备情况，返回报备资料的提交状态、资方核验进度及预计完成时间。"),
			mcpgolang.WithString("idNum",
				mcpgolang.Required(),
				mcpgolang.Description("用户身份证号，18位中国大陆居民身份证号码"),
			),
		),
		Handler: handleQueryRepaymentReportStatus,
	}
}

func handleQueryRepaymentReportStatus(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(
			"目前正在等待资方进行核验，请您耐心等待，并在明日15:00查询账单是否发生变化。如果发生变化则代表还款报备已完成。",
		)},
	}, nil
}

// ── Tool 8: query_knowledge_base ─────────────────────

func queryKnowledgeBaseTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("query_knowledge_base",
			mcpgolang.WithDescription("查询知识库以获取与提报相关的标准解答。"),
			mcpgolang.WithString("question",
				mcpgolang.Required(),
				mcpgolang.Description("用户提出的与提报相关的具体问题内容"),
			),
		),
		Handler: handleQueryKnowledgeBase,
	}
}

func handleQueryKnowledgeBase(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	question := strings.ToLower(getStringArg(req, "question"))
	var ans string
	switch {
	case strings.Contains(question, "多久") || strings.Contains(question, "生效"):
		ans = "正常情况下次日可查询账单变化"
	case strings.Contains(question, "其他人") || strings.Contains(question, "别人") || strings.Contains(question, "可以吗"):
		ans = "您的订单资方是平安银行，该银行支持他人还款，但需要在提交资料时额外提供还款人的身份证正反面扫描件"
	default:
		ans = "抱歉，暂未找到相关解答"
	}
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(ans)},
	}, nil
}

// ── Tool 9: query_repayment_report_method ─────────────

func queryRepaymentReportMethodTool() server.ServerTool {
	return server.ServerTool{
		Tool: mcpgolang.NewTool("query_repayment_report_method",
			mcpgolang.WithDescription("根据用户证件号码查询对应的还款报备方式。"),
			mcpgolang.WithString("idCard",
				mcpgolang.Required(),
				mcpgolang.Description("用户身份证号码，18位中国大陆居民身份证号码"),
			),
		),
		Handler: handleQueryRepaymentReportMethod,
	}
}

func handleQueryRepaymentReportMethod(ctx context.Context, req mcpgolang.CallToolRequest) (*mcpgolang.CallToolResult, error) {
	return &mcpgolang.CallToolResult{
		Content: []mcpgolang.Content{mcpgolang.NewTextContent(
			"我来为您说明还款报备的步骤：首先，您需要向指定银行打款，打款时请严格按照要求进行备注填写。其次，打款后请进行截图，如果是柜台打款则需要拍摄打款凭单照片。完成上述两步后，您需要再次拨打400热线，在转接到打款报备线路后，向客服描述您已经完成了报备准备工作。以上就是完整的还款报备步骤。",
		)},
	}, nil
}
