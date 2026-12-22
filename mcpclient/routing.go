package clients

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

type toolRoute struct {
	client *MCPClient
	name   string
}

var invalidToolChars = regexp.MustCompile("[^a-zA-Z0-9_-]")

func toolAlias(server, name string) string {
	alias := "mcp__" + server + "__" + name
	if len(alias) <= 64 && !invalidToolChars.MatchString(alias) &&
		!strings.Contains(server, "__") && !strings.HasSuffix(server, "_") {
		return alias
	}
	sum := sha256.Sum256([]byte(server + "\x00" + name))
	suffix := invalidToolChars.ReplaceAllString(name, "_")
	return fmt.Sprintf("mcp_%x_%.38s", sum[:10], suffix)
}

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
