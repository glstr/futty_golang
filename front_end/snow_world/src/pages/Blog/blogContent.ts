export type TipTapNode = {
  type?: string
  text?: string
  attrs?: Record<string, unknown>
  marks?: { type: string; attrs?: Record<string, unknown> }[]
  content?: TipTapNode[]
}

export const EMPTY_DOC = JSON.stringify({
  type: 'doc',
  content: [{ type: 'paragraph' }],
})

export function extractText(node: TipTapNode | undefined): string {
  if (!node) return ''
  if (node.type === 'text') return node.text || ''
  return (node.content || []).map(extractText).join('')
}

export type TocItem = { id: string; level: number; text: string }

export function extractToc(docJson: string): TocItem[] {
  try {
    const doc = JSON.parse(docJson) as TipTapNode
    const items: TocItem[] = []
    let i = 0
    const walk = (nodes: TipTapNode[] | undefined) => {
      for (const n of nodes || []) {
        if (n.type === 'heading') {
          const level = Number(n.attrs?.level || 2)
          if (level === 2 || level === 3) {
            const text = extractText(n).trim()
            if (text) items.push({ id: `h-${i++}`, level, text })
          }
        }
        if (n.content) walk(n.content)
      }
    }
    walk(doc.content)
    return items
  } catch {
    return []
  }
}

/** Render TipTap JSON to HTML for read/preview (trusted author content). */
export function docToHTML(docJson: string): { html: string; toc: TocItem[] } {
  const toc = extractToc(docJson)
  let tocIdx = 0
  const esc = (s: string) =>
    s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

  const renderInline = (nodes: TipTapNode[] | undefined): string => {
    if (!nodes) return ''
    return nodes
      .map((n) => {
        if (n.type === 'text') {
          let t = esc(n.text || '')
          const marks = n.marks || []
          for (const m of marks) {
            if (m.type === 'bold') t = `<strong>${t}</strong>`
            if (m.type === 'italic') t = `<em>${t}</em>`
            if (m.type === 'underline') t = `<u>${t}</u>`
            if (m.type === 'strike') t = `<s>${t}</s>`
            if (m.type === 'code') t = `<code>${t}</code>`
            if (m.type === 'highlight') t = `<mark>${t}</mark>`
            if (m.type === 'link') {
              const href = esc(String(m.attrs?.href || '#'))
              t = `<a href="${href}" target="_blank" rel="noopener noreferrer">${t}</a>`
            }
          }
          return t
        }
        if (n.type === 'hardBreak') return '<br/>'
        if (n.type === 'image') {
          const src = esc(String(n.attrs?.src || ''))
          const alt = esc(String(n.attrs?.alt || ''))
          return src ? `<img class="blog-inline-img" src="${src}" alt="${alt}" />` : ''
        }
        return renderInline(n.content)
      })
      .join('')
  }

  const renderBlock = (n: TipTapNode): string => {
    switch (n.type) {
      case 'paragraph':
        return `<p>${renderInline(n.content) || '<br/>'}</p>`
      case 'heading': {
        const level = Number(n.attrs?.level || 2)
        const tag = level === 1 ? 'h1' : level === 3 ? 'h3' : 'h2'
        let idAttr = ''
        if (level === 2 || level === 3) {
          const item = toc[tocIdx++]
          if (item) idAttr = ` id="${item.id}"`
        }
        return `<${tag}${idAttr}>${renderInline(n.content)}</${tag}>`
      }
      case 'bulletList':
        return `<ul>${(n.content || []).map(renderBlock).join('')}</ul>`
      case 'orderedList':
        return `<ol>${(n.content || []).map(renderBlock).join('')}</ol>`
      case 'taskList':
        return `<ul class="blog-task-list">${(n.content || []).map(renderBlock).join('')}</ul>`
      case 'listItem':
        return `<li>${(n.content || []).map(renderBlock).join('')}</li>`
      case 'taskItem': {
        const checked = !!n.attrs?.checked
        return `<li class="blog-task-item"><label><input type="checkbox" disabled ${
          checked ? 'checked' : ''
        }/> ${(n.content || []).map(renderBlock).join('')}</label></li>`
      }
      case 'blockquote':
        return `<blockquote>${(n.content || []).map(renderBlock).join('')}</blockquote>`
      case 'codeBlock':
        return `<pre class="blog-code-block"><code>${esc(extractText(n))}</code></pre>`
      case 'horizontalRule':
        return '<hr/>'
      case 'table':
        return `<table class="blog-table">${(n.content || []).map(renderBlock).join('')}</table>`
      case 'tableRow':
        return `<tr>${(n.content || []).map(renderBlock).join('')}</tr>`
      case 'tableHeader':
        return `<th>${(n.content || []).map(renderBlock).join('')}</th>`
      case 'tableCell':
        return `<td>${(n.content || []).map(renderBlock).join('')}</td>`
      case 'image': {
        const src = esc(String(n.attrs?.src || ''))
        const alt = esc(String(n.attrs?.alt || ''))
        return src ? `<p><img class="blog-inline-img" src="${src}" alt="${alt}" /></p>` : ''
      }
      default:
        return (n.content || []).map(renderBlock).join('')
    }
  }

  try {
    const doc = JSON.parse(docJson) as TipTapNode
    const html = (doc.content || []).map(renderBlock).join('')
    return { html, toc }
  } catch {
    return { html: '<p></p>', toc: [] }
  }
}

