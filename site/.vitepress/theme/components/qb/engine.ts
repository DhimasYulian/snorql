// Loads the real Snorql engine (Go compiled to WebAssembly) once per page and
// shares it between the playground and the query builder.
import { ref } from 'vue'
import { withBase } from 'vitepress'

export const engineReady = ref(false)
export const engineError = ref('')
let loading: Promise<void> | null = null

function loadScript(src: string) {
  return new Promise<void>((resolve, reject) => {
    const s = document.createElement('script')
    s.src = src
    s.onload = () => resolve()
    s.onerror = () => reject(new Error(`could not load ${src}`))
    document.head.append(s)
  })
}

export function loadEngine(): Promise<void> {
  const g = globalThis as any
  if (g.snorqlRun) {
    engineReady.value = true
    return Promise.resolve()
  }
  loading ??= (async () => {
    try {
      if (typeof g.Go === 'undefined') await loadScript(withBase('/wasm_exec.js'))
      const go = new g.Go()
      const url = withBase('/snorql.wasm')
      let r
      try {
        r = await WebAssembly.instantiateStreaming(fetch(url), go.importObject)
      } catch {
        r = await WebAssembly.instantiate(await (await fetch(url)).arrayBuffer(), go.importObject)
      }
      go.run(r.instance)
      engineReady.value = true
    } catch (e) {
      engineError.value = (e as Error).message
      loading = null
    }
  })()
  return loading
}

export function runEngine(mode: 'qs' | 'json', input: string, schema: string): any {
  return JSON.parse((globalThis as any).snorqlRun(mode, input, schema))
}
