<script lang="ts">
  import { onMount } from 'svelte'
  import { Play, Terminal, AlertCircle, Clock, CheckCircle, XCircle } from '@lucide/svelte'
  import { executeCode, listLanguages, type SandboxResult } from '../api/client'

  let code = $state(`print("Hello from Silo!")`)
  let language = $state('python')
  let languages = $state<string[]>([])
  let result = $state<SandboxResult | null>(null)
  let running = $state(false)
  let timeout = $state(30)

  onMount(async () => {
    try { languages = await listLanguages() } catch {}
  })

  async function run() {
    running = true
    result = null
    try {
      result = await executeCode({ language, code, timeout })
    } catch (err) {
      result = { stdout: '', stderr: '', exit_code: -1, error: String(err), duration_ms: 0 }
    } finally {
      running = false
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') { e.preventDefault(); run() }
  }
</script>

<div class="sandbox-page">
  <div class="header">
    <div class="header-left">
      <Terminal size={20} />
      <h2>Code Sandbox</h2>
    </div>
    <div class="controls">
      <select bind:value={language}>
        {#each languages as lang}
          <option value={lang}>{lang}</option>
        {/each}
      </select>
      <div class="timeout">
        <Clock size={14} />
        <input type="number" bind:value={timeout} min="1" max="60" />s
      </div>
      <button class="btn-primary" onclick={run} disabled={running}>
        <Play size={16} /> {running ? 'Running...' : 'Run'} <span class="shortcut">⌘⏎</span>
      </button>
    </div>
  </div>

  <div class="workspace">
    <div class="editor-panel">
      <div class="panel-header">
        <span>main.{language === 'go' ? 'go' : language === 'python' ? 'py' : language === 'bash' ? 'sh' : 'js'}</span>
      </div>
      <textarea
        bind:value={code}
        onkeydown={handleKeydown}
        spellcheck="false"
      ></textarea>
    </div>

    <div class="output-panel">
      <div class="panel-header">
        <span>Output</span>
        {#if result}
          <div class="result-meta">
            {#if result.error}
              <span class="status error"><XCircle size={12} /> Error</span>
            {:else if result.exit_code === 0}
              <span class="status success"><CheckCircle size={12} /> Exit 0</span>
            {:else}
              <span class="status warn"><AlertCircle size={12} /> Exit {result.exit_code}</span>
            {/if}
            <span class="duration">{result.duration_ms}ms</span>
          </div>
        {/if}
      </div>
      <div class="output">
        {#if running}
          <div class="running">Running...</div>
        {:else if result?.error}
          <pre class="error">{result.error}</pre>
        {:else if result}
          {#if result.stdout}
            <pre>{result.stdout}</pre>
          {/if}
          {#if result.stderr}
            <pre class="error">{result.stderr}</pre>
          {/if}
          {#if !result.stdout && !result.stderr}
            <div class="empty-output">(no output)</div>
          {/if}
        {:else}
          <div class="empty-output">Run code to see output</div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style>
  .sandbox-page { padding: 0; display: flex; flex-direction: column; height: 100%; }
  .header { display: flex; align-items: center; justify-content: space-between; padding: 16px 24px; border-bottom: 1px solid var(--border); }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }
  .controls { display: flex; align-items: center; gap: 8px; }
  .controls select { padding: 6px 10px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 6px; color: var(--text-primary); font-size: 13px; outline: none; }
  .timeout { display: flex; align-items: center; gap: 4px; color: var(--text-secondary); font-size: 12px; }
  .timeout input { width: 36px; padding: 4px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 4px; color: var(--text-primary); font-size: 12px; text-align: center; outline: none; }
  .shortcut { color: var(--text-secondary); font-size: 11px; margin-left: 4px; }

  .workspace { flex: 1; display: flex; flex-direction: column; gap: 1px; background: var(--border); }
  .editor-panel { flex: 1; display: flex; flex-direction: column; background: var(--bg-primary); }
  .output-panel { flex: 1; display: flex; flex-direction: column; background: var(--bg-primary); }

  .panel-header { display: flex; align-items: center; justify-content: space-between; padding: 8px 16px; background: var(--bg-secondary); border-bottom: 1px solid var(--border); font-size: 12px; color: var(--text-secondary); }
  .result-meta { display: flex; align-items: center; gap: 8px; }
  .status { display: inline-flex; align-items: center; gap: 3px; font-size: 11px; }
  .status.success { color: var(--success); }
  .status.error { color: var(--danger); }
  .status.warn { color: #f39c12; }
  .duration { color: var(--text-secondary); font-size: 11px; }

  textarea {
    flex: 1;
    padding: 16px;
    background: var(--bg-primary);
    border: none;
    color: var(--text-primary);
    font-family: 'JetBrains Mono', 'Fira Code', monospace;
    font-size: 13px;
    line-height: 1.6;
    resize: none;
    outline: none;
    tab-size: 2;
  }

  .output { flex: 1; padding: 16px; overflow-y: auto; }
  .output pre { margin: 0; background: none !important; padding: 0; font-size: 13px; line-height: 1.6; white-space: pre-wrap; word-break: break-all; }
  .output pre.error { color: var(--danger); }
  .running { color: var(--accent); font-size: 13px; animation: pulse 1s ease-in-out infinite; }
  @keyframes pulse { 50% { opacity: 0.5; } }
  .empty-output { color: var(--text-secondary); font-size: 13px; }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
