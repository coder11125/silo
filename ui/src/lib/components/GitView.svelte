<script lang="ts">
  import { onMount } from 'svelte'
  import { GitBranch, GitCommit as GitCommitIcon, GitPullRequest, FileText, RefreshCw, Copy, Check } from '@lucide/svelte'
  import { gitInfo, gitDiff, gitLog, gitCommitMessage, type RepoInfo, type DiffFile, type GitCommit as GitCommitData } from '../api/client'
  import { modelState } from '../stores/models.svelte'

  let repoPath = $state('')
  let info = $state<RepoInfo | null>(null)
  let diffs = $state<DiffFile[]>([])
  let commits = $state<GitCommitData[]>([])
  let loading = $state(false)
  let error = $state<string | null>(null)
  let commitMsg = $state('')
  let commitStyle = $state('conventional')
  let generating = $state(false)
  let copied = $state(false)

  async function loadRepo() {
    if (!repoPath.trim()) return
    loading = true; error = null; info = null; diffs = []; commits = []
    try {
      info = await gitInfo(repoPath)
      diffs = await gitDiff(repoPath)
      commits = await gitLog(repoPath, 10)
    } catch (err) {
      error = String(err)
    } finally {
      loading = false
    }
  }

  async function generateCommit() {
    if (!info || !modelState.selectedModel) return
    generating = true; commitMsg = ''
    try {
      commitMsg = await gitCommitMessage(info.root, modelState.selectedModel, commitStyle)
    } catch (err) {
      commitMsg = 'Error: ' + String(err)
    } finally {
      generating = false
    }
  }

  function copyMsg() {
    navigator.clipboard.writeText(commitMsg)
    copied = true
    setTimeout(() => copied = false, 2000)
  }
</script>

