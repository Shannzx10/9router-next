/**
 * Markdown rendering for the dashboard, with the parts a model reply needs
 * and the parts an untrusted reply must not have.
 *
 * The text rendered here comes from a language model through an upstream
 * provider. It is untrusted input on the dashboard's own origin, where the
 * session cookie lives, so two things are not optional:
 *
 *   1. Raw HTML in the source is escaped and shown as text. A model that
 *      answers with `<img src=x onerror=...>` must not be able to run script
 *      in the operator's dashboard.
 *   2. A URL whose scheme is not http(s), mailto or a relative path is
 *      dropped. `[x](javascript:alert(1))` becomes the link text without a
 *      target, so a click cannot execute anything.
 *
 * `marked` itself does neither: it passes HTML through untouched and keeps
 * `javascript:` URLs. Both are handled by the renderer below.
 *
 * The instance is private to this module. The shared `marked` export is
 * configured globally by other components (the changelog and update modals),
 * and changing its options from here would change their output too.
 */

import { Marked } from 'marked'

/** HTML-escapes a string for use in element content and quoted attributes. */
export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/**
 * A relative URL: a fragment, a rooted path, or a path with a `./`/`../`
 * prefix. Protocol-relative URLs (`//host/path`) are not relative — they
 * name another origin — so they are excluded.
 */
