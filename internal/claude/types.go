package claude

type StreamEvent struct {
	Type    string   `json:"type"`
	Subtype string   `json:"subtype,omitempty"`
	Message *Message `json:"message,omitempty"`
	Result  string   `json:"result,omitempty"`

	// system/api_retry fields
	Attempt      int    `json:"attempt,omitempty"`
	MaxRetries   int    `json:"max_retries,omitempty"`
	RetryDelayMs int    `json:"retry_delay_ms,omitempty"`
	Error        string `json:"error,omitempty"`

	SessionID string `json:"session_id,omitempty"`
}

type Message struct {
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
}

type ContentBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	Name  string `json:"name,omitempty"`
	ID    string `json:"id,omitempty"`
	Input any    `json:"input,omitempty"`
}

type LogLine struct {
	Text      string
	EventType string // "text", "tool_use", "system", "result"
}
