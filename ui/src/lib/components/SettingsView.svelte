<script lang="ts">
  import { onMount } from 'svelte'
  import { Settings, Save, Sun, Moon } from '@lucide/svelte'
  import { getSettings, updateSettings } from '../api/client'
  import { modelState } from '../stores/models.svelte'
  import { themeState } from '../stores/theme.svelte'

  let ollamaUrl = $state('http://localhost:11434')
  let defaultModel = $state('')
  let sandboxTimeout = $state('30')
  let saving = $state(false)
  let saved = $state(false)

  onMount(async () => {
    try {
      const s = await getSettings()
      if (s.ollama_url) ollamaUrl = s.ollama_url
      if (s.default_model) defaultModel = s.default_model
      if (s.sandbox_timeout) sandboxTimeout = s.sandbox_timeout
    } catch {}
  })

  async function save() {
    saving = true; saved = false
    try {
      await updateSettings({
        ollama_url: ollamaUrl,
        default_model: defaultModel,
        theme: themeState.preference,
        sandbox_timeout: sandboxTimeout,
      })
      saved = true
      setTimeout(() => saved = false, 2000)
    } catch {}
    saving = false
  }
</script>

<div class="settings-page">
  <div class="header">
    <div class="header-left">
      <Settings size={20} />
      <h2>Settings</h2>
    </div>
    <button class="btn-primary" onclick={save} disabled={saving}>
      <Save size={14} /> {saving ? 'Saving...' : saved ? 'Saved!' : 'Save'}
    </button>
  </div>

  <div class="section">
    <div class="section-header">Ollama</div>
    <div class="field">
      <label>Ollama URL</label>
      <input type="text" bind:value={ollamaUrl} placeholder="http://localhost:11434" />
      <span class="hint">The URL of your Ollama instance</span>
    </div>
    <div class="field">
      <label>Default Model</label>
      <select bind:value={defaultModel}>
        <option value="">Auto-select first available</option>
        {#each modelState.models as m}
          <option value={m.name}>{m.name}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class="section">
    <div class="section-header">Appearance</div>
    <div class="field">
      <label>Theme</label>
      <div class="theme-options">
        <button class="theme-btn" class:active={themeState.preference === 'dark'} onclick={() => themeState.setPreference('dark')}>
          <Moon size={16} /> Dark
        </button>
        <button class="theme-btn" class:active={themeState.preference === 'light'} onclick={() => themeState.setPreference('light')}>
          <Sun size={16} /> Light
        </button>
        <button class="theme-btn" class:active={themeState.preference === 'system'} onclick={() => themeState.setPreference('system')}>
          System
        </button>
      </div>
    </div>
  </div>

  <div class="section">
    <div class="section-header">Sandbox</div>
    <div class="field">
      <label>Default Timeout (seconds)</label>
      <input type="number" bind:value={sandboxTimeout} min="1" max="120" />
    </div>
  </div>
</div>

<style>
  .settings-page { padding: 24px; overflow-y: auto; height: 100%; max-width: 600px; }
  .header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 24px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }

  .section { margin-bottom: 24px; }
  .section-header { font-size: 13px; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 12px; }
  .field { margin-bottom: 16px; }
  .field label { display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: var(--text-primary); }
  .field input, .field select { width: 100%; padding: 8px 12px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 6px; color: var(--text-primary); font-size: 13px; outline: none; }
  .field input:focus, .field select:focus { border-color: var(--accent); }
  .field .hint { display: block; font-size: 11px; color: var(--text-secondary); margin-top: 4px; }

  .theme-options { display: flex; gap: 6px; }
  .theme-btn { display: flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; color: var(--text-secondary); font-size: 13px; cursor: pointer; }
  .theme-btn.active { border-color: var(--accent); color: var(--accent); background: rgba(108,92,231,0.1); }
  .theme-btn:hover { border-color: var(--accent); }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
