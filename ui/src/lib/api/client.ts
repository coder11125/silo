const API_BASE = 'http://localhost:8080'

export interface OllamaModel {
  name: string
  modified_at: string
  size: number
}

export interface Message {
  id?: string
  role: 'user' | 'assistant' | 'system' | 'tool'
  content: string
  parent_id?: string
  metadata?: string
  created_at?: string
}

export interface Conversation {
  id: string
  workspace_id: string
  title: string
  model: string
  system_prompt: string
  created_at: string
  updated_at: string
}

export interface Workspace {
  id: string
  name: string
  description: string
  system_prompt: string
  default_model: string
  created_at: string
  updated_at: string
}

export interface ChatChunk {
  model: string
  created_at: string
  message: { role: string; content: string }
  done: boolean
  total_duration?: number
  prompt_eval_count?: number
  eval_count?: number
}

async function api<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText)
    throw new Error(text)
  }
  if (res.status === 204) return undefined as T
  return res.json()
}

// Models
export async function fetchModels(): Promise<OllamaModel[]> {
  return api('/api/models')
}

// Workspaces
export async function listWorkspaces(): Promise<Workspace[]> {
  return api('/api/workspaces')
}
export async function createWorkspace(data: Partial<Workspace>): Promise<Workspace> {
  return api('/api/workspaces', { method: 'POST', body: JSON.stringify(data) })
}
export async function getWorkspace(id: string): Promise<Workspace> {
  return api(`/api/workspaces/${id}`)
}
export async function updateWorkspace(id: string, data: Partial<Workspace>): Promise<Workspace> {
  return api(`/api/workspaces/${id}`, { method: 'PUT', body: JSON.stringify(data) })
}
export async function deleteWorkspace(id: string): Promise<void> {
  return api(`/api/workspaces/${id}`, { method: 'DELETE' })
}

// Conversations
export async function listConversations(wsId: string): Promise<Conversation[]> {
  return api(`/api/workspaces/${wsId}/conversations`)
}
export async function createConversation(wsId: string, data: Partial<Conversation>): Promise<Conversation> {
  return api(`/api/workspaces/${wsId}/conversations`, { method: 'POST', body: JSON.stringify(data) })
}
export async function getConversation(id: string): Promise<Conversation> {
  return api(`/api/conversations/${id}`)
}
export async function updateConversation(id: string, data: Partial<Conversation>): Promise<Conversation> {
  return api(`/api/conversations/${id}`, { method: 'PUT', body: JSON.stringify(data) })
}
export async function deleteConversation(id: string): Promise<void> {
  return api(`/api/conversations/${id}`, { method: 'DELETE' })
}

// Messages
export async function listMessages(convId: string): Promise<Message[]> {
  return api(`/api/conversations/${convId}/messages`)
}
export async function createMessage(convId: string, data: Partial<Message>): Promise<Message> {
  return api(`/api/conversations/${convId}/messages`, { method: 'POST', body: JSON.stringify(data) })
}
export async function updateMessage(id: string, data: Partial<Message>): Promise<Message> {
  return api(`/api/messages/${id}`, { method: 'PUT', body: JSON.stringify(data) })
}
export async function deleteMessage(id: string): Promise<void> {
  return api(`/api/messages/${id}`, { method: 'DELETE' })
}

// Prompts
export interface Prompt {
  id: string
  name: string
  content: string
  variables: string
  tags: string
  category: string
  created_at: string
  updated_at: string
}
export async function listPrompts(): Promise<Prompt[]> {
  return api('/api/prompts')
}
export async function createPrompt(data: Partial<Prompt>): Promise<Prompt> {
  return api('/api/prompts', { method: 'POST', body: JSON.stringify(data) })
}
export async function getPrompt(id: string): Promise<Prompt> {
  return api(`/api/prompts/${id}`)
}
export async function updatePrompt(id: string, data: Partial<Prompt>): Promise<Prompt> {
  return api(`/api/prompts/${id}`, { method: 'PUT', body: JSON.stringify(data) })
}
export async function deletePrompt(id: string): Promise<void> {
  return api(`/api/prompts/${id}`, { method: 'DELETE' })
}

// Sandbox
export interface SandboxRequest {
  language: string
  code: string
  timeout?: number
}
export interface SandboxResult {
  stdout: string
  stderr: string
  exit_code: number
  error: string
  duration_ms: number
}
export async function executeCode(req: SandboxRequest): Promise<SandboxResult> {
  return api('/api/sandbox/execute', { method: 'POST', body: JSON.stringify(req) })
}
export async function listLanguages(): Promise<string[]> {
  return api('/api/sandbox/languages')
}

