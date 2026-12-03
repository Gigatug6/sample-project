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

/** Render Markdown to sanitised HTML. */
export function renderMarkdown(source: string): string {
  return DOMPurify.sanitize(md.render(source), { ADD_ATTR: ['type'] })
}
