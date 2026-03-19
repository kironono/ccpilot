package claude

import "fmt"

func ExtractDisplayText(event StreamEvent) (line string, eventType string) {
	lines := ExtractDisplayLines(event)
	if len(lines) == 0 {
		return "", ""
	}
	return lines[0].Text, lines[0].EventType
}

func ExtractDisplayLines(event StreamEvent) []LogLine {
	switch event.Type {
	case "system":
		if event.Subtype == "init" {
			return []LogLine{{Text: "Session started: " + event.SessionID, EventType: "system"}}
		}
		if event.Subtype == "api_retry" {
			text := fmt.Sprintf("Retrying (attempt %d/%d)...", event.Attempt, event.MaxRetries)
			return []LogLine{{Text: text, EventType: "system"}}
		}
	case "assistant":
		if event.Message == nil {
			return nil
		}
		var lines []LogLine
		for _, block := range event.Message.Content {
			switch block.Type {
			case "text":
				if block.Text != "" {
					lines = append(lines, LogLine{Text: block.Text, EventType: "text"})
				}
			case "tool_use":
				lines = append(lines, formatToolUse(block)...)
			}
		}
		return lines
	case "result":
		result := event.Result
		if len(result) > 200 {
			result = result[:200] + "..."
		}
		return []LogLine{{Text: "Completed: " + result, EventType: "result"}}
	}
	return nil
}

func formatToolUse(block ContentBlock) []LogLine {
	detail := extractToolDetail(block.Name, block.Input)
	if detail != "" {
		text := fmt.Sprintf("%s: %s", block.Name, detail)
		return []LogLine{{Text: text, EventType: "tool_use"}}
	}
	return []LogLine{{Text: fmt.Sprintf("Using tool: %s", block.Name), EventType: "tool_use"}}
}

func extractToolDetail(toolName string, input any) string {
	m, ok := input.(map[string]interface{})
	if !ok || m == nil {
		return ""
	}

	switch toolName {
	case "Read":
		return getStringField(m, "file_path")
	case "Edit":
		return getStringField(m, "file_path")
	case "Write":
		return getStringField(m, "file_path")
	case "Glob":
		return getStringField(m, "pattern")
	case "Grep":
		return getStringField(m, "pattern")
	case "Bash":
		return getStringField(m, "command")
	default:
		return ""
	}
}

func getStringField(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}
