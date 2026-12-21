package clients

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/cohesion-org/deepseek-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sashabaranov/go-openai"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"google.golang.org/genai"
)

// ResultString renders a tool result as the string fed back to the LLM: text
// contents are concatenated, other content types are JSON-encoded.
func ResultString(result *mcp.CallToolResult) string {
	if result == nil {
		return ""
	}

	var res strings.Builder
	for _, content := range result.Content {
		switch c := content.(type) {
		case *mcp.TextContent:
			res.WriteString(c.Text)
		default:
			jsonBytes, _ := json.MarshalIndent(content, "", "  ")
			res.Write(jsonBytes)
		}
	}
	return res.String()
}

// inputSchemaParts extracts the properties and required parameter names from
// a tool input schema. On the client side the SDK decodes the server's JSON
// Schema into a generic map, so this walks that map.
func inputSchemaParts(schema any) (map[string]any, []string) {
	root, ok := schema.(map[string]any)
	if !ok {
		return nil, nil
	}

	var props map[string]any
	if p, ok := root["properties"].(map[string]any); ok {
		props = p
	}

	var required []string
	if list, ok := root["required"].([]any); ok {
		for _, item := range list {
			if s, ok := item.(string); ok {
				required = append(required, s)
			}
		}
	}
	return props, required
}

// ToolSet holds the provider representations of the same MCP tools.
// Published tool sets are read-only.
type ToolSet struct {
	routes        map[string]toolRoute
	DeepseekTools []deepseek.Tool
	VolTools      []*model.Tool
	OpenAITools   []openai.Tool
	GeminiTools   []*genai.Tool
}

func (s *ToolSet) Append(other ToolSet) {
	if len(other.routes) != 0 {
		if s.routes == nil {
			s.routes = make(map[string]toolRoute)
		}
		maps.Copy(s.routes, other.routes)
	}
	s.DeepseekTools = append(s.DeepseekTools, other.DeepseekTools...)
	s.VolTools = append(s.VolTools, other.VolTools...)
	s.OpenAITools = append(s.OpenAITools, other.OpenAITools...)
	s.GeminiTools = append(s.GeminiTools, other.GeminiTools...)
}

// CompileTools translates each input schema once, preserving MCP declaration order.
func CompileTools(tools []*mcp.Tool) ToolSet {
	set := ToolSet{
		DeepseekTools: make([]deepseek.Tool, 0, len(tools)),
		VolTools:      make([]*model.Tool, 0, len(tools)),
		OpenAITools:   make([]openai.Tool, 0, len(tools)),
		GeminiTools:   make([]*genai.Tool, 0, len(tools)),
	}
	for _, tool := range tools {
		props, required := inputSchemaParts(tool.InputSchema)
		params := deepseek.FunctionParameters{Type: "object", Properties: props, Required: required}
		set.DeepseekTools = append(set.DeepseekTools, deepseek.Tool{
			Type: "function", Function: deepseek.Function{Name: tool.Name, Description: tool.Description, Parameters: &params},
		})
		oa := &openai.FunctionDefinition{Name: tool.Name, Description: tool.Description}
		// OpenAI-compatible providers may reject an empty parameters object.
		if len(props) > 0 {
			oa.Parameters = &params
		}
		set.OpenAITools = append(set.OpenAITools, openai.Tool{Type: "function", Function: oa})
		set.VolTools = append(set.VolTools, &model.Tool{
			Type: "function", Function: &model.FunctionDefinition{
				Name: tool.Name, Description: tool.Description,
				Parameters: map[string]any{"type": "object", "properties": props, "required": required},
			},
		})
		// A schema Gemini cannot decode must not drop the tool for other providers.
		properties := make(map[string]*genai.Schema)
		if data, err := json.Marshal(props); err == nil {
			if err := json.Unmarshal(data, &properties); err != nil {
				continue
			}
		}
		set.GeminiTools = append(set.GeminiTools, &genai.Tool{
			FunctionDeclarations: []*genai.FunctionDeclaration{{
				Name: tool.Name, Description: tool.Description,
				Parameters: &genai.Schema{Type: genai.TypeObject, Properties: properties, Required: required},
			}},
		})
	}
	return set
}
