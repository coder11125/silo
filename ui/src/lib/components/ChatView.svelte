<script lang="ts">
  import { Download } from '@lucide/svelte'
  import { chatState } from '../stores/chat.svelte'
  import { modelState } from '../stores/models.svelte'
  import { conversationState } from '../stores/conversation.svelte'
  import { exportConversation } from '../api/client'
  import Message from './Message.svelte'
  import ChatInput from './ChatInput.svelte'

  let container: HTMLDivElement
  let atBottom = $state(true)
  let showExport = $state(false)

  async function doExport(format: string) {
    if (!conversationState.activeConversation) return
    try {
      const blob = await exportConversation(conversationState.activeConversation.id, format)
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${conversationState.activeConversation.title}.${format === 'markdown' ? 'md' : format}`
      document.body.appendChild(a); a.click(); document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch {}
    showExport = false
  }

  $effect(() => {
    chatState.messages
    if (atBottom && container) {
      requestAnimationFrame(() => {
        container.scrollTop = container.scrollHeight
      })
    }
  })

  function handleScroll() {
    if (!container) return
    const threshold = 100
    atBottom = container.scrollHeight - container.scrollTop - container.clientHeight < threshold
  }
</script>

<div class="chat-view">
  <div class="messages" bind:this={container} onscroll={handleScroll}>
    {#if !conversationState.activeConversation}
      <div class="empty-state">
        <div class="empty-icon">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
          </svg>
        </div>
        <h2>Silo</h2>
        <p class="subtitle">Select or create a conversation to start</p>
        {#if modelState.models.length === 0 && !modelState.loading}
          <div class="no-models">
            <p>No Ollama models detected.</p>
            <p class="hint">Make sure Ollama is running with <code>ollama pull &lt;model&gt;</code></p>
          </div>
        {/if}
      </div>
    {:else}
      <div class="conv-header">
        <span class="conv-title">{conversationState.activeConversation.title}</span>
        <div class="header-actions">
          <div class="export-wrap">
            <button class="export-btn" onclick={() => showExport = !showExport} title="Export">
              <Download size={14} />
            </button>
            {#if showExport}
              <div class="export-dropdown">
                <button class="export-option" onclick={() => doExport('markdown')}>Markdown</button>
                <button class="export-option" onclick={() => doExport('json')}>JSON</button>
                <button class="export-option" onclick={() => doExport('text')}>Plain Text</button>
              </div>
            {/if}
          </div>
        </div>
      </div>
    {/if}
    {#if chatState.messages.length === 0 && conversationState.activeConversation}
      <div class="empty-state">
        <div class="empty-icon">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
          </svg>
        </div>
        <h2>{conversationState.activeConversation.title}</h2>
        <p class="subtitle">Send a message to begin</p>
        <div class="tips">
          <div class="tip">Ask coding questions</div>
          <div class="tip">Analyze and refactor code</div>
          <div class="tip">Generate documentation</div>
        </div>
      </div>
    {:else}
      {#each chatState.messages as msg}
        <Message role={msg.role} content={msg.content} thinking={msg.thinking} timestamp={msg.timestamp} />
      {/each}
      {#if chatState.error}
        <div class="error-banner">
          Error: {chatState.error}
        </div>
      {/if}
    {/if}
  </div>
  {#if conversationState.activeConversation}
    <ChatInput />
  {/if}
</div>

<style>
  .chat-view {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .messages {
    flex: 1;
    overflow-y: auto;
    scroll-behavior: smooth;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 40px 24px;
    text-align: center;
  }

  .empty-icon { color: var(--accent); margin-bottom: 16px; opacity: 0.6; }

  h2 {
    font-size: 28px;
    font-weight: 700;
    margin-bottom: 4px;
    background: linear-gradient(135deg, var(--accent), #a29bfe);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .subtitle { color: var(--text-secondary); font-size: 14px; margin-bottom: 24px; }

  .tips { display: flex; gap: 8px; flex-wrap: wrap; justify-content: center; }
  .tip { padding: 8px 16px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 20px; font-size: 13px; color: var(--text-secondary); }

  .no-models { margin-top: 24px; padding: 16px 24px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 12px; }
  .no-models p { font-size: 13px; color: var(--text-secondary); }
  .no-models code { background: var(--bg-secondary); }
  .hint { margin-top: 4px; font-size: 12px; opacity: 0.7; }

  .error-banner { padding: 10px 24px; background: rgba(231,76,60,0.15); color: var(--danger); font-size: 13px; border-top: 1px solid rgba(231,76,60,0.3); }

  .conv-header { display: flex; align-items: center; justify-content: space-between; padding: 8px 20px; background: var(--bg-secondary); border-bottom: 1px solid var(--border); }
  .conv-title { font-size: 14px; font-weight: 600; color: var(--text-primary); }
  .header-actions { display: flex; align-items: center; gap: 4px; }
  .export-wrap { position: relative; }
  .export-btn { display: flex; align-items: center; justify-content: center; width: 30px; height: 30px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; }
  .export-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .export-dropdown { position: absolute; right: 0; top: 100%; margin-top: 4px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; overflow: hidden; z-index: 50; box-shadow: 0 8px 24px rgba(0,0,0,0.4); min-width: 120px; }
  .export-option { display: block; width: 100%; padding: 8px 14px; text-align: left; background: none; border: none; color: var(--text-primary); font-size: 13px; cursor: pointer; }
  .export-option:hover { background: var(--bg-secondary); }
</style>