const RELATIVE_URL = /^(#|\/(?!\/)|\.\/|\.\.\/)/

/**
 * Control characters, which browsers ignore inside a URL: `java\tscript:x`
 * is a script URL to the browser even though it does not look like one.
 *
 * The characters are matched by code point rather than by a regular
 * expression, because a pattern that spells out control characters trips the
 * `no-control-regex` lint rule and reads as a mistake.
 */
function stripControlChars(text: string): string {
  let out = ''
  for (const char of text) {
    const code = char.codePointAt(0) ?? 0
    if (code < 0x20 || code === 0x7f) continue
    out += char
  }
  return out
}

/**
 * Returns the URL to use, or null when the URL must not be followed.
 */
export function safeUrl(raw: string): string | null {
  const url = stripControlChars(raw).trim()
  if (!url) return null
  if (RELATIVE_URL.test(url)) return url
  // Protocol-relative: `//host/path` names another origin, so it is not a
  // relative URL either.
  if (url.startsWith('//')) return null
  const scheme = /^([a-z][a-z0-9+.-]*):/i.exec(url)
  // No scheme at all: an ordinary relative path such as `docs/page.md`.
  if (!scheme) return url
  const protocol = scheme[1].toLowerCase()
  if (protocol === 'http' || protocol === 'https' || protocol === 'mailto') return url
  return null
}

const LANGUAGE_LABELS: Record<string, string> = {
  js: 'JavaScript',
  javascript: 'JavaScript',
  jsx: 'JavaScript',
  ts: 'TypeScript',
  typescript: 'TypeScript',
  tsx: 'TypeScript',
  py: 'Python',
  python: 'Python',
  go: 'Go',
  golang: 'Go',
  json: 'JSON',
  jsonc: 'JSON',
  bash: 'Bash',
  sh: 'Shell',
  zsh: 'Shell',
  shell: 'Shell',
  console: 'Shell',
  sql: 'SQL',
  html: 'HTML',
  xml: 'XML',
  svg: 'SVG',
  css: 'CSS',
  scss: 'SCSS',
  less: 'Less',
  yaml: 'YAML',
  yml: 'YAML',
  toml: 'TOML',
  md: 'Markdown',
  markdown: 'Markdown',
  rust: 'Rust',
  rs: 'Rust',
  java: 'Java',
  kotlin: 'Kotlin',
  kt: 'Kotlin',
  swift: 'Swift',
  php: 'PHP',
  ruby: 'Ruby',
  c: 'C',
  h: 'C',
  cpp: 'C++',
  'c++': 'C++',
  cc: 'C++',
  cs: 'C#',
  csharp: 'C#',
  dart: 'Dart',
  scala: 'Scala',
  text: 'Plain text',
  txt: 'Plain text',
}

type TokenFamily = 'clike' | 'python' | 'shell' | 'sql' | 'json' | 'html' | 'css' | 'yaml' | 'plain'

function tokenFamily(lang: string): TokenFamily {
  switch (lang) {
    case 'json':
    case 'jsonc':
      return 'json'
    case 'py':
    case 'python':
      return 'python'
    case 'bash':
    case 'sh':
    case 'zsh':
    case 'shell':
    case 'console':
      return 'shell'
    case 'sql':
      return 'sql'
    case 'html':
    case 'xml':
    case 'svg':
      return 'html'
    case 'css':
    case 'scss':
    case 'less':
      return 'css'
    case 'yaml':
    case 'yml':
    case 'toml':
      return 'yaml'
    case 'js':
    case 'javascript':
    case 'jsx':
    case 'ts':
    case 'typescript':
    case 'tsx':
    case 'go':
    case 'golang':
    case 'java':
    case 'kotlin':
    case 'kt':
    case 'swift':
    case 'c':
    case 'h':
    case 'cpp':
    case 'c++':
    case 'cc':
    case 'cs':
    case 'csharp':
    case 'rust':
    case 'rs':
    case 'php':
    case 'scala':
    case 'dart':
      return 'clike'
    default:
      return 'plain'
  }
}

const WORDS = (value: string): Set<string> => new Set(value.split(/\s+/).filter(Boolean))

const CLikeKeywords = WORDS(`
  abstract as async await break case catch chan class const continue crate defer
  default delete do else enum export extends extern false final finally fn for
  func function go goto if impl implements import in instanceof interface let loop
  map match mod move mut namespace new nil null operator package private protected
  pub public range ref return self static struct super switch this throw throws
  trait true try type typeof unsafe use using var virtual void volatile where while
  with yield
`)
const PythonKeywords = WORDS(`
  and as assert async await break class continue def del elif else except False
  finally for from global if import in is lambda None nonlocal not or pass raise
  return self True try while with yield
`)
const ShellKeywords = WORDS(`
  if then else elif fi for while do done case esac function in select until export
  local readonly declare typeset return exit cd echo printf test source alias
`)
const SqlKeywords = WORDS(`
  select from where insert update delete join inner left right outer full on group
  by order limit offset as and or not null is in like between union all distinct
  create table alter drop index into values set case when then else end primary key
`)
const JsonKeywords = WORDS('true false null')
const Builtins = WORDS(`
  console Math JSON Object Array String Number Boolean Promise Map Set Date RegExp
  Error parseInt parseFloat require module exports window document navigator
  localStorage fetch print len range str int float list dict set tuple bool open
  input super this undefined
`)

function tokenSpan(cls: string, text: string): string {
  return `<span class="${cls}">${escapeHtml(text)}</span>`
}

function isWordStart(ch: string): boolean {
  return /[A-Za-z_$]/.test(ch)
}

function nextNonSpaceChar(code: string, from: number): string {
  let i = from
  while (i < code.length) {
    const ch = code[i]
    if (ch !== ' ' && ch !== '\t' && ch !== '\r' && ch !== '\n') return ch
    i++
  }
  return ''
}

function escapeWithTokens(
  code: string,
  re: RegExp,
  classify: (match: string, full: string, end: number) => string | null,
): string {
  re.lastIndex = 0
  let out = ''
  let last = 0
  let match: RegExpExecArray | null
  while ((match = re.exec(code)) !== null) {
    const token = match[0]
    if (!token) {
      re.lastIndex++
      continue
    }
    out += escapeHtml(code.slice(last, match.index))
    const replaced = classify(token, code, match.index + token.length)
    out += replaced ?? escapeHtml(token)
    last = match.index + token.length
  }
  out += escapeHtml(code.slice(last))
  return out
}

function highlightCode(code: string, lang: string): string {
  const family = tokenFamily(lang)
  if (family === 'plain') return escapeHtml(code)
  if (family === 'json') {
    const re = /"(?:\\.|[^"\\\n])*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|\b[A-Za-z_][\w]*\b/g
    return escapeWithTokens(code, re, (token) => {
      if (token.startsWith('"')) return tokenSpan('tok-string', token)
      if (/^-?\d/.test(token)) return tokenSpan('tok-number', token)
      if (JsonKeywords.has(token)) return tokenSpan('tok-keyword', token)
      return null
    })
  }
  if (family === 'sql') {
    const re = /--[^\n]*|\/\*[\s\S]*?\*\/|'(?:''|[^'])*'|\b\d+(?:\.\d+)?\b|[A-Za-z_][\w]*/g
    return escapeWithTokens(code, re, (token) => {
      if (token.startsWith('--') || token.startsWith('/*')) return tokenSpan('tok-comment', token)
      if (token.startsWith("'")) return tokenSpan('tok-string', token)
      if (/^\d/.test(token)) return tokenSpan('tok-number', token)
      if (SqlKeywords.has(token.toLowerCase())) return tokenSpan('tok-keyword', token)
      return null
    })
  }
  if (family === 'python') {
    const re =
      /"""[\s\S]*?"""|'''[\s\S]*?'''|#[^\n]*|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|@[A-Za-z_]\w*|\b\d[\d_]*(?:\.\d+)?\b|[A-Za-z_]\w*/g
    return escapeWithTokens(code, re, (token, _full, end) => {
      if (token.startsWith('#')) return tokenSpan('tok-comment', token)
      if (
        token.startsWith('"""') ||
        token.startsWith("'''") ||
        token.startsWith('"') ||
        token.startsWith("'")
      ) {
        return tokenSpan('tok-string', token)
      }
      if (token.startsWith('@')) return tokenSpan('tok-type', token)
      if (/^\d/.test(token)) return tokenSpan('tok-number', token)
      if (PythonKeywords.has(token)) return tokenSpan('tok-keyword', token)
      if (Builtins.has(token)) return tokenSpan('tok-builtin', token)
      if (nextNonSpaceChar(code, end) === '(') return tokenSpan('tok-fn', token)
      if (/^[A-Z]/.test(token)) return tokenSpan('tok-type', token)
      return null
    })
  }
  if (family === 'shell') {
    const re = /#[^\n]*|"(?:\\.|[^"\\])*"|'[^']*'|\$\{?[A-Za-z_][\w]*\}?|\b\d+(?:\.\d+)?\b|[A-Za-z_][\w-]*/g
    return escapeWithTokens(code, re, (token) => {
      if (token.startsWith('#')) return tokenSpan('tok-comment', token)
      if (token.startsWith('"') || token.startsWith("'")) return tokenSpan('tok-string', token)
      if (token.startsWith('$')) return tokenSpan('tok-variable', token)
      if (/^\d/.test(token)) return tokenSpan('tok-number', token)
      if (ShellKeywords.has(token)) return tokenSpan('tok-keyword', token)
      return null
    })
  }
  if (family === 'html') return highlightHtml(code)
  if (family === 'css') return highlightCss(code)
  if (family === 'yaml') return highlightYaml(code)
  const re =
    /\/\*[\s\S]*?\*\/|\/\/[^\n]*|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|`(?:\\.|[^`\\])*`|\b(?:0[xX][0-9a-fA-F_]+|\d[\d_]*(?:\.\d+)?)\b|[A-Za-z_$][\w$]*/g
  return escapeWithTokens(code, re, (token, full, end) => {
    if (token.startsWith('//') || token.startsWith('/*')) return tokenSpan('tok-comment', token)
    if (token.startsWith('"') || token.startsWith("'") || token.startsWith('`')) {
      return tokenSpan('tok-string', token)
    }
    if (/^\d/.test(token)) return tokenSpan('tok-number', token)
    if (isWordStart(token[0] ?? '')) {
      if (CLikeKeywords.has(token)) return tokenSpan('tok-keyword', token)
      if (Builtins.has(token)) return tokenSpan('tok-builtin', token)
      if (nextNonSpaceChar(full, end) === '(') return tokenSpan('tok-fn', token)
      if (/^[A-Z]/.test(token)) return tokenSpan('tok-type', token)
    }
    return null
  })
}

