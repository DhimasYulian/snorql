// One Shiki highlighter (same theme as the docs) for the builder's output panes.
import { shallowRef } from 'vue'
import { snorqlLight } from '../../../snorql-theme'
import { snorqlQs } from '../../../snorql-qs'

export type Lang = 'qs' | 'json' | 'js' | 'sql'
export const highlighter = shallowRef<any>(null)
let started = false

export async function initHighlighter() {
  if (started) return
  started = true
  try {
    const [{ createHighlighterCore }, { createJavaScriptRegexEngine }, json, js, sql] = await Promise.all([
      import('shiki/core'),
      import('shiki/engine/javascript'),
      import('shiki/langs/json.mjs'),
      import('shiki/langs/javascript.mjs'),
      import('shiki/langs/sql.mjs')
    ])
    highlighter.value = await createHighlighterCore({
      themes: [snorqlLight],
      langs: [json.default, js.default, sql.default, snorqlQs],
      engine: createJavaScriptRegexEngine()
    })
  } catch {
    /* plain text fallback */
  }
}

export function highlight(code: string, lang: Lang): string | null {
  if (!highlighter.value) return null
  try {
    return highlighter.value.codeToHtml(code, { lang, theme: 'snorql-light' })
  } catch {
    return null
  }
}
