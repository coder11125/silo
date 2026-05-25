<script lang="ts">
  import { onMount } from 'svelte'
  import { Plus, Search, Tag, Trash2, Edit3, Copy, Check, BookTemplate } from '@lucide/svelte'
  import { listPrompts, createPrompt, updatePrompt, deletePrompt, type Prompt } from '../api/client'

  let prompts = $state<Prompt[]>([])
  let search = $state('')
  let editing = $state<Prompt | null>(null)
  let newName = $state('')
  let newContent = $state('')
  let newCategory = $state('')
  let newTags = $state('')
  let showNew = $state(false)
  let copied = $state<string | null>(null)

  onMount(load)

  async function load() {
    try { prompts = await listPrompts() } catch {}
  }

  const filtered = $derived(
    search ? prompts.filter(p =>
      p.name.toLowerCase().includes(search.toLowerCase()) ||
      p.content.toLowerCase().includes(search.toLowerCase()) ||
      p.tags.toLowerCase().includes(search.toLowerCase())
    ) : prompts
  )

  const categories = $derived([...new Set(prompts.map(p => p.category).filter(Boolean))])

  async function saveNew() {
    if (!newName.trim() || !newContent.trim()) return
    const tags = newTags.split(',').map(t => t.trim()).filter(Boolean)
    await createPrompt({ name: newName, content: newContent, category: newCategory, tags: JSON.stringify(tags), variables: '[]' })
    newName = ''; newContent = ''; newCategory = ''; newTags = ''; showNew = false
    await load()
  }

  async function saveEdit() {
    if (!editing) return
    const tags = newTags.split(',').map(t => t.trim()).filter(Boolean)
    await updatePrompt(editing.id, { name: newName, content: newContent, category: newCategory, tags: JSON.stringify(tags), variables: '[]' } as Prompt)
    editing = null
    await load()
  }

  function startEdit(p: Prompt) {
    editing = p; newName = p.name; newContent = p.content; newCategory = p.category
    newTags = JSON.parse(p.tags || '[]').join(', ')
  }

  async function remove(id: string) {
    await deletePrompt(id)
    await load()
  }

  function copyContent(content: string) {
    navigator.clipboard.writeText(content)
    copied = content
    setTimeout(() => copied = null, 2000)
  }

  function replaceVariables(content: string): string {
    return content.replace(/\{\{(\w+)\}\}/g, '`$1`')
  }
</script>

