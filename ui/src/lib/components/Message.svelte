<script lang="ts">
  import { Copy, Check, User, Bot, ChevronDown } from '@lucide/svelte'
  import { onMount } from 'svelte'
  import { marked } from 'marked'
  import hljs from 'highlight.js'
  import 'highlight.js/styles/github-dark.min.css'

  interface Props {
    role: string
    content: string
    thinking?: string
    timestamp?: Date
  }

  let { role, content, thinking, timestamp }: Props = $props()
  let rendered = $state('')
  let thinkingRendered = $state('')
  let copied = $state(false)
  let thinkOpen = $state(true)

  marked.setOptions({
    breaks: true,
    gfm: true,
    highlight(code: string, lang: string) {
      if (lang && hljs.getLanguage(lang)) {
        try {
          return hljs.highlight(code, { language: lang }).value
        } catch {}
      }
      try {
        return hljs.highlightAuto(code).value
      } catch {}
      return code
    },
  })

  $effect(() => {
    rendered = marked.parse(content) as string
    thinkingRendered = thinking ? marked.parse(thinking) as string : ''
  })

  function copyMessage() {
    const text = thinking ? `**Thinking:**\n${thinking}\n\n${content}` : content
    navigator.clipboard.writeText(text)
    copied = true
    setTimeout(() => copied = false, 2000)
  }

  const isUser = $derived(role === 'user')
  const hasThinking = $derived(!!thinking)

  function formatTime(d: Date) {
    return d.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' })
  }
</script>

<div class="message" class:user={isUser}>
  <div class="avatar">
    {#if isUser}
      <User size={16} />
    {:else}
      <Bot size={16} />
    {/if}
  </div>
  <div class="bubble">
    <div class="header">
      <span class="name">{isUser ? 'You' : 'Assistant'}</span>
      {#if timestamp}
        <span class="time">{formatTime(timestamp)}</span>
      {/if}
    </div>

    {#if hasThinking}
      <div class="thinking-section">
        <button class="think-toggle" onclick={() => thinkOpen = !thinkOpen}>
          <span class="chevron" class:rotated={thinkOpen}><ChevronDown size={14} /></span>
          <span class="think-label">Thinking</span>
          {#if thinkOpen && !thinkingRendered}
            <span class="think-dots"><span>.</span><span>.</span><span>.</span></span>
          {/if}
        </button>
        {#if thinkOpen}
          <div class="thinking-content">
            {#if thinkingRendered}
              {@html thinkingRendered}
            {:else}
              <p class="loading-cursor">▊</p>
            {/if}
          </div>
        {/if}
      </div>
    {/if}

    <div class="content">
      {#if rendered}
        {@html rendered}
      {:else if !isUser && !hasThinking}
        <p class="loading-cursor">▊</p>
      {/if}
    </div>

    <div class="actions">
      <button class="action-btn" onclick={copyMessage} title="Copy">
        {#if copied}
          <Check size={14} />
        {:else}
          <Copy size={14} />
        {/if}
      </button>
    </div>
  </div>
</div>

<style>
  .message {
    display: flex;
    gap: 12px;
    padding: 16px 24px;
    animation: fadeIn 0.2s ease-out;
  }

  .message.user {
    background: var(--bg-primary);
  }

  @keyframes fadeIn {
    from { opacity: 0; transform: translateY(4px); }
    to { opacity: 1; transform: translateY(0); }
  }

  .avatar {
    width: 32px;
    height: 32px;
    border-radius: 8px;
    background: var(--bg-tertiary);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-secondary);
    flex-shrink: 0;
  }

  .message.user .avatar {
    background: var(--accent);
    color: white;
  }

  .bubble {
    flex: 1;
    min-width: 0;
  }

  .header {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 4px;
  }

  .name {
    font-size: 13px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .time {
    font-size: 11px;
    color: var(--text-secondary);
  }

  .thinking-section {
    margin: 8px 0;
    border-left: 3px solid var(--accent);
    padding-left: 12px;
  }

  .think-toggle {
    display: flex;
    align-items: center;
    gap: 6px;
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 13px;
    cursor: pointer;
    padding: 2px 0;
    font-family: inherit;
  }

  .think-toggle:hover {
    color: var(--accent);
  }

  .chevron {
    display: inline-flex;
    transition: transform 0.2s;
  }

  .chevron.rotated {
    transform: rotate(180deg);
  }

  .think-label {
    font-weight: 500;
  }

  .think-dots :global(span) {
    animation: dotPulse 1.4s infinite;
    opacity: 0;
  }
  .think-dots :global(span:nth-child(1)) { animation-delay: 0s; }
  .think-dots :global(span:nth-child(2)) { animation-delay: 0.2s; }
  .think-dots :global(span:nth-child(3)) { animation-delay: 0.4s; }

  @keyframes dotPulse {
    0%, 60%, 100% { opacity: 0; }
    30% { opacity: 1; }
  }

  .thinking-content {
    margin-top: 6px;
    font-size: 14px;
    line-height: 1.7;
    color: var(--text-secondary);
  }

  .thinking-content :global(p) {
    margin-bottom: 8px;
  }

  .thinking-content :global(p:last-child) {
    margin-bottom: 0;
  }

  .thinking-content :global(pre) {
    background: var(--bg-primary) !important;
    border: 1px solid var(--border);
  }

  .content {
    font-size: 14px;
    line-height: 1.7;
    color: var(--text-primary);
  }

  .content :global(p) {
    margin-bottom: 12px;
  }

  .content :global(p:last-child) {
    margin-bottom: 0;
  }

  .content :global(ul), .content :global(ol) {
    margin: 8px 0;
    padding-left: 24px;
  }

  .content :global(li) {
    margin-bottom: 4px;
  }

  .content :global(h1), .content :global(h2), .content :global(h3) {
    margin: 16px 0 8px;
  }

  .content :global(blockquote) {
    border-left: 3px solid var(--accent);
    padding-left: 12px;
    color: var(--text-secondary);
    margin: 8px 0;
  }

  .content :global(table) {
    border-collapse: collapse;
    width: 100%;
    margin: 8px 0;
  }

  .content :global(th), .content :global(td) {
    border: 1px solid var(--border);
    padding: 6px 10px;
    text-align: left;
    font-size: 13px;
  }

  .content :global(th) {
    background: var(--bg-tertiary);
    font-weight: 600;
  }

  .loading-cursor {
    animation: blink 1s step-end infinite;
  }

  @keyframes blink {
    50% { opacity: 0; }
  }

  .actions {
    display: flex;
    gap: 4px;
    margin-top: 8px;
    opacity: 0;
    transition: opacity 0.15s;
  }

  .bubble:hover .actions {
    opacity: 1;
  }

  .action-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: 6px;
    border: none;
    background: none;
    color: var(--text-secondary);
    cursor: pointer;
    transition: all 0.15s;
  }

  .action-btn:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }
</style>