<div class="git-page">
  <div class="header">
    <div class="header-left">
      <GitBranch size={20} />
      <h2>Git Integration</h2>
    </div>
  </div>

  <div class="repo-input">
    <input type="text" bind:value={repoPath} placeholder="Path to git repository..." />
    <button class="btn-primary" onclick={loadRepo} disabled={loading || !repoPath.trim()}>
        <span class:spin={loading}><RefreshCw size={14} /></span> Load
    </button>
  </div>

  {#if error}
    <div class="error-banner">{error}</div>
  {/if}

  {#if info}
    <div class="repo-info">
      <div class="info-row">
        <span class="label">Branch</span>
        <span class="value"><GitBranch size={14} /> {info.branch}</span>
      </div>
      <div class="info-row">
        <span class="label">Root</span>
        <span class="value mono">{info.root}</span>
      </div>
      {#if info.ahead > 0 || info.behind > 0}
        <div class="info-row">
          <span class="label">Sync</span>
          <span class="value">{info.ahead} ahead, {info.behind} behind</span>
        </div>
      {/if}
    </div>

    <div class="section">
      <div class="section-header">
        <FileText size={16} />
        <span>Changes ({diffs.length})</span>
      </div>
      {#if diffs.length > 0}
        <div class="diff-list">
          {#each diffs as diff}
            <div class="diff-item">
              <span class="diff-path">{diff.path}</span>
              <span class="diff-stats">
                <span class="added">+{diff.added}</span>
                <span class="removed">-{diff.removed}</span>
              </span>
            </div>
          {/each}
        </div>
      {:else}
        <div class="empty-sm">No uncommitted changes</div>
      {/if}
    </div>

    <div class="section">
      <div class="section-header">
        <GitCommitIcon size={16} />
        <span>Generate Commit Message</span>
      </div>
      <div class="commit-gen">
        <div class="gen-controls">
          <select bind:value={commitStyle}>
            <option value="conventional">Conventional</option>
            <option value="short">Short</option>
            <option value="detailed">Detailed</option>
          </select>
          <button class="btn-primary" onclick={generateCommit} disabled={generating || diffs.length === 0 || !modelState.selectedModel}>
            <GitPullRequest size={14} /> {generating ? 'Generating...' : 'Generate'}
          </button>
        </div>
        {#if commitMsg}
          <div class="commit-result">
            <pre>{commitMsg}</pre>
            <button class="icon-btn" onclick={copyMsg} title="Copy">
              {#if copied}<Check size={14} />{:else}<Copy size={14} />{/if}
            </button>
          </div>
        {/if}
      </div>
    </div>

    <div class="section">
      <div class="section-header">
        <GitCommitIcon size={16} />
        <span>Recent Commits</span>
      </div>
      <div class="commit-list">
        {#each commits as c}
          <div class="commit-item">
            <div class="commit-top">
              <span class="commit-hash">{c.hash.slice(0, 7)}</span>
              <span class="commit-author">{c.author}</span>
              <span class="commit-date">{c.date?.slice(0, 10)}</span>
            </div>
            <div class="commit-msg">{c.message}</div>
          </div>
        {/each}
      </div>
    </div>
  {/if}

  {#if !info && !loading}
    <div class="empty">Enter a path to a git repository to get started.</div>
  {/if}
</div>

<style>
  .git-page { padding: 24px; overflow-y: auto; height: 100%; }
  .header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
  .header-left { display: flex; align-items: center; gap: 10px; }
  .header-left h2 { font-size: 20px; font-weight: 700; -webkit-text-fill-color: var(--text-primary); background: none; }

  .repo-input { display: flex; gap: 8px; margin-bottom: 16px; }
  .repo-input input { flex: 1; padding: 10px 14px; background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px; color: var(--text-primary); font-size: 13px; outline: none; }
  .repo-input input:focus { border-color: var(--accent); }

  .error-banner { padding: 10px 14px; background: rgba(231,76,60,0.15); border: 1px solid rgba(231,76,60,0.3); border-radius: 8px; color: var(--danger); font-size: 13px; margin-bottom: 16px; }

  .repo-info { background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 14px; margin-bottom: 16px; }
  .info-row { display: flex; align-items: center; padding: 4px 0; font-size: 13px; }
  .label { width: 60px; color: var(--text-secondary); flex-shrink: 0; }
  .value { display: flex; align-items: center; gap: 4px; color: var(--text-primary); }
  .value.mono { font-family: 'JetBrains Mono', monospace; font-size: 12px; }

  .section { margin-bottom: 20px; }
  .section-header { display: flex; align-items: center; gap: 6px; font-size: 14px; font-weight: 600; color: var(--text-primary); margin-bottom: 10px; }

  .diff-list { border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .diff-item { display: flex; align-items: center; justify-content: space-between; padding: 8px 12px; font-size: 13px; border-bottom: 1px solid var(--border); }
  .diff-item:last-child { border-bottom: none; }
  .diff-path { color: var(--text-primary); font-family: 'JetBrains Mono', monospace; font-size: 12px; }
  .diff-stats { display: flex; gap: 6px; }
  .added { color: var(--success); }
  .removed { color: var(--danger); }

  .commit-gen { background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 10px; padding: 14px; }
  .gen-controls { display: flex; gap: 8px; margin-bottom: 10px; }
  .gen-controls select { padding: 6px 10px; background: var(--bg-secondary); border: 1px solid var(--border); border-radius: 6px; color: var(--text-primary); font-size: 13px; outline: none; }
  .commit-result { position: relative; background: var(--bg-primary); border: 1px solid var(--border); border-radius: 8px; padding: 12px; }
  .commit-result pre { margin: 0; font-size: 13px; line-height: 1.6; white-space: pre-wrap; word-break: break-word; padding-right: 30px; }
  .commit-result .icon-btn { position: absolute; top: 8px; right: 8px; }

  .commit-list { border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
  .commit-item { padding: 10px 12px; border-bottom: 1px solid var(--border); }
  .commit-item:last-child { border-bottom: none; }
  .commit-top { display: flex; gap: 10px; font-size: 11px; color: var(--text-secondary); margin-bottom: 4px; }
  .commit-hash { color: var(--accent); font-family: 'JetBrains Mono', monospace; }
  .commit-msg { font-size: 13px; color: var(--text-primary); }

  .empty { text-align: center; padding: 60px 24px; color: var(--text-secondary); font-size: 14px; }
  .empty-sm { color: var(--text-secondary); font-size: 12px; padding: 8px 0; }

  .btn-primary { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; background: var(--accent); color: white; border: none; border-radius: 8px; font-size: 13px; cursor: pointer; }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
  .icon-btn { display: inline-flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 6px; border: none; background: none; color: var(--text-secondary); cursor: pointer; }
  .icon-btn:hover { background: var(--bg-tertiary); color: var(--text-primary); }

  .spin { animation: spin 1s linear infinite; }
  @keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
</style>
