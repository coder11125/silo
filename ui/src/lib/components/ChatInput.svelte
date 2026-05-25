<script lang="ts">
  import { Send, Square, ChevronDown } from '@lucide/svelte'
  import { chatState } from '../stores/chat.svelte'
  import { modelState } from '../stores/models.svelte'

  let input = $state('')
  let showModelPicker = $state(false)

  function handleSend() {
    const text = input.trim()
    if (!text || chatState.isStreaming) return
    input = ''
    chatState.sendMessage(modelState.selectedModel, text)
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  function selectModel(name: string) {
    modelState.selectModel(name)
    showModelPicker = false
  }
</script>

<div class="chat-input">
  <div class="model-bar">
    <button class="model-picker" onclick={() => showModelPicker = !showModelPicker}>
      <span class="model-name">{modelState.selectedModel || 'Select model'}</span>
      <ChevronDown size={14} />
    </button>
    {#if showModelPicker}
      <div class="model-dropdown">
        {#each modelState.models as model}
          <button class="model-option" class:active={model.name === modelState.selectedModel} onclick={() => selectModel(model.name)}>
            {model.name}
          </button>
        {/each}
        {#if modelState.models.length === 0}
          <div class="model-option disabled">No models available</div>
        {/if}
      </div>
    {/if}
  </div>

  <div class="input-row">
    <textarea
      bind:value={input}
      onkeydown={handleKeydown}
      placeholder="Ask anything... (Shift+Enter for new line)"
      rows="1"
      disabled={chatState.isStreaming}
    ></textarea>

    <button
      class="send-btn"
      class:stop={chatState.isStreaming}
      onclick={chatState.isStreaming ? chatState.stopStreaming : handleSend}
      disabled={!input.trim() && !chatState.isStreaming}
    >
      {#if chatState.isStreaming}
        <Square size={18} />
      {:else}
        <Send size={18} />
      {/if}
    </button>
  </div>
</div>

<style>
  .chat-input {
    border-top: 1px solid var(--border);
    padding: 16px;
    background: var(--bg-secondary);
    position: relative;
  }

  .model-bar { margin-bottom: 8px; position: relative; }

  .model-picker {
    display: inline-flex; align-items: center; gap: 6px;
    padding: 4px 12px; background: var(--bg-tertiary); border: 1px solid var(--border);
    border-radius: 6px; color: var(--text-secondary); font-size: 12px; cursor: pointer; transition: all 0.15s;
  }
  .model-picker:hover { border-color: var(--accent); color: var(--text-primary); }
  .model-name { max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .model-dropdown {
    position: absolute; bottom: 100%; left: 0; margin-bottom: 4px;
    background: var(--bg-tertiary); border: 1px solid var(--border); border-radius: 8px;
    overflow: hidden; min-width: 200px; z-index: 50; box-shadow: 0 8px 24px rgba(0,0,0,0.4);
  }
  .model-option {
    display: block; width: 100%; padding: 8px 14px; text-align: left;
    background: none; border: none; color: var(--text-primary); font-size: 13px; cursor: pointer;
    transition: background 0.1s;
  }
  .model-option:hover { background: var(--bg-secondary); }
  .model-option.active { color: var(--accent); }
  .model-option.disabled { color: var(--text-secondary); cursor: default; }

  .input-row { display: flex; gap: 8px; align-items: flex-end; }

  textarea {
    flex: 1; padding: 10px 14px; background: var(--bg-tertiary); border: 1px solid var(--border);
    border-radius: 10px; color: var(--text-primary); font-size: 14px; font-family: inherit;
    resize: none; outline: none; min-height: 42px; max-height: 200px; line-height: 1.5; transition: border-color 0.15s;
  }
  textarea:focus { border-color: var(--accent); }
  textarea::placeholder { color: var(--text-secondary); }

  .send-btn {
    display: flex; align-items: center; justify-content: center;
    width: 42px; height: 42px; border-radius: 10px; border: none;
    background: var(--accent); color: white; cursor: pointer; transition: all 0.15s; flex-shrink: 0;
  }
  .send-btn:hover:not(:disabled) { background: var(--accent-hover); }
  .send-btn:disabled { opacity: 0.4; cursor: not-allowed; }
  .send-btn.stop { background: var(--danger); }
  .send-btn.stop:hover { background: #c0392b; }
</style>
