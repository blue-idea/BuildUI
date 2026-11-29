package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"buildui/internal/config"
	"buildui/internal/llm"
)

func TestStreamChatReturnsToolResultToModel(t *testing.T) {
	for _, finish := range []string{"stop", "length"} {
		t.Run(finish, func(t *testing.T) { testStreamChatReturnsToolResultToModel(t, finish) })
	}
}

func TestStreamChatCompletesAfterPluginRoundLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages   []llm.ChatMessage `json:"messages"`
			ToolChoice string            `json:"tool_choice"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.ToolChoice == "none" {
			last := body.Messages[len(body.Messages)-1]
			if last.Role != "tool" || last.Content != "Design references" {
				t.Errorf("final response did not receive the plugin result: %+v", last)
			}
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"Build the travel site."},"finish_reason":"stop"}]}`)
			return
		}
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"lookup","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`)
	}))
	defer server.Close()
	var calls int
	var text strings.Builder
	client := llm.NewOpenAIClient(server.URL, "", "test")
	err := client.StreamChat(context.Background(), llm.ChatRequest{
		Messages: []llm.ChatMessage{{Role: "user", Content: "Build the travel site."}},
		Tools:    []llm.ToolDefinition{{Name: "lookup", Parameters: json.RawMessage(`{"type":"object"}`)}},
		OnToolCall: func(context.Context, llm.ToolCall) (string, error) {
			calls++
			return "Design references", nil
		},
	}, func(chunk string) error { text.WriteString(chunk); return nil })
	if err != nil || calls != config.MCPToolRounds || text.String() != "Build the travel site." {
		t.Fatalf("calls=%d output=%q error=%v", calls, text.String(), err)
	}
}

func testStreamChatReturnsToolResultToModel(t *testing.T, finish string) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		var body struct {
			Messages []struct {
				Role, Content string
				CallID        string `json:"tool_call_id"`
			}
			Tools []json.RawMessage
		}
		// 忽略 assistant 工具调用的独立字段，验证末尾的 tool 消息。
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body.Tools) != 1 {
			t.Errorf("unexpected tool definitions: %v", body.Tools)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if requestCount == 1 {
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"lookup","arguments":"{\"query\":"}}]}}]}`)
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"go\"}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		last := body.Messages[len(body.Messages)-1]
		if last.Role != "tool" || last.CallID != "call_1" || last.Content != "Go docs" {
			t.Errorf("unexpected tool reply: %#v", last)
		}
		fmt.Fprintf(w, `data: {"choices":[{"delta":{"content":"Found the docs."},"finish_reason":%q}]}`+"\n", finish)
	}))
	defer server.Close()
	var output strings.Builder
	client := llm.NewOpenAIClient(server.URL, "", "test")
	err := client.StreamChat(context.Background(), llm.ChatRequest{
		Messages: []llm.ChatMessage{{Role: "user", Content: "Find Go docs"}},
		Tools:    []llm.ToolDefinition{{Name: "lookup", Parameters: json.RawMessage(`{"type":"object"}`)}},
		OnToolCall: func(_ context.Context, call llm.ToolCall) (string, error) {
			if call.Function.Name != "lookup" || call.Function.Arguments != `{"query":"go"}` {
				t.Errorf("wrong invocation: %#v", call)
			}
			return "Go docs", nil
		},
	}, func(chunk string) error { output.WriteString(chunk); return nil })
	wantErr := map[string]error{"length": llm.ErrOutputLimit}[finish]
	if !errors.Is(err, wantErr) || output.String() != "Found the docs." || requestCount != 2 {
		t.Fatalf("count=%d output=%q error=%v", requestCount, output.String(), err)
	}
}
