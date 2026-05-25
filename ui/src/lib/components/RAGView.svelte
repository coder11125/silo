<script lang="ts">
  import { onMount } from 'svelte'
  import { Upload, FileText, Search, Trash2, Loader, Database, CheckCircle, Clock } from '@lucide/svelte'
  import { listDocuments, uploadDocument, deleteDocument, searchDocuments, type DocumentSummary, type SearchResult } from '../api/client'
  import { modelState } from '../stores/models.svelte'
  import { workspaceState } from '../stores/workspace.svelte'

  let docs = $state<DocumentSummary[]>([])
  let loading = $state(false)
  let uploading = $state(false)
  let dragOver = $state(false)
  let query = $state('')
  let searchResults = $state<SearchResult[]>([])
  let searching = $state(false)

  onMount(load)

  async function load() {
    loading = true
    try { docs = await listDocuments(workspaceState.activeWorkspace?.id) } catch {}
    loading = false
  }

  async function handleUpload(files: FileList | null) {
    if (!files?.length) return
    uploading = true
    for (const file of files) {
      try {
        await uploadDocument(file, workspaceState.activeWorkspace?.id)
      } catch {}
    }
    uploading = false
    await load()
  }

  async function remove(id: string) {
    await deleteDocument(id)
    docs = docs.filter(d => d.id !== id)
  }

  async function handleSearch() {
    if (!query.trim() || !modelState.selectedModel) return
    searching = true
    try {
      searchResults = await searchDocuments(workspaceState.activeWorkspace?.id || 'default', query, modelState.selectedModel)
    } catch {}
    searching = false
  }

  function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes}B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)}KB`
    return `${(bytes / (1024 * 1024)).toFixed(1)}MB`
  }

  let fileInput: HTMLInputElement
</script>

<div class="rag-page">
  <div class="header">
    <div class="header-left">
      <Database size={20} />
      <h2>Knowledge Base</h2>
    </div>
  </div>

  <div
    class="drop-zone"
    class:drag-over={dragOver}
    ondragover={(e) => { e.preventDefault(); dragOver = true }}
    ondragleave={() => dragOver = false}
    ondrop={(e) => { e.preventDefault(); dragOver = false; handleUpload(e.dataTransfer?.files) }}
    onclick={() => fileInput?.click()}
  >
    <Upload size={24} />
    <p>Drop files here or click to upload</p>
    <p class="hint">Supports .txt, .md, .pdf, and more</p>
    <input type="file" bind:this={fileInput} multiple hidden onchange={() => handleUpload(fileInput.files)} />
  </div>

  {#if uploading}
    <div class="uploading">
        <span class="spin"><Loader size={16} /></span> Uploading...
    </div>
  {/if}

  <div class="search-section">
    <div class="search-row">
      <input type="text" bind:value={query} placeholder="Search documents..." />
      <button class="btn-primary" onclick={handleSearch} disabled={searching || !query.trim() || !modelState.selectedModel}>
        <Search size={14} /> {searching ? 'Searching...' : 'Search'}
      </button>
    </div>
    {#if searchResults.length > 0}
      <div class="search-results">
        <div class="result-header">Search Results</div>
        {#each searchResults as r}
          <div class="result-item">
            <div class="result-score">{r.score.toFixed(3)}</div>
            <div class="result-content">{r.content.slice(0, 300)}</div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <div class="doc-list">
    {#if loading}
      <div class="empty"><span class="spin"><Loader size={16} /></span> Loading...</div>
    {:else if docs.length === 0}
      <div class="empty">No documents uploaded yet</div>
    {:else}
      {#each docs as doc}
        <div class="doc-item">
          <FileText size={16} />
          <div class="doc-info">
            <span class="doc-name">{doc.name}</span>
            <span class="doc-meta">{formatSize(doc.size)}</span>
          </div>
          <div class="doc-status">
            {#if doc.embedding_status === 'indexed'}
              <CheckCircle size={12} color="var(--success)" />
            {:else if doc.embedding_status === 'pending'}
              <Clock size={12} color="var(--text-secondary)" />
            {:else}
              <span class="failed">Failed</span>
            {/if}
          </div>
          <button class="icon-btn" onclick={() => remove(doc.id)} title="Delete"><Trash2 size={14} /></button>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .rag-page { padding: 24px; overflow-y: auto; height: 100%; }
  .header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }

  .drop-zone { border: 2px dashed var(--border); border-radius: 12px; padding: 32px; text-align: center; cursor: pointer; transition: all 0.15s; margin-bottom: 16px; color: var(--text-secondary); }
  .drop-zone:hover, .drop-zone.drag-over { border-color: var(--accent); background: rgba(108,92,231,0.05); }
  .drop-zone p { font-size: 14px; margin-top: 8px; }
  .drop-zone .hint { font-size: 12px; opacity: 0.6; }
  .drop-zone :global(svg) { opacity: 0.4; }

  .uploading { display: flex; align-items: center; gap: 8px; padding: 8px 14px; background: var(--bg-tertiary); border-radius: 8px; font-size: 13px; color: var(--text-secondary); margin-bottom: 12px; }

  .search-section { margin-bottom: 16px; }
  .search-row { display: flex; gap: 8px; }
  .search-row input { flex: 1; padding: 10px 14px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; color: var(--text-primary); font-size: 13px; outline: none; }
  .search-row input:focus { border-color: var(--accent); }

  .search-results { margin-top: 12px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 12px; }
  .result-header { font-size: 12px; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 8px; }
  .result-item { display: flex; gap: 10px; padding: 8px 0; border-bottom: 1px solid var(--border); }
  .result-item:last-child { border-bottom: none; }
  .result-score { color: var(--accent); font-size: 11px; font-family: monospace; flex-shrink: 0; width: 50px; }
  .result-content { font-size: 12px; color: var(--text-primary); line-height: 1.5; }

  .doc-list { display: flex; flex-direction: column; gap: 4px; }
  .doc-item { display: flex; align-items: center; gap: 10px; padding: 10px 12px; background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 8px; }
  .doc-info { flex: 1; display: flex; flex-direction: column; }
  .doc-name { font-size: 13px; color: var(--text-primary); }
  .doc-meta { font-size: 11px; color: var(--text-secondary); }
  .doc-status { display: flex; align-items: center; }

  .icon-btn { display: flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; }
  .icon-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

  .empty { text-align: center; padding: 40px; color: var(--text-secondary); font-size: 14px; }

  .spin { animation: spin 1s linear infinite; }
  @keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
</style>
