package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const runAsServerEnv = "XAGENT_RUN_MCPCLIENT_TEST_SERVER"

func TestMain(m *testing.M) {
	if name := os.Getenv(runAsServerEnv); name != "" {
		run := testServerFuncs[name]
		if run == nil {
			log.Fatalf("unknown test server %q", name)
		}
		_ = os.Unsetenv(runAsServerEnv)
		run()
		return
	}
	os.Exit(m.Run())
}

var testServerFuncs = map[string]func(){
	"bridge": runBridgeServer,
}

type greetInput struct {
	Name string `json:"name"`
}

type greetOutput struct {
	Greeting string `json:"greeting"`
}

func runBridgeServer() {
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "mcp-test-server", Version: "v0.0.1"}, nil)
	mcpsdk.AddTool(server, &mcpsdk.Tool{Name: "greet", Description: "Say hi"}, func(_ context.Context, _ *mcpsdk.CallToolRequest, in greetInput) (*mcpsdk.CallToolResult, greetOutput, error) {
		msg := "Hi " + in.Name
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{Text: msg},
			},
		}, greetOutput{Greeting: msg}, nil
	})
	mcpsdk.AddTool(server, &mcpsdk.Tool{Name: "fail", Description: "Always fail"}, func(_ context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, struct{}, error) {
		return nil, struct{}{}, errors.New("boom")
	})
	if err := server.Run(context.Background(), &mcpsdk.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func TestListToolsPagedFetchesAllPages(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "server", Version: "v0.0.1"}, &mcpsdk.ServerOptions{PageSize: 1})
	for _, name := range []string{"apple", "banana", "cherry"} {
		name := name
		mcpsdk.AddTool(server, &mcpsdk.Tool{Name: name, Description: name + " tool"}, func(_ context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, struct{}, error) {
			return &mcpsdk.CallToolResult{
				Content: []mcpsdk.Content{
					&mcpsdk.TextContent{Text: name},
				},
			}, struct{}{}, nil
		})
	}

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect() error = %v", err)
	}
	defer serverSession.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "client", Version: "v0.0.1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect() error = %v", err)
	}
	defer session.Close()

	got, err := listToolsPaged(ctx, session)
	if err != nil {
		t.Fatalf("listToolsPaged() error = %v", err)
	}

	var gotNames []string
	for _, tool := range got {
		gotNames = append(gotNames, tool.Name)
	}
	wantNames := []string{"apple", "banana", "cherry"}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("listToolsPaged() names = %#v, want %#v", gotNames, wantNames)
	}
}

func TestSchemaToJSON(t *testing.T) {
	t.Parallel()

	if got := string(schemaToJSON(nil)); got != `{"type":"object"}` {
		t.Fatalf("schemaToJSON(nil) = %s, want default object schema", got)
	}

	raw := schemaToJSON(&mcpsdk.Tool{
		InputSchema: &jsonschema.Schema{
			Type:        "object",
			Description: "greet input",
		},
	})
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if got["type"] != "object" {
		t.Fatalf("schemaToJSON() type = %#v, want object", got["type"])
	}
	if got["description"] != "greet input" {
		t.Fatalf("schemaToJSON() description = %#v", got["description"])
	}
}

func TestCallResultToJSON(t *testing.T) {
	t.Parallel()

	if got, err := callResultToJSON(nil); err != nil {
		t.Fatalf("callResultToJSON(nil) error = %v", err)
	} else if string(got) != `{}` {
		t.Fatalf("callResultToJSON(nil) = %s, want {}", string(got))
	}

	raw, err := callResultToJSON(&mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{Text: "hello"},
			&mcpsdk.ResourceLink{URI: "file://note.txt", Name: "note"},
		},
		StructuredContent: map[string]any{"ok": true},
		IsError:           true,
	})
	if err != nil {
		t.Fatalf("callResultToJSON() error = %v", err)
	}

	var got struct {
		Text              string         `json:"text"`
		StructuredContent map[string]any `json:"structuredContent"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !strings.Contains(got.Text, "hello") {
		t.Fatalf("callResultToJSON() text = %q, want hello", got.Text)
	}
	if !strings.Contains(got.Text, `"type":"resource_link"`) {
		t.Fatalf("callResultToJSON() text = %q, want embedded resource link json", got.Text)
	}
	if !got.IsError {
		t.Fatal("callResultToJSON() isError = false, want true")
	}
	if ok, _ := got.StructuredContent["ok"].(bool); !ok {
		t.Fatalf("callResultToJSON() structuredContent = %#v", got.StructuredContent)
	}
}

func TestConnectCommandBridgesCommandTools(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	defs, session, err := ConnectCommand(ctx, createServerCommand(t, "bridge"))
	if err != nil {
		t.Fatalf("ConnectCommand() error = %v", err)
	}
	defer session.Close()

	if len(defs) != 2 {
		t.Fatalf("ConnectCommand() returned %d tools, want 2", len(defs))
	}

	byName := make(map[string]int, len(defs))
	for i, def := range defs {
		byName[def.Name] = i
	}

	greetDef := defs[byName["greet"]]
	if !strings.Contains(string(greetDef.Parameters), `"name"`) {
		t.Fatalf("greet parameters = %s, want field name in schema", string(greetDef.Parameters))
	}
	gotRaw, err := greetDef.Run(ctx, json.RawMessage(`{"name":"user"}`))
	if err != nil {
		t.Fatalf("greet.Run() error = %v", err)
	}
	var greetRes struct {
		Text              string         `json:"text"`
		StructuredContent map[string]any `json:"structuredContent"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(gotRaw, &greetRes); err != nil {
		t.Fatalf("json.Unmarshal(greet) error = %v", err)
	}
	if greetRes.Text != "Hi user" {
		t.Fatalf("greet.Run() text = %q, want %q", greetRes.Text, "Hi user")
	}
	if greetRes.IsError {
		t.Fatal("greet.Run() isError = true, want false")
	}
	if greetRes.StructuredContent["greeting"] != "Hi user" {
		t.Fatalf("greet.Run() structuredContent = %#v", greetRes.StructuredContent)
	}

	failDef := defs[byName["fail"]]
	failRaw, err := failDef.Run(ctx, nil)
	if err != nil {
		t.Fatalf("fail.Run() error = %v", err)
	}
	var failRes struct {
		Text    string `json:"text"`
		IsError bool   `json:"isError"`
	}
	if err := json.Unmarshal(failRaw, &failRes); err != nil {
		t.Fatalf("json.Unmarshal(fail) error = %v", err)
	}
	if !failRes.IsError {
		t.Fatal("fail.Run() isError = false, want true")
	}
	if !strings.Contains(failRes.Text, "boom") {
		t.Fatalf("fail.Run() text = %q, want boom", failRes.Text)
	}
}

func createServerCommand(t *testing.T, name string) *exec.Cmd {
	t.Helper()

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() error = %v", err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), runAsServerEnv+"="+name)
	return cmd
}