// Git
export interface RepoInfo {
  path: string
  branch: string
  has_diff: boolean
  ahead: number
  behind: number
  root: string
}
export interface DiffFile {
  path: string
  added: number
  removed: number
  content: string
}
export interface GitCommit {
  hash: string
  message: string
  author: string
  date: string
}
export async function gitInfo(path: string): Promise<RepoInfo> {
  return api('/api/git/info', { method: 'POST', body: JSON.stringify({ path }) })
}
export async function gitDiff(path: string, staged?: boolean): Promise<DiffFile[]> {
  return api('/api/git/diff', { method: 'POST', body: JSON.stringify({ path, staged }) })
}
export async function gitLog(path: string, n?: number): Promise<GitCommit[]> {
  return api('/api/git/log', { method: 'POST', body: JSON.stringify({ path, n }) })
}
export async function gitFileTree(path: string): Promise<string[]> {
  return api('/api/git/tree', { method: 'POST', body: JSON.stringify({ path }) })
}
export async function gitCommitMessage(path: string, model: string, style?: string, diff?: string): Promise<string> {
  const res = await api<{ message: string }>('/api/git/commit-message', {
    method: 'POST', body: JSON.stringify({ path, model, style, diff })
  })
  return res.message
}

// Export
export async function exportConversation(id: string, format: string): Promise<Blob> {
  const res = await fetch(`${API_BASE}/api/conversations/${id}/export?format=${format}`)
  if (!res.ok) throw new Error(await res.text())
  return res.blob()
}

// RAG
export interface DocumentSummary {
  id: string; workspace_id: string; name: string; file_type: string
  size: number; embedding_status: string; created_at: string
}
export interface SearchResult {
  document_id: string; chunk_index: number; content: string; score: number
}
export async function uploadDocument(file: File, workspaceId?: string): Promise<DocumentSummary> {
  const form = new FormData()
  form.append('file', file)
  if (workspaceId) form.append('workspace_id', workspaceId)
  const res = await fetch(`${API_BASE}/api/documents/upload`, { method: 'POST', body: form })
  if (!res.ok) throw new Error(await res.text())
  return res.json()
}
export async function listDocuments(workspaceId?: string): Promise<DocumentSummary[]> {
  const qs = workspaceId ? `?workspace_id=${workspaceId}` : ''
  return api(`/api/documents${qs}`)
}
export async function deleteDocument(id: string): Promise<void> {
  return api(`/api/documents/${id}`, { method: 'DELETE' })
}
export async function searchDocuments(workspaceId: string, query: string, model: string, topK?: number): Promise<SearchResult[]> {
  return api('/api/documents/search', { method: 'POST', body: JSON.stringify({ workspace_id: workspaceId, query, model, top_k: topK || 5 }) })
}

// MCP
export interface MCPServer {
  id: string; name: string; url: string; api_key?: string
  enabled: boolean; created_at: string
}
export interface MCPTool {
  name: string; description: string; inputSchema: any
}
export async function listMCPServers(): Promise<MCPServer[]> {
  return api('/api/mcp/servers')
}
export async function createMCPServer(data: Partial<MCPServer>): Promise<MCPServer> {
  return api('/api/mcp/servers', { method: 'POST', body: JSON.stringify(data) })
}
export async function deleteMCPServer(id: string): Promise<void> {
  return api(`/api/mcp/servers/${id}`, { method: 'DELETE' })
}
export async function mcpListTools(id: string): Promise<MCPTool[]> {
  return api(`/api/mcp/servers/${id}/tools`)
}
export async function mcpCallTool(id: string, tool: string, args: Record<string, any>): Promise<any> {
  return api(`/api/mcp/servers/${id}/call`, { method: 'POST', body: JSON.stringify({ tool, args }) })
}

// Settings
export async function getSettings(): Promise<Record<string, string>> {
  return api('/api/settings')
}
export async function updateSettings(settings: Record<string, string>): Promise<Record<string, string>> {
  return api('/api/settings', { method: 'PUT', body: JSON.stringify(settings) })
}

// Chat Stream (SSE via fetch)
export function streamChat(
  model: string,
  messages: { role: string; content: string }[],
  onDelta: (content: string) => void,
  onDone: (chunk: ChatChunk) => void,
  onError: (err: string) => void,
  signal?: AbortSignal
): void {
  fetch(`${API_BASE}/api/chat/stream`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ model, messages }),
    signal,
  }).then(async (response) => {
    if (!response.ok) {
      onError(await response.text())
      return
    }
    const reader = response.body?.getReader()
    if (!reader) { onError('No response body'); return }

    const decoder = new TextDecoder()
    let buffer = ''
    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      const events = buffer.split('\n\n')
      buffer = events.pop() || ''
      for (const event of events) {
        let eventType = 'delta', data = ''
        for (const line of event.split('\n')) {
          if (line.startsWith('event: ')) eventType = line.slice(7)
          if (line.startsWith('data: ')) data = line.slice(6)
        }
        if (!data) continue
        try {
          const chunk: ChatChunk = JSON.parse(data)
          if (eventType === 'delta' && chunk.message?.content) onDelta(chunk.message.content)
          if (eventType === 'done' || chunk.done) onDone(chunk)
        } catch { /* skip malformed */ }
      }
    }
  }).catch(err => { if (err.name !== 'AbortError') onError(err.message) })
}
