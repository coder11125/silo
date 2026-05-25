package db

type Workspace struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	SystemPrompt  string `json:"system_prompt"`
	DefaultModel  string `json:"default_model"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type Conversation struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	Title        string `json:"title"`
	Model        string `json:"model"`
	SystemPrompt string `json:"system_prompt"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type Message struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversation_id"`
	Role           string `json:"role"`
	Content        string `json:"content"`
	ParentID       string `json:"parent_id,omitempty"`
	Metadata       string `json:"metadata"`
	CreatedAt      string `json:"created_at"`
}

type Prompt struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	Variables string `json:"variables"`
	Tags      string `json:"tags"`
	Category  string `json:"category"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Document struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspace_id"`
	Name            string `json:"name"`
	Content         string `json:"content"`
	FileType        string `json:"file_type"`
	Size            int64  `json:"size"`
	EmbeddingStatus string `json:"embedding_status"`
	CreatedAt       string `json:"created_at"`
}

type MCPServer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	APIKey    string `json:"api_key,omitempty"`
	Enabled   int    `json:"enabled"`
	CreatedAt string `json:"created_at"`
}

type Setting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
