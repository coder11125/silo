<script lang="ts">
  import { Plus, MessageSquare, Trash2, FolderOpen, ChevronDown, Pencil, Check, X, BookTemplate, Terminal, GitBranch, Database, Cable, Columns2, Settings } from '@lucide/svelte'
  import { chatState } from '../stores/chat.svelte'
  import { workspaceState } from '../stores/workspace.svelte'
  import { conversationState } from '../stores/conversation.svelte'
  import { navState, type Page } from '../stores/nav.svelte'

  let showWorkspaceMenu = $state(false)
  let renameWsId = $state<string | null>(null)
  let renameWsName = $state('')

  async function handleNewConv() {
    try {
      const conv = await conversationState.add('New conversation', workspaceState.activeWorkspace?.default_model)
      await conversationState.select(conv)
      chatState.loadFromAPI(conversationState.messages)
    } catch {}
  }

  async function handleSelectConv(conv: import('../api/client').Conversation) {
    await conversationState.select(conv)
    chatState.loadFromAPI(conversationState.messages)
  }

  async function handleDeleteConv(id: string) {
    await conversationState.remove(id)
    if (conversationState.activeConversation) {
      chatState.loadFromAPI(conversationState.messages)
    } else {
      chatState.clearMessages()
    }
  }

  function startRename(ws: import('../api/client').Workspace) {
    renameWsId = ws.id
    renameWsName = ws.name
  }

  async function confirmRename() {
    if (renameWsId && renameWsName.trim()) {
      await workspaceState.rename(renameWsId, renameWsName.trim())
    }
    renameWsId = null
    renameWsName = ''
  }

  function cancelRename() {
    renameWsId = null
    renameWsName = ''
  }

  async function handleNewWorkspace() {
    const name = 'Workspace ' + (workspaceState.workspaces.length + 1)
    await workspaceState.add(name)
    showWorkspaceMenu = false
  }

  async function handleSelectWorkspace(ws: import('../api/client').Workspace) {
    workspaceState.select(ws)
    conversationState.reset()
    chatState.clearMessages()
    await conversationState.load()
    showWorkspaceMenu = false
  }
</script>

<div class="sidebar">
  <div class="header">
    <button class="workspace-btn" onclick={() => showWorkspaceMenu = !showWorkspaceMenu}>
      <FolderOpen size={14} />
      <span class="ws-name">{workspaceState.activeWorkspace?.name || 'No workspace'}</span>
      <ChevronDown size={12} />
    </button>
    {#if showWorkspaceMenu}
      <div class="ws-dropdown">
        <div class="ws-label">Workspaces</div>
        {#each workspaceState.workspaces as ws}
          {#if renameWsId === ws.id}
            <div class="ws-rename">
              <input
                type="text"
                bind:value={renameWsName}
                onkeydown={(e) => { if (e.key === 'Enter') confirmRename(); if (e.key === 'Escape') cancelRename() }}
                autofocus
              />
              <button class="ws-rename-btn" onclick={confirmRename}><Check size={12} /></button>
              <button class="ws-rename-btn" onclick={cancelRename}><X size={12} /></button>
            </div>
          {:else}
            <div class="ws-option" class:active={ws.id === workspaceState.activeWorkspace?.id} role="button" tabindex="0" onclick={() => handleSelectWorkspace(ws)} onkeydown={(e) => { if (e.key === 'Enter') handleSelectWorkspace(ws) }}>
              <span class="ws-opt-name">{ws.name}</span>
              <button class="ws-edit-btn" onclick={(e) => { e.stopPropagation(); startRename(ws) }} title="Rename"><Pencil size={11} /></button>
              {#if workspaceState.workspaces.length > 1}
                <button class="ws-del-btn" onclick={(e) => { e.stopPropagation(); workspaceState.remove(ws.id) }} title="Delete"><Trash2 size={11} /></button>
              {/if}
            </div>
          {/if}
        {/each}
        <button class="ws-option new" onclick={handleNewWorkspace}>+ New workspace</button>
      </div>
    {/if}
  </div>

  <div class="actions">
    <button class="new-btn" onclick={handleNewConv}>
      <Plus size={16} />
      New conversation
    </button>
  </div>

  <div class="conv-list">
    {#each conversationState.conversations as conv}
      <div
        class="conv-item"
        class:active={conv.id === conversationState.activeConversation?.id}
        role="button"
        tabindex="0"
        onclick={() => handleSelectConv(conv)}
        onkeydown={(e) => { if (e.key === 'Enter') handleSelectConv(conv) }}
      >
        <MessageSquare size={14} />
        <span class="conv-title">{conv.title || 'New conversation'}</span>
        <button class="delete-btn" onclick={(e) => { e.stopPropagation(); handleDeleteConv(conv.id) }} title="Delete">
          <Trash2 size={12} />
        </button>
      </div>
    {:else}
      {#if !conversationState.loading}
        <div class="empty">No conversations yet</div>
      {:else}
        <div class="empty">Loading...</div>
      {/if}
    {/each}
  </div>

  <div class="nav-section">
    <button class="nav-item" class:active={navState.current === 'chat'} onclick={() => navState.go('chat')}>
      <MessageSquare size={16} />
      <span>Chat</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'prompts'} onclick={() => navState.go('prompts')}>
      <BookTemplate size={16} />
      <span>Prompts</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'sandbox'} onclick={() => navState.go('sandbox')}>
      <Terminal size={16} />
      <span>Sandbox</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'git'} onclick={() => navState.go('git')}>
      <GitBranch size={16} />
      <span>Git</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'rag'} onclick={() => navState.go('rag')}>
      <Database size={16} />
      <span>Knowledge</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'mcp'} onclick={() => navState.go('mcp')}>
      <Cable size={16} />
      <span>MCP</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'compare'} onclick={() => navState.go('compare')}>
      <Columns2 size={16} />
      <span>Compare</span>
    </button>
    <button class="nav-item" class:active={navState.current === 'settings'} onclick={() => navState.go('settings')}>
      <Settings size={16} />
      <span>Settings</span>
    </button>
  </div>


