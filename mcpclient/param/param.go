package param

const (
	SSEType      = "sse"
	StdioType    = "stdio"
	HTTPStreamer = "http-streamer"
)

const (
	HTTPConfigType  = "http"
	StdioConfigType = "stdio"
)

type McpClientGoConfig struct {
	McpServers map[string]*MCPConfig `json:"mcpServers"`
}

func (c *McpClientGoConfig) ClearDescriptions() {
	for _, server := range c.McpServers {
		if server != nil {
			server.Description = ""
		}
	}
}

type MCPConfig struct {
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`

	Url     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`

	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`

	Disabled bool `json:"disabled,omitempty"`

	OAuth *OAuthConfig `json:"oauth,omitempty"`
}

type OAuthConfig struct {
	ClientID              string   `json:"client_id,omitEmpty"`
	ClientSecret          string   `json:"client_secret,omitempty"`
	Scopes                []string `json:"scopes,omitempty"`
	AuthServerMetadataURL string   `json:"auth_server_metadata_url,omitempty"`
	RedirectURL           string   `json:"redirect_url,omitempty"`
	PKCEEnabled           bool     `json:"pkce_enabled,omitempty"`
}

type MCPClientConf struct {
	Name        string
	Description string
	ClientType  string

	StdioConf *StdioClientConfig
	URL       string
	Headers   map[string]string
	OAuth     *OAuthConfig
}

type StdioClientConfig struct {
	Command string
	Env     []string
	Args    []string
}
