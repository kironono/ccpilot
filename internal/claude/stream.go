package claude

import "fmt"

func ExtractDisplayText(event StreamEvent) (line string, eventType string) {
	switch event.Type {
	case "system":
		if event.Subtype == "init" {
			return "Session started: " + event.SessionID, "system"
		}
		if event.Subtype == "api_retry" {
			return fmt.Sprintf("Retrying (attempt %d/%d)...", event.Attempt, event.MaxRetries), "system"
		}
	case "assistant":
		if event.Message != nil {
			for _, block := range event.Message.Content {
				switch block.Type {
				case "text":
					return block.Text, "text"
				case "tool_use":
					return fmt.Sprintf("Using tool: %s", block.Name), "tool_use"
				}
			}
		}
	case "result":
		result := event.Result
		if len(result) > 200 {
			result = result[:200] + "..."
		}
		return "Completed: " + result, "result"
	}
	return "", ""
}
