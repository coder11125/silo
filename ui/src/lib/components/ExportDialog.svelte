<script lang="ts">
  import { Download, X, FileText, FileCode, FileType } from '@lucide/svelte'
  import { exportConversation } from '../api/client'
  import { conversationState } from '../stores/conversation.svelte'

  let { show = false } = $props()
  let showClose = $state(false)

  // Use createEventDispatcher-like approach
  let _resolve: ((value: boolean) => void) | null = null

  export function open() {
    showClose = true
    return new Promise<boolean>((resolve) => {
      _resolve = resolve
    })
  }

  export function close() {
    showClose = false
    if (_resolve) { _resolve(false); _resolve = null }
  }

  async function doExport(format: string) {
    if (!conversationState.activeConversation) return
    try {
      const blob = await exportConversation(conversationState.activeConversation.id, format)
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `${conversationState.activeConversation.title}.${format === 'markdown' ? 'md' : format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch {}
    close()
  }
</script>

{#if showClose}
  <div class="overlay" onclick={close}>
    <div class="dialog" onclick={(e) => e.stopPropagation()}>
      <div class="dialog-header">
        <h3>Export Conversation</h3>
        <button class="close-btn" onclick={close}><X size={16} /></button>
      </div>
      <div class="dialog-body">
        <p class="hint">Export "{conversationState.activeConversation?.title}" as:</p>
        <div class="format-list">
          <button class="format-btn" onclick={() => doExport('markdown')}>
            <FileText size={20} />
            <div class="format-info">
              <span class="format-name">Markdown</span>
              <span class="format-desc">Readable with headers and formatting</span>
            </div>
          </button>
          <button class="format-btn" onclick={() => doExport('json')}>
            <FileCode size={20} />
            <div class="format-info">
              <span class="format-name">JSON</span>
              <span class="format-desc">Machine-readable structured data</span>
            </div>
          </button>
          <button class="format-btn" onclick={() => doExport('text')}>
            <FileType size={20} />
            <div class="format-info">
              <span class="format-name">Plain Text</span>
              <span class="format-desc">Simple text format</span>
            </div>
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .overlay {
    position: fixed; inset: 0; background: rgba(0,0,0,0.6); display: flex; align-items: center; justify-content: center; z-index: 100;
  }
  .dialog {
    background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 14px; width: 400px; box-shadow: 0 16px 48px rgba(0,0,0,0.5);
  }
  .dialog-header { display: flex; align-items: center; justify-content: space-between; padding: 16px 20px; border-bottom: 1px solid var(--border); }
  .dialog-header h3 { font-size: 16px; font-weight: 600; }
  .close-btn { display: flex; padding: 4px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; }
  .close-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .dialog-body { padding: 20px; }
  .hint { font-size: 14px; color: var(--text-secondary); margin-bottom: 16px; }

  .format-list { display: flex; flex-direction: column; gap: 8px; }
  .format-btn { display: flex; align-items: center; gap: 14px; padding: 14px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; color: var(--text-primary); cursor: pointer; text-align: left; transition: all 0.15s; }
  .format-btn:hover { border-color: var(--accent); background: var(--bg-secondary); }
  .format-btn :global(svg) { color: var(--accent); flex-shrink: 0; }
  .format-info { display: flex; flex-direction: column; }
  .format-name { font-size: 14px; font-weight: 500; }
  .format-desc { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }
</style>