</div>

<style>
  .sidebar {
    width: 260px;
    height: 100%;
    background: var(--bg-secondary);
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
  }

  .header {
    padding: 12px;
    position: relative;
  }

  .workspace-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 8px 10px;
    background: var(--bg-tertiary);
    border: 1px solid var(--border);
    border-radius: 8px;
    color: var(--text-primary);
    font-size: 13px;
    cursor: pointer;
    transition: all 0.15s;
  }
  .workspace-btn:hover { border-color: var(--accent); }
  .ws-name { flex: 1; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .ws-dropdown {
    position: absolute;
    top: 100%;
    left: 12px;
    right: 12px;
    background: var(--bg-tertiary);
    border: 1px solid var(--border);
    border-radius: 8px;
    z-index: 50;
    box-shadow: 0 8px 24px rgba(0,0,0,0.4);
    overflow: hidden;
  }
  .ws-label { padding: 6px 10px; font-size: 11px; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.5px; }
  .ws-option { display: flex; align-items: center; gap: 4px; width: 100%; padding: 8px 10px; text-align: left; background: none; border: none; color: var(--text-primary); font-size: 13px; cursor: pointer; }
  .ws-option:hover { background: var(--bg-secondary); }
  .ws-option.active { color: var(--accent); }
  .ws-option.new { border-top: 1px solid var(--border); color: var(--accent); justify-content: center; }
  .ws-opt-name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: left; }
  .ws-edit-btn { display: flex; align-items: center; justify-content: center; width: 22px; height: 22px; border-radius: 4px; border: none; background: none; color: var(--text-secondary); cursor: pointer; flex-shrink: 0; }
  .ws-edit-btn:hover { background: var(--bg-tertiary); color: var(--accent); }
  .ws-del-btn { display: flex; align-items: center; justify-content: center; width: 22px; height: 22px; border-radius: 4px; border: none; background: none; color: var(--text-secondary); cursor: pointer; flex-shrink: 0; }
  .ws-del-btn:hover { background: rgba(231,76,60,0.15); color: var(--danger); }
  .ws-rename { display: flex; align-items: center; gap: 4px; padding: 6px 10px; }
  .ws-rename input { flex: 1; padding: 4px 8px; background: var(--bg-primary); border: 1px solid var(--accent); border-radius: 4px; color: var(--text-primary); font-size: 13px; outline: none; }
  .ws-rename-btn { display: flex; align-items: center; justify-content: center; width: 24px; height: 24px; border-radius: 4px; border: none; background: var(--bg-tertiary); color: var(--text-secondary); cursor: pointer; }
  .ws-rename-btn:hover { color: var(--accent); }

  .actions { padding: 0 12px 8px; }
  .new-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 8px 12px;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 8px;
    color: var(--text-secondary);
    font-size: 13px;
    cursor: pointer;
    transition: all 0.15s;
  }
  .new-btn:hover { border-color: var(--accent); color: var(--accent); }

  .conv-list { flex: 1; overflow-y: auto; padding: 4px 8px; }

  .conv-item {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 8px 10px;
    border-radius: 8px;
    border: none;
    background: none;
    color: var(--text-secondary);
    font-size: 13px;
    text-align: left;
    cursor: pointer;
    transition: all 0.15s;
    margin-bottom: 2px;
  }
  .conv-item:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .conv-item.active { background: var(--bg-tertiary); color: var(--text-primary); }
  .conv-title { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .delete-btn {
    display: flex; align-items: center; justify-content: center;
    width: 22px; height: 22px; border-radius: 4px; border: none;
    background: none; color: var(--text-secondary); cursor: pointer;
    opacity: 0; transition: all 0.15s; flex-shrink: 0;
  }
  .conv-item:hover .delete-btn { opacity: 1; }
  .delete-btn:hover { background: rgba(231,76,60,0.2); color: var(--danger); }

  .empty { padding: 16px 10px; font-size: 12px; color: var(--text-secondary); text-align: center; }

  .nav-section { padding: 4px 6px; border-top: 1px solid var(--border); }
  .nav-item {
    display: flex; align-items: center; gap: 8px; width: 100%; padding: 8px 10px;
    border-radius: 8px; border: none; background: none; color: var(--text-secondary);
    font-size: 13px; cursor: pointer; transition: all 0.15s;
  }
  .nav-item:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .nav-item.active { background: var(--bg-tertiary); color: var(--accent); }

</style>
