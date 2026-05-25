export type Page = 'chat' | 'prompts' | 'sandbox' | 'git' | 'rag' | 'mcp' | 'compare' | 'settings'

let currentPage = $state<Page>('chat')

export const navState = {
  get current() { return currentPage },
  go(page: Page) { currentPage = page },
}
