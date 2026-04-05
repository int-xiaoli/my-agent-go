package schema

// Message 是对话中的一条消息
type Message struct {
	Role       string     //"user"|"assistant"|"system" 字段的作用是标识这条消息是谁说的
	Content    string     //文本内容
	ToolCalls  []ToolCall //AI决定调用的工具列表
	ToolCallID string     //工具调用ID，
}

type ToolCall struct {
	ID string //工具调用ID,唯一标识符（匹配工具结果用）

	Function struct {
		Name      string                 //工具名称
		Arguments map[string]interface{} // 参数（JSON解析后）
	}
}

// LLMResponse是LLM返回的完整响应
type LLMResponse struct {
	Content      string     //文字回复
	ToolCalls    []ToolCall //工具调用请求
	FinishReason string     //"end_turn"|"tool_use"|"max_tokens"
	Usage        *Usage     //token使用统计
}
type Usage struct {
	InputTokens  int //提示词的token数
	OutputTokens int //生成的token数
	TotalTokens  int //总token数
}

// LLMProvider represents the LLM provider type
type LLMProvider string

const (
	ProviderAnthropic LLMProvider = "anthropic"
	ProviderOpenAI    LLMProvider = "openai"
)
