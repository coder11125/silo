<script lang="ts">
  import { onMount } from 'svelte'
  import { modelState } from '../lib/stores/models.svelte'
  import { workspaceState } from '../lib/stores/workspace.svelte'
  import { conversationState } from '../lib/stores/conversation.svelte'
  import { chatState } from '../lib/stores/chat.svelte'
  import { navState } from '../lib/stores/nav.svelte'
  import Sidebar from '../lib/components/Sidebar.svelte'
  import ChatView from '../lib/components/ChatView.svelte'
  import PromptLibrary from '../lib/components/PromptLibrary.svelte'
  import SandboxView from '../lib/components/SandboxView.svelte'
  import GitView from '../lib/components/GitView.svelte'
  import RAGView from '../lib/components/RAGView.svelte'
  import MCPView from '../lib/components/MCPView.svelte'
  import CompareView from '../lib/components/CompareView.svelte'
  import SettingsView from '../lib/components/SettingsView.svelte'

  onMount(async () => {
    await modelState.load()
    await workspaceState.load()

    if (workspaceState.activeWorkspace) {
      await conversationState.load()
      if (conversationState.conversations.length > 0) {
        await conversationState.select(conversationState.conversations[0])
      } else {
        const conv = await conversationState.add('New conversation', workspaceState.activeWorkspace.default_model)
        await conversationState.select(conv)
      }
      chatState.loadFromAPI(conversationState.messages)
    }
  })
</script>

<div class="layout">
  {#if navState.current === 'chat'}
    <Sidebar />
    <main class="main">
      <ChatView />
    </main>
  {:else}
    <nav class="compact-sidebar">
      <button class="nav-back" onclick={() => navState.go('chat')}>
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
      </button>
    </nav>
    <main class="main">
      {#if navState.current === 'prompts'}
        <PromptLibrary />
      {:else if navState.current === 'sandbox'}
        <SandboxView />
      {:else if navState.current === 'git'}
        <GitView />
      {:else if navState.current === 'rag'}
        <RAGView />
      {:else if navState.current === 'mcp'}
        <MCPView />
      {:else if navState.current === 'compare'}
        <CompareView />
      {:else if navState.current === 'settings'}
        <SettingsView />
      {/if}
    </main>
  {/if}
</div>

<style>
  .layout { display: flex; height: 100vh; overflow: hidden; }
  .main { flex: 1; display: flex; flex-direction: column; min-width: 0; }

  .compact-sidebar {
    width: 48px;
    background: var(--bg-secondary);
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    align-items: center;
    padding-top: 8px;
  }
  .nav-back {
    display: flex; align-items: center; justify-content: center;
    width: 36px; height: 36px; border-radius: 8px;
    border: none; background: var(--bg-tertiary);
    color: var(--accent); cursor: pointer;
    transition: all 0.15s;
  }
  .nav-back:hover { background: var(--accent); color: white; }
</style>