function highlightHtmlAttrs(rest: string): string {
  const re = /"[^"]*"|'[^']*'|[A-Za-z_:][\w:.-]*/g
  return escapeWithTokens(rest, re, (token) => {
    if (token.startsWith('"') || token.startsWith("'")) return tokenSpan('tok-string', token)
    return tokenSpan('tok-attr', token)
  })
}

function highlightHtmlTag(token: string): string {
  const parsed = /^(<\/?)([A-Za-z][\w:-]*)([\s\S]*?)(\/?>)$/.exec(token)
  if (!parsed) return escapeHtml(token)
  return (
    tokenSpan('tok-punct', parsed[1]) +
    tokenSpan('tok-tag', parsed[2]) +
    highlightHtmlAttrs(parsed[3]) +
    tokenSpan('tok-punct', parsed[4])
  )
}

function highlightHtml(code: string): string {
  const tagRe =
    /<!--[\s\S]*?-->|<!DOCTYPE[\s\S]*?>|<\/?[A-Za-z][\w:-]*(?:"[^"]*"|'[^']*'|[^'">])*>/gi
  let out = ''
  let last = 0
  let match: RegExpExecArray | null
  while ((match = tagRe.exec(code)) !== null) {
    const token = match[0]
    if (!token) {
      tagRe.lastIndex++
      continue
    }
    out += escapeHtml(code.slice(last, match.index))
    if (token.startsWith('<!--')) {
      out += tokenSpan('tok-comment', token)
    } else if (/^<!DOCTYPE/i.test(token)) {
      out += tokenSpan('tok-keyword', token)
    } else {
      out += highlightHtmlTag(token)
      const open = /^<\s*(script|style)\b/i.exec(token)
      if (open && !token.trim().endsWith('/>')) {
        const closeRe = new RegExp(`</\\s*${open[1]}\\s*>`, 'ig')
        closeRe.lastIndex = tagRe.lastIndex
        const close = closeRe.exec(code)
        if (close) {
          const inner = code.slice(tagRe.lastIndex, close.index)
          out += highlightCode(inner, open[1].toLowerCase() === 'script' ? 'js' : 'css')
          out += highlightHtmlTag(close[0])
          last = close.index + close[0].length
          tagRe.lastIndex = last
          continue
        }
      }
    }
    last = match.index + token.length
  }
  out += escapeHtml(code.slice(last))
  return out
}

