import { mount } from 'svelte'
import './app.css'
import Page from './routes/+page.svelte'

const app = mount(Page, {
  target: document.getElementById('app')!,
})

export default app
