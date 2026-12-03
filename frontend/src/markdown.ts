import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import yaml from 'highlight.js/lib/languages/yaml'
import json from 'highlight.js/lib/languages/json'
import ini from 'highlight.js/lib/languages/ini'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import DOMPurify from 'dompurify'

hljs.registerLanguage('bash', bash)
hljs.registerLanguage('sh', bash)
hljs.registerLanguage('yaml', yaml)
hljs.registerLanguage('json', json)
hljs.registerLanguage('ini', ini)
hljs.registerLanguage('dockerfile', dockerfile)

const escape = (s: string) => new MarkdownIt().utils.escapeHtml(s)

const md: MarkdownIt = new MarkdownIt({
  html: false, // tutorial content is trusted, but never allow raw HTML anyway
  linkify: true,
  highlight(code, lang) {
    const body = lang && hljs.getLanguage(lang) ? hljs.highlight(code, { language: lang }).value : escape(code)
    // The copy button is wired up by event delegation in TutorialView.
    return `<pre class="code-block"><button class="copy-btn" type="button">Copy</button><code class="hljs">${body}</code></pre>`
  },
})

// {{key}} placeholders. Go templates such as {{ .Spec.Labels }} or {{.ID}} do not
// match (no leading space or dot), so they pass through untouched.
const placeholder = /\{\{([a-z][a-z0-9_]*)\}\}/g

/** Replace {{key}} with the reader's value; unknown keys are left as they are. */
export function substitute(source: string, values: Record<string, string>): string {
  return source.replace(placeholder, (match, key: string) => values[key] ?? match)
}

/** Render Markdown to sanitised HTML, filling in the reader's preferences. */
export function renderMarkdown(source: string, values: Record<string, string> = {}): string {
  return DOMPurify.sanitize(md.render(substitute(source, values)), { ADD_ATTR: ['type'] })
}
