import { streamChat, createMessage, updateConversation, type Message } from '../api/client'
import { conversationState } from './conversation.svelte'

interface ChatMessage {
  id: string
  role: 'user' | 'assistant' | 'system' | 'tool'
  content: string
  thinking: string
  timestamp: Date
}

let messages = $state<ChatMessage[]>([])
let isStreaming = $state(false)
let currentModel = $state('')
let error = $state<string | null>(null)
let abortController: AbortController | null = null

function splitThink(text: string): { thinking: string; response: string } {
  const match = text.match(/^<think>([\s\S]*?)<\/think>\s*([\s\S]*)$/)
  if (match) return { thinking: match[1], response: match[2] }
  if (text.startsWith('<think>')) return { thinking: text.slice(7), response: '' }
  return { thinking: '', response: text }
}

function toChatMessage(m: Message): ChatMessage {
  const { thinking, response } = splitThink(m.content)
  return { id: m.id!, role: m.role as ChatMessage['role'], content: response, thinking, timestamp: new Date(m.created_at || Date.now()) }
}

export const chatState = {
  get messages() { return messages },
  get isStreaming() { return isStreaming },
  get currentModel() { return currentModel },
  get error() { return error },

  setModel(model: string) { currentModel = model },

  loadFromAPI(apiMessages: Message[]) {
    messages = apiMessages.map(toChatMessage)
  },

  clearMessages() {
    messages = []
    error = null
  },

  addMessage(role: ChatMessage['role'], content: string, id?: string): string {
    const msgId = id || crypto.randomUUID()
    const { thinking, response } = splitThink(content)
    messages = [...messages, { id: msgId, role, content: response, thinking, timestamp: new Date() }]
    return msgId
  },

  updateMessage(id: string, content: string) {
    const { thinking, response } = splitThink(content)
    messages = messages.map(m => m.id === id ? { ...m, content: response, thinking } : m)
  },

  async sendMessage(model: string, content: string) {
    if (!content.trim() || isStreaming) return

    error = null
    currentModel = model

    const userMsgId = crypto.randomUUID()
    messages = [...messages, { id: userMsgId, role: 'user', content, thinking: '', timestamp: new Date() }]

    if (conversationState.activeConversation) {
      try {
        await createMessage(conversationState.activeConversation.id, {
          role: 'user', content, parent_id: undefined, metadata: JSON.stringify({ model })
        })

        const conv = conversationState.activeConversation
        if (conv && conv.title === 'New conversation') {
          const title = content.split('\n')[0].slice(0, 80)
          await conversationState.rename(conv.id, title)
        }
      } catch { /* local-only fallback */ }
    }

    const assistantId = crypto.randomUUID()
    messages = [...messages, { id: assistantId, role: 'assistant', content: '', thinking: '', timestamp: new Date() }]
    isStreaming = true

    abortController = new AbortController()

    const apiMessages = messages.slice(0, -1).map(m => ({ role: m.role, content: m.content }))
    let accumulated = ''

    streamChat(
      model, apiMessages,
      (delta) => {
        accumulated += delta
        const { thinking, response } = splitThink(accumulated)
        messages = messages.map(m => m.id === assistantId ? { ...m, content: response, thinking } : m)
      },
      () => {
        isStreaming = false
        abortController = null
        if (conversationState.activeConversation && accumulated) {
          const { response } = splitThink(accumulated)
          createMessage(conversationState.activeConversation.id, {
            role: 'assistant', content: accumulated, parent_id: undefined, metadata: JSON.stringify({ model })
          }).catch(() => {})
        }
      },
      (err) => {
        error = err
        isStreaming = false
        abortController = null
        accumulated = accumulated || err
        const { thinking, response } = splitThink(accumulated)
        messages = messages.map(m => m.id === assistantId ? { ...m, content: response, thinking } : m)
      },
      abortController.signal
    )
  },

  stopStreaming() {
    if (abortController) { abortController.abort(); abortController = null }
    isStreaming = false
  },
}