/** Markdown → TipTap JSON（飞书常用子集） */
export function markdownToDocJSON(md: string): string {
  const lines = md.replace(/\r\n/g, '\n').split('\n')
  const content: TipTapNode[] = []
  let i = 0
  while (i < lines.length) {
    const line = lines[i]
    if (!line.trim()) {
      i++
      continue
    }
    if (/^---+$/.test(line.trim())) {
      content.push({ type: 'horizontalRule' })
      i++
      continue
    }
    if (line.trim().startsWith('```')) {
      const lang = line.trim().slice(3).trim()
      i++
      const buf: string[] = []
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        buf.push(lines[i])
        i++
      }
      if (i < lines.length) i++
      content.push({
        type: 'codeBlock',
        attrs: lang ? { language: lang } : {},
        content: [{ type: 'text', text: buf.join('\n') }],
      })
      continue
    }
    const h = /^(#{1,3})\s+(.*)$/.exec(line)
    if (h) {
      content.push({
        type: 'heading',
        attrs: { level: h[1].length },
        content: [{ type: 'text', text: h[2] }],
      })
      i++
      continue
    }
    if (/^>\s?/.test(line)) {
      const items: TipTapNode[] = []
      while (i < lines.length && /^>\s?/.test(lines[i])) {
        items.push({
          type: 'paragraph',
          content: [{ type: 'text', text: lines[i].replace(/^>\s?/, '') }],
        })
        i++
      }
      content.push({ type: 'blockquote', content: items })
      continue
    }
    if (/^[-*]\s+\[[ xX]\]\s+/.test(line)) {
      const items: TipTapNode[] = []
      while (i < lines.length && /^[-*]\s+\[[ xX]\]\s+/.test(lines[i])) {
        const checked = /\[[xX]\]/.test(lines[i])
        const text = lines[i].replace(/^[-*]\s+\[[ xX]\]\s+/, '')
        items.push({
          type: 'taskItem',
          attrs: { checked },
          content: [{ type: 'paragraph', content: [{ type: 'text', text }] }],
        })
        i++
      }
      content.push({ type: 'taskList', content: items })
      continue
    }
    if (/^[-*]\s+/.test(line)) {
      const items: TipTapNode[] = []
      while (i < lines.length && /^[-*]\s+/.test(lines[i]) && !/^[-*]\s+\[[ xX]\]/.test(lines[i])) {
        items.push({
          type: 'listItem',
          content: [
            {
              type: 'paragraph',
              content: [{ type: 'text', text: lines[i].replace(/^[-*]\s+/, '') }],
            },
          ],
        })
        i++
      }
      content.push({ type: 'bulletList', content: items })
      continue
    }
    if (/^\d+\.\s+/.test(line)) {
      const items: TipTapNode[] = []
      while (i < lines.length && /^\d+\.\s+/.test(lines[i])) {
        items.push({
          type: 'listItem',
          content: [
            {
              type: 'paragraph',
              content: [{ type: 'text', text: lines[i].replace(/^\d+\.\s+/, '') }],
            },
          ],
        })
        i++
      }
      content.push({ type: 'orderedList', content: items })
      continue
    }
    content.push({
      type: 'paragraph',
      content: [{ type: 'text', text: line }],
    })
    i++
  }
  if (content.length === 0) {
    content.push({ type: 'paragraph' })
  }
  return JSON.stringify({ type: 'doc', content })
}
