package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/tools"
)

// Runner is a minimal, OpenAI-compatible tool-calling loop.
//
// It exists because langchaingo's OpenAI functions agent unwraps the
// "__arg1" tool argument and then sends the unwrapped string back as the
// tool-call arguments on the next request, which produces invalid JSON and
// is rejected by stricter servers such as Ollama. Keeping the assistant
// message exactly as the model returned it avoids that round-trip bug.
type Runner struct {
	LLM           llms.Model
	Tools         []tools.Tool
	System        string
	MaxIterations int
	MaxTokens     int
	MaxObsChars   int
}

const defaultSystem = `You are a Kubernetes investigation assistant.
Use the provided tools to inspect the cluster. Only answer from tool output.
When a tool needs input, pass a single string in the "__arg1" field.`

func (r *Runner) Run(ctx context.Context, question string) (string, error) {
	toolMap := make(map[string]tools.Tool, len(r.Tools))
	functions := make([]llms.FunctionDefinition, 0, len(r.Tools))
	for _, t := range r.Tools {
		toolMap[t.Name()] = t
		functions = append(functions, llms.FunctionDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"__arg1": map[string]any{
						"type":        "string",
						"description": "input argument for the tool",
					},
				},
				"required": []string{"__arg1"},
			},
		})
	}

	system := r.System
	if system == "" {
		system = defaultSystem
	}
	maxIterations := r.MaxIterations
	if maxIterations <= 0 {
		maxIterations = 8
	}

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, system),
		llms.TextParts(llms.ChatMessageTypeHuman, question),
	}

	for i := 0; i < maxIterations; i++ {
		resp, err := r.LLM.GenerateContent(ctx, messages,
			llms.WithFunctions(functions),
			llms.WithMaxTokens(r.MaxTokens),
		)
		if err != nil {
			return "", err
		}
		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("model returned no choices")
		}
		choice := resp.Choices[0]
		if len(choice.ToolCalls) == 0 {
			return choice.Content, nil
		}

		// Replay the assistant message verbatim so tool-call arguments
		// (valid JSON) are sent back unchanged.
		messages = append(messages, resp.AssistantMessage())

		for _, tc := range choice.ToolCalls {
			if tc.FunctionCall == nil {
				continue
			}
			input := extractInput(tc.FunctionCall.Arguments)
			log.Printf("[TOOL] %s(%q)", tc.FunctionCall.Name, input)

			observation := r.execute(ctx, toolMap, tc.FunctionCall.Name, input)
			messages = append(messages, llms.MessageContent{
				Role: llms.ChatMessageTypeTool,
				Parts: []llms.ContentPart{
					llms.ToolCallResponse{
						ToolCallID: tc.ID,
						Name:       tc.FunctionCall.Name,
						Content:    observation,
					},
				},
			})
		}
	}
	return "", fmt.Errorf("reached max iterations (%d) without a final answer", maxIterations)
}

func (r *Runner) execute(ctx context.Context, toolMap map[string]tools.Tool, name, input string) string {
	t, ok := toolMap[name]
	if !ok {
		return fmt.Sprintf("%q is not a valid tool", name)
	}
	out, err := t.Call(ctx, input)
	if err != nil {
		return fmt.Sprintf("tool error: %v", err)
	}
	if r.MaxObsChars > 0 && len(out) > r.MaxObsChars {
		out = out[:r.MaxObsChars] + "\n...(truncated)"
	}
	return out
}

// extractInput pulls the "__arg1" string out of the tool-call arguments.
// If the arguments are not that shape, the raw string is used as-is.
func extractInput(args string) string {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(args), &parsed); err == nil {
		if v, ok := parsed["__arg1"]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return args
}