function highlightCss(code: string): string {
  const re =
    /\/\*[\s\S]*?\*\/|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|#[0-9a-fA-F]{3,8}\b|--[A-Za-z_][\w-]*|@[A-Za-z-]+|\b\d+(?:\.\d+)?(?:px|rem|em|%|vh|vw|s|ms|deg)?\b|[A-Za-z_-][\w-]*/g
  return escapeWithTokens(code, re, (token, full, end) => {
    if (token.startsWith('/*')) return tokenSpan('tok-comment', token)
    if (token.startsWith('"') || token.startsWith("'")) return tokenSpan('tok-string', token)
    if (token.startsWith('#') && /^#[0-9a-fA-F]+$/.test(token)) return tokenSpan('tok-number', token)
    if (token.startsWith('--')) return tokenSpan('tok-variable', token)
    if (token.startsWith('@')) return tokenSpan('tok-keyword', token)
    if (/^\d/.test(token)) return tokenSpan('tok-number', token)
    if (nextNonSpaceChar(full, end) === ':') return tokenSpan('tok-keyword', token)
    return null
  })
}

function highlightYaml(code: string): string {
  const re =
    /#[^\n]*|"(?:\\.|[^"\\\n])*"|'(?:''|[^'\n])*'|^[\t ]*[A-Za-z0-9_.-]+(?=\s*[:=])|-?\b\d+(?:\.\d+)?\b|\b[A-Za-z_][\w.-]*\b/gm
  return escapeWithTokens(code, re, (token) => {
    if (token.startsWith('#')) return tokenSpan('tok-comment', token)
    if (token.startsWith('"') || token.startsWith("'")) return tokenSpan('tok-string', token)
    const key = /^([\t ]*)([A-Za-z0-9_.-]+)$/.exec(token)
    if (key) return escapeHtml(key[1]) + tokenSpan('tok-attr', key[2])
    if (/^-?\d/.test(token)) return tokenSpan('tok-number', token)
    if (/^(true|false|null|yes|no|on|off)$/i.test(token)) return tokenSpan('tok-keyword', token)
    if (token === '-' || token === '=') return tokenSpan('tok-punct', token)
    return null
  })
}

function codeBlockHtml(code: string, rawLang: string): string {
  const lang = rawLang.trim().split(/\s+/)[0]?.toLowerCase() ?? ''
  const safeLang = /^[a-z0-9+#._-]+$/.test(lang) ? lang : ''
  const label = LANGUAGE_LABELS[safeLang] ?? (safeLang ? safeLang.toUpperCase() : 'Code')
  const highlighted = safeLang ? highlightCode(code, safeLang) : escapeHtml(code)
  const classAttr = safeLang ? ` class="language-${escapeHtml(safeLang)}"` : ''
  return (
    `<div class="code-block" data-code-block>` +
    `<div class="code-block-header">` +
    `<span class="code-block-lang"><span class="code-block-dot" aria-hidden="true"></span>${escapeHtml(label)}</span>` +
    `<button type="button" class="code-block-copy" data-copy-code aria-label="Copy code">` +
    `<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">` +
    `<rect x="5.5" y="5.5" width="7" height="8" rx="1.5"></rect>` +
    `<path d="M3.5 10.5V3.5c0-.66.54-1.2 1.2-1.2h5.3" stroke-linecap="round"></path>` +
    `</svg><span data-copy-label>Copy</span></button>` +
    `</div>` +
    `<pre><code${classAttr}>${highlighted}</code></pre>` +
    `</div>`
  )
}

const renderer = new Marked({
  gfm: true,
  breaks: true,
  renderer: {
    html(token) {
      // Raw HTML in the source is shown, not run.
      return escapeHtml(token.text)
    },
    link(token) {
      const text = this.parser.parseInline(token.tokens)
      const href = safeUrl(token.href)
      if (!href) return text
      return `<a href="${escapeHtml(href)}" target="_blank" rel="noopener noreferrer">${text}</a>`
    },
    image(token) {
      const href = safeUrl(token.href)
      const alt = escapeHtml(token.text)
      // Only a real web image is embedded. A `data:` image can carry script,
      // and a `javascript:` source would execute on load.
      if (!href || !/^https?:\/\//i.test(href)) return alt
      return `<img src="${escapeHtml(href)}" alt="${alt}" loading="lazy" />`
    },
    code(token) {
      return codeBlockHtml(token.text ?? '', token.lang ?? '')
    },
  },
})

/**
 * Renders markdown to HTML that is safe to insert into the dashboard.
 *
 * The result is HTML, not a string to display: the caller inserts it with
 * `{@html}`.
 */
export function renderMarkdown(markdown: string): string {
  return renderer.parse(markdown, { async: false }) as string
}
/**
 * Highlights a source snippet for the attachment preview modal. The result is
 * safe HTML (every source character is escaped) and reuses the same syntax
 * families as the fenced code-block renderer.
 */
export function highlightCodeHtml(code: string, lang: string): string {
  return highlightCode(code, (lang || '').trim().toLowerCase())
}
