package clients

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

// Bind the original name and connection to the declarations sent for this
// request. A reload must never redirect an outstanding call to another server.
type toolRoute struct {
	client *MCPClient
	name   string
}

var invalidToolChars = regexp.MustCompile("[^a-zA-Z0-9_-]")

func toolAlias(server, name string) string {
	alias := "mcp__" + server + "__" + name
	// Keep readable names when they fit the common 64-byte function name
	// limit. Escape ambiguous separators, long names and non-ASCII IDs.
	if len(alias) <= 64 && !invalidToolChars.MatchString(alias) &&
		!strings.Contains(server, "__") && !strings.HasSuffix(server, "_") {
		return alias
	}
	sum := sha256.Sum256([]byte(server + "\x00" + name))
	suffix := invalidToolChars.ReplaceAllString(name, "_")
	return fmt.Sprintf("mcp_%x_%.38s", sum[:10], suffix)
}

// ToolSet qualifies external functions before compiling provider schemas.
// Only the server name and its public description are shared with the model.
func (c *MCPClient) ToolSet() ToolSet {
	tools := c.Tools()
	routes := make(map[string]toolRoute, len(tools))
	label := c.Conf.Name
	if desc := strings.TrimSpace(c.Conf.Description); desc != "" {
		label += " - " + desc
	}
	for i, tool := range tools {
		decl := *tool
		decl.Name = toolAlias(c.Conf.Name, tool.Name)
		decl.Description = fmt.Sprintf("[%s] %s: %s", label, tool.Name, tool.Description)
		tools[i] = &decl
		routes[decl.Name] = toolRoute{client: c, name: tool.Name}
	}
	set := CompileTools(tools)
	set.routes = routes
	return set
}

// ResolveMCPTool accepts an unqualified name only when it is unique within
// this request. A task step has just the selected server's tools.
func (s ToolSet) ResolveMCPTool(name string) (*MCPClient, string, error) {
	if route, ok := s.routes[name]; ok {
		return route.client, route.name, nil
	}
	var match *MCPClient
	for _, route := range s.routes {
		if route.name == name {
			if match != nil {
				return nil, "", fmt.Errorf("ambiguous MCP tool %q: use the advertised server-qualified name", name)
			}
			match = route.client
		}
	}
	if match == nil {
		return nil, "", fmt.Errorf("tool %s not found", name)
	}
	return match, name, nil
}
