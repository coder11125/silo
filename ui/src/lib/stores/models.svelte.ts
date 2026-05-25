import { fetchModels, type OllamaModel } from '../api/client'

let models = $state<OllamaModel[]>([])
let selectedModel = $state('')
let loading = $state(false)
let error = $state<string | null>(null)

export const modelState = {
  get models() { return models },
  get selectedModel() { return selectedModel },
  get loading() { return loading },
  get error() { return error },

  selectModel(name: string) {
    selectedModel = name
  },

  async load() {
    loading = true
    error = null
    try {
      models = await fetchModels()
      if (models.length > 0 && !selectedModel) {
        selectedModel = models[0].name
      }
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to load models'
      models = []
    } finally {
      loading = false
    }
  },
}
