import {
  listConversations, createConversation, updateConversation, deleteConversation,
  listMessages, createMessage, updateMessage,
  type Conversation, type Message,
} from '../api/client'
import { workspaceState } from './workspace.svelte'

let conversations = $state<Conversation[]>([])
let activeConversation = $state<Conversation | null>(null)
let messages = $state<Message[]>([])
let loading = $state(false)

export const conversationState = {
  get conversations() { return conversations },
  get activeConversation() { return activeConversation },
  get messages() { return messages },
  get loading() { return loading },

  async load(wsId?: string) {
    const id = wsId || workspaceState.activeWorkspace?.id
    if (!id) return
    loading = true
    try {
      conversations = await listConversations(id)
    } catch {
      conversations = []
    } finally {
      loading = false
    }
  },

  async select(conv: Conversation) {
    activeConversation = conv
    loading = true
    try {
      messages = await listMessages(conv.id)
    } catch {
      messages = []
    } finally {
      loading = false
    }
  },

  async add(title: string, model?: string) {
    const wsId = workspaceState.activeWorkspace?.id
    if (!wsId) throw new Error('No workspace selected')
    const conv = await createConversation(wsId, { title, model })
    conversations = [conv, ...conversations]
    return conv
  },

  async rename(id: string, title: string) {
    const updated = await updateConversation(id, { title })
    conversations = conversations.map(c => c.id === id ? updated : c)
    if (activeConversation?.id === id) activeConversation = updated
  },

  async remove(id: string) {
    await deleteConversation(id)
    conversations = conversations.filter(c => c.id !== id)
    if (activeConversation?.id === id) {
      activeConversation = conversations[0] || null
      messages = []
    }
  },

  async saveMessage(msg: { role: string; content: string; parent_id?: string }): Promise<Message> {
    const convId = activeConversation?.id
    if (!convId) throw new Error('No active conversation')
    const saved = await createMessage(convId, msg)
    messages = [...messages, saved]
    return saved
  },

  async updateMessageContent(id: string, content: string) {
    await updateMessage(id, { content } as Message)
    messages = messages.map(m => m.id === id ? { ...m, content } : m)
  },

  clearMessages() {
    messages = []
  },

  reset() {
    conversations = []
    activeConversation = null
    messages = []
  },
}
