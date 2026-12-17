package chat

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNormalizeLang(t *testing.T) {
	cases := map[string]string{
		"es": "es", "en": "en", "EN": "en", "": "es",
		"fr": "es", "español": "es", " en ": "en",
	}
	for in, want := range cases {
		if got := normalizeLang(in); got != want {
			t.Errorf("normalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildInstructions(t *testing.T) {
	instr := buildInstructions("en")
	if !strings.Contains(instr, "inglés") {
		t.Errorf("buildInstructions(en) debe indicar inglés: %q", instr)
	}
	if !strings.Contains(instr, "Néstor Pons") {
		t.Errorf("buildInstructions debe incluir el prompt de prompt.md")
	}
	if !strings.Contains(instr, "prepare_contact_draft") {
		t.Errorf("buildInstructions debe explicar la herramienta de contacto")
	}
	if !strings.Contains(instr, currentDateTime()) {
		t.Errorf("buildInstructions debe incluir la fecha actual")
	}
	if got := buildInstructions("fr"); !strings.Contains(got, "español") {
		t.Errorf("idioma desconocido debe caer en español: %q", got)
	}
}

func TestNewResponsesRequest(t *testing.T) {
	t.Setenv("OPENAI_MODEL", "")
	req := newResponsesRequest("hola", "resp_123", "es", true)
	if req.Model != "gpt-5.4-mini" {
		t.Errorf("model = %q, want gpt-5.4-mini por defecto", req.Model)
	}
	if req.PrevID != "resp_123" || !req.Stream {
		t.Errorf("prevID/stream mal propagados: %+v", req)
	}
	if req.Instructions == "" {
		t.Error("instructions no puede ir vacío")
	}

	t.Setenv("OPENAI_MODEL", "gpt-5.1")
	if req := newResponsesRequest("hola", "", "es", false); req.Model != "gpt-5.1" {
		t.Errorf("model = %q, want gpt-5.1 desde OPENAI_MODEL", req.Model)
	}
}

func TestContactDraftToolIsStrictAndDoesNotSubmit(t *testing.T) {
	req := newResponsesRequest("quiero contactar", "", "es", false)
	if req.ToolChoice != "auto" || len(req.Tools) != 1 {
		t.Fatalf("request tools = %v, choice = %q", req.Tools, req.ToolChoice)
	}
	tool := req.Tools[0]
	if tool.Name != "prepare_contact_draft" || !tool.Strict {
		t.Fatalf("tool = %+v, want strict prepare_contact_draft", tool)
	}
	if len(tool.Parameters["required"].([]string)) != 3 {
		t.Fatalf("required = %v, want name, email, message", tool.Parameters["required"])
	}
	if !strings.Contains(tool.Description, "No envía el formulario") || !strings.Contains(tool.Description, "no marca la casilla") || !strings.Contains(tool.Description, "no completa Turnstile") {
		t.Fatalf("tool description must explicitly forbid submission and consent actions: %q", tool.Description)
	}
	instr := strings.Join(strings.Fields(req.Instructions), " ")
	if !strings.Contains(instr, "pregunta solo por lo que falte") || !strings.Contains(instr, "nunca afirmes que el mensaje se ha enviado") {
		t.Fatalf("instructions do not define the safe contact flow: %q", instr)
	}
}

func TestParseContactDraft(t *testing.T) {
	draft, err := parseContactDraft(`{"name":" Ada ","email":"ada@example.com","message":" Hola "}`)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Name != "Ada" || draft.Email != "ada@example.com" || draft.Message != "Hola" {
		t.Fatalf("draft = %+v, want trimmed values", draft)
	}

	invalid := []string{
		`{"name":"","email":"ada@example.com","message":"Hola"}`,
		`{"name":"Ada","email":"ada@example.com\r\nBcc:x@example.com","message":"Hola"}`,
		`{"name":"Ada","email":"not-an-email","message":"Hola"}`,
		`{"name":"Ada","email":"ada@example.com","message":" "}`,
		`{"name":"Ada","email":"ada@example.com","message":"Hola","extra":"no"}`,
	}
	for _, raw := range invalid {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseContactDraft(raw); err == nil {
				t.Fatalf("parseContactDraft(%s) unexpectedly succeeded", raw)
			}
		})
	}
}

func TestInvalidDraftReturnsToolErrorWithoutContactDraft(t *testing.T) {
	output, draft := contactToolOutput(`{"name":"Ada","email":"bad-email","message":"Hola"}`)
	if draft != nil {
		t.Fatalf("draft = %+v, want nil for invalid email", draft)
	}
	if !strings.Contains(output, "correo") && !strings.Contains(output, "válidos") {
		t.Fatalf("tool output should request valid missing data: %q", output)
	}
}

func TestResponsesRequestSerializesContactTool(t *testing.T) {
	encoded, err := json.Marshal(newResponsesRequest("hola", "", "es", false))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	tools, ok := decoded["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("serialized tools = %v", decoded["tools"])
	}
	tool := tools[0].(map[string]any)
	if tool["name"] != "prepare_contact_draft" || tool["strict"] != true {
		t.Fatalf("serialized tool = %v", tool)
	}
}

func TestReadStreamResponseCollectsFunctionCall(t *testing.T) {
	stream := strings.Join([]string{
		`data: {"type":"response.output_text.delta","delta":"Preparando"}`,
		`data: {"type":"response.completed","response":{"id":"resp_tool","output":[{"type":"function_call","name":"prepare_contact_draft","call_id":"call_contact","arguments":"{\"name\":\"Ada\",\"email\":\"ada@example.com\",\"message\":\"Hola\"}"}]}}`,
		"data: [DONE]",
		"",
	}, "\n")
	response := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(stream))}

	var streamed strings.Builder
	out, text, err := readStreamResponse(response, func(delta string) { streamed.WriteString(delta) })
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "resp_tool" || text != "Preparando" {
		t.Fatalf("response = %+v, text = %q", out, text)
	}
	if streamed.String() != text {
		t.Fatalf("streamed text = %q, want %q", streamed.String(), text)
	}
	call := findContactToolCall(out.Output)
	if call == nil || call.CallID != "call_contact" {
		t.Fatalf("function call = %+v", call)
	}
	draft, err := parseContactDraft(call.Arguments)
	if err != nil || draft.Email != "ada@example.com" {
		t.Fatalf("draft = %+v, err = %v", draft, err)
	}
}

func TestToolOutputRequestContinuesWithoutInstructionsOrTools(t *testing.T) {
	request := newToolOutputRequest("resp_tool", "call_contact", `{"ok":true}`, "gpt-4o-mini", false)
	if request.PrevID != "resp_tool" || len(request.Input) != 1 {
		t.Fatalf("request = %+v", request)
	}
	if request.Model != "gpt-4o-mini" {
		t.Fatalf("request model = %q, want gpt-4o-mini", request.Model)
	}
	if request.Instructions != "" || len(request.Tools) != 0 {
		t.Fatalf("continuation should use previous response context without redeclaring instructions/tools: %+v", request)
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	if body["model"] != "gpt-4o-mini" {
		t.Fatalf("serialized model = %v, want gpt-4o-mini", body["model"])
	}
	items := body["input"].([]any)
	item := items[0].(map[string]any)
	if item["type"] != "function_call_output" || item["call_id"] != "call_contact" || item["output"] != `{"ok":true}` {
		t.Fatalf("serialized function output = %v", item)
	}
}
