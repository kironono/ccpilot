package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

type Runner struct {
	workDir string
	prompt  string
}

func NewRunner(workDir, prompt string) *Runner {
	return &Runner{
		workDir: workDir,
		prompt:  prompt,
	}
}

func (r *Runner) Run(ctx context.Context) (<-chan StreamEvent, <-chan error) {
	events := make(chan StreamEvent, 64)
	errCh := make(chan error, 1)

	go func() {
		defer close(events)
		defer close(errCh)

		cmd := exec.CommandContext(ctx, "claude",
			"-p", r.prompt,
			"--output-format", "stream-json",
			"--verbose",
			"--allowedTools", "Read,Edit,Write,Bash",
		)
		cmd.Dir = r.workDir

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			errCh <- fmt.Errorf("stdout pipe: %w", err)
			return
		}

		if err := cmd.Start(); err != nil {
			errCh <- fmt.Errorf("start claude: %w", err)
			return
		}

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			var event StreamEvent
			if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
				continue
			}
			select {
			case events <- event:
			case <-ctx.Done():
				return
			}
		}

		if err := cmd.Wait(); err != nil {
			errCh <- fmt.Errorf("claude exited: %w", err)
		}
	}()

	return events, errCh
}

func BuildPrompt(issueNumber int, issueTitle, issueBody string) string {
	return fmt.Sprintf(
		"You are working in a GitHub repository. "+
			"Please implement the following GitHub issue.\n\n"+
			"Issue #%d: %s\n\n%s\n\n"+
			"After implementing the changes, make sure the code compiles "+
			"and any existing tests still pass. "+
			"Commit your changes with an appropriate commit message that references issue #%d.",
		issueNumber, issueTitle, issueBody, issueNumber,
	)
}
