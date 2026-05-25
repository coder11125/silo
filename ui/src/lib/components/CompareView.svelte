<script lang="ts">
  import { Columns2, Play, Square } from '@lucide/svelte'
  import { modelState } from '../stores/models.svelte'
  import { marked } from 'marked'
  import hljs from 'highlight.js'

  let prompt = $state('')
  let selectedModels = $state<string[]>([])
  let results = $state<Record<string, string>>({})
  let running = $state(false)
  let abortController: AbortController | null = null

  marked.setOptions({
    breaks: true, gfm: true,
    highlight(code: string, lang: string) {
      if (lang && hljs.getLanguage(lang)) return hljs.highlight(code, { language: lang }).value
      return code
    },
  })

  function toggleModel(model: string) {
    if (selectedModels.includes(model)) {
      selectedModels = selectedModels.filter(m => m !== model)
    } else {
      selectedModels = [...selectedModels, model]
    }
  }

  async function run() {
    if (!prompt.trim() || selectedModels.length < 1 || running) return

    running = true
    results = {}
    selectedModels.forEach(m => results[m] = '')
    abortController = new AbortController()

    const messages = [{ role: 'user', content: prompt }]

    try {
      const res = await fetch('http://localhost:8080/api/chat/compare', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ models: selectedModels, messages }),
        signal: abortController.signal,
      })

      if (!res.ok) { running = false; return }

      const reader = res.body?.getReader()
      if (!reader) { running = false; return }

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
            const chunk = JSON.parse(data)
            if (chunk.model && chunk.content !== undefined) {
              results[chunk.model] = (results[chunk.model] || '') + chunk.content
              results = { ...results }
            }
            if (chunk.error) {
              results[chunk.model] = 'Error: ' + chunk.error
              results = { ...results }
            }
          } catch {}
        }
      }
    } catch (err: any) {
      if (err.name !== 'AbortError') {
        selectedModels.forEach(m => { results[m] = 'Error: ' + err.message; results = { ...results } })
      }
    }
    running = false
  }
</script>

<div class="compare-page">
  <div class="header">
    <div class="header-left">
      <Columns2 size={20} />
      <h2>Model Comparison</h2>
    </div>
  </div>

  <div class="prompt-area">
    <textarea
      bind:value={prompt}
      placeholder="Enter prompt to compare across models..."
      rows="4"
    ></textarea>
  </div>

  <div class="model-picker">
    <span class="label">Models:</span>
    {#each modelState.models as m}
      <button
        class="model-chip"
        class:active={selectedModels.includes(m.name)}
        onclick={() => toggleModel(m.name)}
      >
        {m.name}
      </button>
    {/each}
  </div>

  <div class="actions">
    <button class="btn-primary" onclick={run} disabled={running || !prompt.trim() || selectedModels.length < 1}>
      {running ? 'Running...' : 'Run Comparison'}
    </button>
    {#if running}
      <button class="btn-ghost" onclick={() => { abortController?.abort(); running = false }}>
        <Square size={14} /> Stop
      </button>
    {/if}
  </div>

  {#if Object.keys(results).length > 0}
    <div class="columns" style="grid-template-columns: repeat({Math.max(1, selectedModels.length)}, 1fr)">
      {#each selectedModels as model}
        <div class="column">
          <div class="column-header">{model}</div>
          <div class="column-content">
            {#if results[model]}
              {@html marked.parse(results[model])}
            {:else if running}
              <div class="waiting">Waiting...</div>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .compare-page { padding: 24px; overflow-y: auto; height: 100%; }
  .header { display: flex; align-items: center; margin-bottom: 20px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }

  .prompt-area { margin-bottom: 12px; }
  .prompt-area textarea { width: 100%; padding: 12px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; color: var(--text-primary); font-size: 14px; font-family: inherit; resize: vertical; outline: none; }
  .prompt-area textarea:focus { border-color: var(--accent); }

  .model-picker { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; margin-bottom: 12px; }
  .label { font-size: 13px; color: var(--text-secondary); margin-right: 4px; }
  .model-chip { padding: 4px 12px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 14px; color: var(--text-secondary); font-size: 12px; cursor: pointer; transition: all 0.15s; }
  .model-chip:hover { border-color: var(--accent); }
  .model-chip.active { background: var(--accent); color: white; border-color: var(--accent); }

  .actions { display: flex; gap: 8px; margin-bottom: 20px; }

  .columns { display: grid; gap: 12px; }
  .column { background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 10px; overflow: hidden; }
  .column-header { padding: 8px 12px; background: var(--bg-tertiary); font-size: 13px; font-weight: 600; border-bottom: 1px solid var(--border); }
  .column-content { padding: 12px; font-size: 14px; line-height: 1.7; }
  .waiting { color: var(--text-secondary); font-size: 13px; }
  .column-content :global(p) { margin-bottom: 8px; }
  .column-content :global(pre) { background: var(--bg-tertiary); border-radius: 6px; padding: 12px; overflow-x: auto; }
  .column-content :global(code) { font-size: 12px; }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
  .btn-ghost { display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px; background: none; border: 1px solid var(--border); border-radius: 8px; color: var(--text-secondary); font-size: 13px; cursor: pointer; }
</style>
