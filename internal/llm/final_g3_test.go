package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestG3AmbiguousCallIDsNeverExecute(t *testing.T) {
	for _, protocol := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses} {
		for _, tc := range []struct {
			name string
			ids  [2]string
		}{
			{"duplicate", [2]string{"same", "same"}},
			{"missing", [2]string{"good", ""}},
			{"blank", [2]string{"good", "  "}},
		} {
			t.Run(protocol+"/"+tc.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if protocol == ProtocolOpenAIChat {
						calls := fmt.Sprintf(`[{"id":%q,"type":"function","function":{"name":"read","arguments":"{}"}},{"id":%q,"type":"function","function":{"name":"read","arguments":"{}"}}]`, tc.ids[0], tc.ids[1])
						fmt.Fprint(w, completion("", calls, ""))
						return
					}
					fmt.Fprintf(w, `{"status":"completed","output":[{"type":"function_call","id":"item1","call_id":%q,"name":"read","arguments":"{}"},{"type":"function_call","id":"item2","call_id":%q,"name":"read","arguments":"{}"}]}`, tc.ids[0], tc.ids[1])
				}))
				defer srv.Close()
				client := NewClient(Config{BaseURL: srv.URL, Model: "fixture", Protocol: protocol}, NewMeter(Budget{}))
				tool := Tool{Name: "read", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
					t.Error("ambiguous batch executed a tool")
					return "", nil
				}}
				_, err := client.Run(context.Background(), []Message{{Role: "user", Content: "read"}}, []Tool{tool}, LoopOptions{MaxSteps: 1})
				var protocolErr *ProtocolError
				if !errors.As(err, &protocolErr) || protocolErr.Code != "invalid_tool_call_id" {
					t.Fatalf("expected invalid_tool_call_id, got %v", err)
				}
			})
		}
	}
}
