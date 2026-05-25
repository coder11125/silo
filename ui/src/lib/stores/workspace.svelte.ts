import { listWorkspaces, createWorkspace, updateWorkspace, deleteWorkspace, type Workspace } from '../api/client'

let workspaces = $state<Workspace[]>([])
let activeWorkspace = $state<Workspace | null>(null)
let loading = $state(false)

export const workspaceState = {
  get workspaces() { return workspaces },
  get activeWorkspace() { return activeWorkspace },
  get loading() { return loading },

  async load() {
    loading = true
    try {
      workspaces = await listWorkspaces()
      if (workspaces.length > 0 && !activeWorkspace) {
        activeWorkspace = workspaces[0]
      }
    } catch {
      workspaces = []
    } finally {
      loading = false
    }
  },

  async add(name: string) {
    const ws = await createWorkspace({ name })
    workspaces = [...workspaces, ws]
    return ws
  },

  async rename(id: string, name: string) {
    const updated = await updateWorkspace(id, { name })
    workspaces = workspaces.map(w => w.id === id ? updated : w)
    if (activeWorkspace?.id === id) activeWorkspace = updated
  },

  select(ws: Workspace) {
    activeWorkspace = ws
  },

  async remove(id: string) {
    await deleteWorkspace(id)
    workspaces = workspaces.filter(w => w.id !== id)
    if (activeWorkspace?.id === id) {
      activeWorkspace = workspaces[0] || null
    }
  },
}
