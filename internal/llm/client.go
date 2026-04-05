package llm

import (
	"context"
)

// Client 是所有 LLM 客户端必须实现的接口
type Client interface {
	// GenerateStream 发送消息并接收流式响应
	// callback 为 nil 时退化为普通（非流式）调用
	GenerateStream(
		ctx context.Context,
		messages []*Message, // 对话历史
		tools []map[string]any, // 工具定义（JSON Schema 格式）
		callback StreamCallback, // 流式回调（可为 nil）
	) (*LLMResponse, error)
}

// StreamCallback 接收流式事件
type StreamCallback interface {
	OnContentDelta(delta string) error                        // 文字片段到达
	OnThinkingDelta(delta string) error                       // 思考过程片段（Claude 3.7+）
	OnToolCallStart(id, name string) error                    // 工具调用开始
	OnToolCallDelta(id, partialJSON string) error             // 工具参数流式传输
	OnToolCallComplete(id string, input map[string]any) error // 工具调用完整参数
	OnUsageUpdate(usage *Usage) error                         // Token 使用量更新
}