<div class="prompts-page">
  <div class="header">
    <div class="header-left">
      <BookTemplate size={20} />
      <h2>Prompt Library</h2>
    </div>
    <button class="btn-primary" onclick={() => { showNew = !showNew; editing = null; newName = ''; newContent = ''; newCategory = ''; newTags = '' }}>
      <Plus size={16} /> New Prompt
    </button>
  </div>

  <div class="search-bar">
    <Search size={14} />
    <input type="text" bind:value={search} placeholder="Search prompts..." />
  </div>

  {#if showNew || editing}
    <div class="editor">
      <h3>{editing ? 'Edit Prompt' : 'New Prompt'}</h3>
      <input type="text" bind:value={newName} placeholder="Prompt name" />
      <div class="editor-hint">Use {'{{variable}}'} for dynamic values</div>
      <textarea bind:value={newContent} placeholder="Prompt content..." rows="8"></textarea>
      <div class="editor-row">
        <input type="text" bind:value={newCategory} placeholder="Category (optional)" />
        <input type="text" bind:value={newTags} placeholder="Tags (comma-separated)" />
      </div>
      <div class="editor-actions">
        <button class="btn-primary" onclick={editing ? saveEdit : saveNew}>
          {editing ? 'Save' : 'Create'}
        </button>
        <button class="btn-ghost" onclick={() => { showNew = false; editing = null }}>Cancel</button>
      </div>
    </div>
  {/if}

  {#each categories as cat}
    {#if filtered.filter(p => p.category === cat).length > 0}
      <div class="category-header">{cat}</div>
      <div class="prompt-grid">
        {#each filtered.filter(p => p.category === cat) as prompt}
          <div class="prompt-card">
            <div class="card-header">
              <span class="prompt-name">{prompt.name}</span>
              <div class="card-actions">
                <button class="icon-btn" onclick={() => startEdit(prompt)} title="Edit"><Edit3 size={14} /></button>
                <button class="icon-btn" onclick={() => remove(prompt.id)} title="Delete"><Trash2 size={14} /></button>
              </div>
            </div>
            <div class="prompt-preview">{replaceVariables(prompt.content.slice(0, 200))}</div>
            {#if prompt.content.length > 200}<div class="more">...</div>{/if}
            <div class="card-footer">
              {#each JSON.parse(prompt.tags || '[]') as tag}
                <span class="tag"><Tag size={10} />{tag}</span>
              {/each}
              <button class="icon-btn copy" onclick={() => copyContent(prompt.content)} title="Copy prompt">
                {#if copied === prompt.content}<Check size={14} />{:else}<Copy size={14} />{/if}
              </button>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  {/each}

  {#if filtered.filter(p => !p.category).length > 0}
    <div class="category-header">Uncategorized</div>
    <div class="prompt-grid">
      {#each filtered.filter(p => !p.category) as prompt}
        <div class="prompt-card">
          <div class="card-header">
            <span class="prompt-name">{prompt.name}</span>
            <div class="card-actions">
              <button class="icon-btn" onclick={() => startEdit(prompt)}><Edit3 size={14} /></button>
              <button class="icon-btn" onclick={() => remove(prompt.id)}><Trash2 size={14} /></button>
            </div>
          </div>
          <div class="prompt-preview">{replaceVariables(prompt.content.slice(0, 200))}</div>
          {#if prompt.content.length > 200}<div class="more">...</div>{/if}
          <div class="card-footer">
            {#each JSON.parse(prompt.tags || '[]') as tag}
              <span class="tag"><Tag size={10} />{tag}</span>
            {/each}
            <button class="icon-btn copy" onclick={() => copyContent(prompt.content)}>
              {#if copied === prompt.content}<Check size={14} />{:else}<Copy size={14} />{/if}
            </button>
          </div>
        </div>
      {/each}
    </div>
  {/if}

  {#if filtered.length === 0}
    <div class="empty">No prompts yet. Create one to get started.</div>
  {/if}
</div>

<style>
  .prompts-page { padding: 24px; overflow-y: auto; height: 100%; }
  .header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }
  .search-bar { display: flex; align-items: center; gap: 8px; padding: 8px 12px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; margin-bottom: 16px; color: var(--text-secondary); }
  .search-bar input { flex: 1; background: none; border: none; color: var(--text-primary); font-size: 13px; outline: none; }

  .editor { background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 16px; }
  .editor h3 { font-size: 15px; font-weight: 600; margin-bottom: 12px; }
  .editor input, .editor textarea { width: 100%; padding: 8px 10px; background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 6px; color: var(--text-primary); font-size: 13px; outline: none; margin-bottom: 8px; }
  .editor textarea { font-family: 'JetBrains Mono', monospace; font-size: 12px; resize: vertical; }
  .editor input:focus, .editor textarea:focus { border-color: var(--accent); }
  .editor-hint { font-size: 11px; color: var(--text-secondary); margin-bottom: 8px; }
  .editor-row { display: flex; gap: 8px; }
  .editor-row input { flex: 1; }
  .editor-actions { display: flex; gap: 6px; margin-top: 4px; }

  .category-header { font-size: 13px; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.5px; margin: 16px 0 8px; }
  .prompt-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 8px; }
  .prompt-card { background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 10px; padding: 14px; transition: border-color 0.15s; }
  .prompt-card:hover { border-color: var(--accent); }
  .card-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
  .prompt-name { font-size: 14px; font-weight: 600; color: var(--text-primary); }
  .card-actions { display: flex; gap: 2px; }
  .prompt-preview { font-size: 12px; color: var(--text-secondary); line-height: 1.6; font-family: 'JetBrains Mono', monospace; white-space: pre-wrap; }
  .more { color: var(--text-secondary); font-size: 12px; }
  .card-footer { display: flex; align-items: center; gap: 4px; margin-top: 10px; flex-wrap: wrap; }
  .tag { display: inline-flex; align-items: center; gap: 3px; padding: 2px 8px; background: var(--bg-tertiary); border-radius: 10px; font-size: 11px; color: var(--text-secondary); }
  .tag :global(svg) { opacity: 0.5; }

  .icon-btn { display: flex; align-items: center; justify-content: center; width: 26px; height: 26px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; transition: all 0.15s; }
  .icon-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }
  .icon-btn.copy { margin-left: auto; }
  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover { background: var(--accent-hover); }
  .btn-ghost { padding: 8px 14px; background: none; border: 1px solid var(--border); border-radius: 8px; color: var(--text-secondary); font-size: 13px; cursor: pointer; }
  .empty { text-align: center; padding: 40px; color: var(--text-secondary); font-size: 14px; }
</style>
