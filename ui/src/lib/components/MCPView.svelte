<script lang="ts">
  import { onMount } from 'svelte'
  import { Cable, Plus, Trash2, List, Play, Server } from '@lucide/svelte'
  import { listMCPServers, createMCPServer, deleteMCPServer, mcpListTools, mcpCallTool, type MCPServer, type MCPTool } from '../api/client'

  let servers = $state<MCPServer[]>([])
  let showNew = $state(false)
  let newName = $state('')
  let newUrl = $state('')
  let newApiKey = $state('')
  let tools = $state<MCPTool[]>([])
  let selectedServer = $state<string | null>(null)
  let toolResult = $state<string>('')
  let loading = $state(false)

  onMount(load)

  async function load() {
    try { servers = await listMCPServers() } catch {}
  }

  async function addServer() {
    if (!newName.trim() || !newUrl.trim()) return
    await createMCPServer({ name: newName, url: newUrl, api_key: newApiKey, enabled: true } as MCPServer)
    newName = ''; newUrl = ''; newApiKey = ''; showNew = false
    await load()
  }

  async function remove(id: string) {
    await deleteMCPServer(id)
    servers = servers.filter(s => s.id !== id)
    if (selectedServer === id) { selectedServer = null; tools = [] }
  }

  async function listTools(id: string) {
    selectedServer = id; loading = true; toolResult = ''
    try { tools = await mcpListTools(id) } catch { tools = [] }
    loading = false
  }

  async function callTool(serverId: string, tool: string) {
    loading = true; toolResult = ''
    try {
      const res = await mcpCallTool(serverId, tool, {})
      toolResult = JSON.stringify(res, null, 2)
    } catch (err) { toolResult = String(err) }
    loading = false
  }
</script>

<div class="mcp-page">
  <div class="header">
    <div class="header-left">
      <Cable size={20} />
      <h2>MCP Servers</h2>
    </div>
    <button class="btn-primary" onclick={() => showNew = !showNew}>
      <Plus size={16} /> Add Server
    </button>
  </div>

  {#if showNew}
    <div class="new-server">
      <input type="text" bind:value={newName} placeholder="Server name..." />
      <input type="text" bind:value={newUrl} placeholder="URL (e.g., http://localhost:3001)" />
      <input type="text" bind:value={newApiKey} placeholder="API key (optional)" />
      <div class="form-actions">
        <button class="btn-primary" onclick={addServer}>Add</button>
        <button class="btn-ghost" onclick={() => showNew = false}>Cancel</button>
      </div>
    </div>
  {/if}

  <div class="server-list">
    {#each servers as srv}
      <div class="server-card">
        <div class="server-info">
          <Server size={16} />
          <div>
            <div class="server-name">{srv.name}</div>
            <div class="server-url">{srv.url}</div>
          </div>
        </div>
        <div class="server-actions">
          <button class="icon-btn" onclick={() => listTools(srv.id)} title="List tools"><List size={14} /></button>
          <button class="icon-btn" onclick={() => remove(srv.id)} title="Delete"><Trash2 size={14} /></button>
        </div>
      </div>
    {:else}
      <div class="empty">No MCP servers configured</div>
    {/each}
  </div>

  {#if selectedServer}
    <div class="tools-section">
      <div class="section-header">
        <List size={16} />
        <span>Tools</span>
      </div>
      {#if loading}
        <div class="empty-sm">Loading...</div>
      {:else if tools.length === 0}
        <div class="empty-sm">No tools available</div>
      {:else}
        {#each tools as tool}
          <div class="tool-item">
            <div class="tool-header">
              <Play size={14} />
              <span class="tool-name">{tool.name}</span>
              <button class="btn-sm" onclick={() => callTool(selectedServer, tool.name)}>Run</button>
            </div>
            {#if tool.description}
              <div class="tool-desc">{tool.description}</div>
            {/if}
          </div>
        {/each}
      {/if}

      {#if toolResult}
        <div class="tool-result">
          <div class="result-label">Result</div>
          <pre>{toolResult}</pre>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .mcp-page { padding: 24px; overflow-y: auto; height: 100%; }
  .header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }

  .new-server { background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 16px; }
  .new-server input { width: 100%; padding: 8px 10px; background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 6px; color: var(--text-primary); font-size: 13px; outline: none; margin-bottom: 8px; }
  .new-server input:focus { border-color: var(--accent); }
  .form-actions { display: flex; gap: 6px; }

  .server-list { display: flex; flex-direction: column; gap: 6px; margin-bottom: 20px; }
  .server-card { display: flex; align-items: center; justify-content: space-between; padding: 12px 14px; background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 10px; }
  .server-info { display: flex; align-items: center; gap: 10px; }
  .server-name { font-size: 14px; font-weight: 500; }
  .server-url { font-size: 11px; color: var(--text-secondary); font-family: monospace; }
  .server-actions { display: flex; gap: 4px; }

  .tools-section { background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 14px; }
  .section-header { display: flex; align-items: center; gap: 6px; font-size: 14px; font-weight: 600; margin-bottom: 12px; }

  .tool-item { padding: 10px 0; border-bottom: 1px solid var(--border); }
  .tool-item:last-child { border-bottom: none; }
  .tool-header { display: flex; align-items: center; gap: 8px; }
  .tool-name { flex: 1; font-size: 13px; font-weight: 500; }
  .tool-desc { font-size: 12px; color: var(--text-secondary); margin-top: 4px; margin-left: 22px; }

  .tool-result { margin-top: 12px; padding: 12px; background: var(--bg-primary); border: 1px solid var(--border); border-radius: 8px; }
  .result-label { font-size: 11px; color: var(--text-secondary); text-transform: uppercase; margin-bottom: 6px; }
  .tool-result pre { margin: 0; font-size: 12px; line-height: 1.5; white-space: pre-wrap; }

  .icon-btn { display: flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; }
  .icon-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover { background: var(--accent-hover); }
  .btn-ghost { padding: 8px 14px; background: none; border: 1px solid var(--border); border-radius: 8px; color: var(--text-secondary); font-size: 13px; cursor: pointer; }
  .btn-sm { padding: 4px 10px; background: var(--accent); color: white; border: none; border-radius: 4px; font-size: 11px; cursor: pointer; }

  .empty { text-align: center; padding: 40px; color: var(--text-secondary); font-size: 14px; }
  .empty-sm { color: var(--text-secondary); font-size: 12px; padding: 8px 0; }
</style>
