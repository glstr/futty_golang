import { useEffect, useMemo, useState } from 'react'
import type { Editor } from '@tiptap/react'

export type SlashItem = {
  id: string
  title: string
  hint: string
  aliases: string[]
  run: (editor: Editor) => void
}

function insertImage(editor: Editor) {
  const url = window.prompt('图片 URL（对齐飞书「插入图片」的简化版）')
  if (!url?.trim()) return
  editor.chain().focus().setImage({ src: url.trim() }).run()
}

function insertLink(editor: Editor) {
  const prev = editor.getAttributes('link').href as string | undefined
  const url = window.prompt('链接地址', prev || 'https://')
  if (url === null) return
  if (url === '') {
    editor.chain().focus().extendMarkRange('link').unsetLink().run()
    return
  }
  editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run()
}

export const SLASH_ITEMS: SlashItem[] = [
  {
    id: 'h1',
    title: '一级标题',
    hint: '/h1',
    aliases: ['h1', 'yjbt', 'heading1', '一级标题'],
    run: (ed) => ed.chain().focus().toggleHeading({ level: 1 }).run(),
  },
  {
    id: 'h2',
    title: '二级标题',
    hint: '/h2',
    aliases: ['h2', 'ejbt', 'heading2', '二级标题'],
    run: (ed) => ed.chain().focus().toggleHeading({ level: 2 }).run(),
  },
  {
    id: 'h3',
    title: '三级标题',
    hint: '/h3',
    aliases: ['h3', 'sjbt', 'heading3', '三级标题'],
    run: (ed) => ed.chain().focus().toggleHeading({ level: 3 }).run(),
  },
  {
    id: 'bullet',
    title: '无序列表',
    hint: '/wxlb',
    aliases: ['wxlb', 'bullet', 'bulleted', 'list', '无序列表'],
    run: (ed) => ed.chain().focus().toggleBulletList().run(),
  },
  {
    id: 'ordered',
    title: '有序列表',
    hint: '/yxlb',
    aliases: ['yxlb', 'numbered', 'ol', '有序列表'],
    run: (ed) => ed.chain().focus().toggleOrderedList().run(),
  },
  {
    id: 'todo',
    title: '任务列表',
    hint: '/rw',
    aliases: ['rw', 'todo', 'task', '任务'],
    run: (ed) => ed.chain().focus().toggleTaskList().run(),
  },
  {
    id: 'quote',
    title: '引用',
    hint: '/yy',
    aliases: ['yy', 'quote', '引用'],
    run: (ed) => ed.chain().focus().toggleBlockquote().run(),
  },
  {
    id: 'code',
    title: '代码块',
    hint: '/dmk',
    aliases: ['dmk', 'code', 'codeblock', '代码块', '代码'],
    run: (ed) => ed.chain().focus().toggleCodeBlock().run(),
  },
  {
    id: 'divider',
    title: '分割线',
    hint: '/fgx',
    aliases: ['fgx', 'divider', 'hr', '分割线'],
    run: (ed) => ed.chain().focus().setHorizontalRule().run(),
  },
  {
    id: 'table',
    title: '表格',
    hint: '/bg',
    aliases: ['bg', 'table', '表格'],
    run: (ed) =>
      ed.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run(),
  },
  {
    id: 'callout',
    title: '高亮块',
    hint: '/glk',
    aliases: ['glk', 'callout', 'highlight', '高亮', '高亮块'],
    run: (ed) => ed.chain().focus().toggleBlockquote().setHighlight().run(),
  },
  {
    id: 'link',
    title: '链接',
    hint: '/lj',
    aliases: ['lj', 'link', 'url', '链接'],
    run: insertLink,
  },
  {
    id: 'image',
    title: '图片',
    hint: '/tp',
    aliases: ['tp', 'image', 'img', '图片'],
    run: insertImage,
  },
  {
    id: 'paragraph',
    title: '正文',
    hint: '/zw',
    aliases: ['zw', 'text', 'paragraph', '正文'],
    run: (ed) => ed.chain().focus().setParagraph().run(),
  },
]

function matchQuery(item: SlashItem, q: string): boolean {
  if (!q) return true
  const n = q.toLowerCase()
  if (item.title.includes(q) || item.title.toLowerCase().includes(n)) return true
  return item.aliases.some((a) => a.toLowerCase().includes(n) || n.includes(a.toLowerCase()))
}

type Props = {
  editor: Editor | null
}

/** 飞书式 `/` 快速插入 */
export default function BlogSlashMenu({ editor }: Props) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [range, setRange] = useState<{ from: number; to: number } | null>(null)
  const [active, setActive] = useState(0)
  const [pos, setPos] = useState<{ top: number; left: number }>({ top: 0, left: 0 })

  const filtered = useMemo(
    () => SLASH_ITEMS.filter((it) => matchQuery(it, query)).slice(0, 10),
    [query],
  )

  useEffect(() => {
    if (!editor) return

    const update = () => {
      const { state, view } = editor
      const { from, empty } = state.selection
      if (!empty) {
        setOpen(false)
        return
      }
      const $from = state.doc.resolve(from)
      const textBefore = $from.parent.textBetween(
        Math.max(0, $from.parentOffset - 40),
        $from.parentOffset,
        undefined,
        '\ufffc',
      )
      const m = /(?:^|\s)\/([^\s/]*)$/.exec(textBefore)
      if (!m) {
        setOpen(false)
        return
      }
      const q = m[1] || ''
      const slashFrom = from - q.length - 1
      setQuery(q)
      setRange({ from: slashFrom, to: from })
      setActive(0)
      setOpen(true)
      try {
        const coords = view.coordsAtPos(from)
        const root = view.dom.getBoundingClientRect()
        setPos({
          top: coords.bottom - root.top + 6,
          left: Math.max(0, coords.left - root.left),
        })
      } catch {
        /* ignore */
      }
    }

    editor.on('selectionUpdate', update)
    editor.on('update', update)
    return () => {
      editor.off('selectionUpdate', update)
      editor.off('update', update)
    }
  }, [editor])

  useEffect(() => {
    if (!open || !editor) return
    const onKey = (e: KeyboardEvent) => {
      if (!open) return
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        setActive((i) => (i + 1) % Math.max(filtered.length, 1))
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        setActive((i) => (i - 1 + Math.max(filtered.length, 1)) % Math.max(filtered.length, 1))
      } else if (e.key === 'Enter') {
        if (filtered[active]) {
          e.preventDefault()
          apply(filtered[active])
        }
      } else if (e.key === 'Escape') {
        setOpen(false)
      }
    }
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, editor, filtered, active])

  function apply(item: SlashItem) {
    if (!editor || !range) return
    editor.chain().focus().deleteRange(range).run()
    item.run(editor)
    setOpen(false)
  }

  if (!open || !editor || filtered.length === 0) return null

  return (
    <div className="blog-slash" style={{ top: pos.top, left: pos.left }} role="listbox">
      <div className="blog-slash-title">快速插入</div>
      {filtered.map((it, i) => (
        <button
          key={it.id}
          type="button"
          className={`blog-slash-item ${i === active ? 'is-active' : ''}`}
          onMouseDown={(e) => {
            e.preventDefault()
            apply(it)
          }}
        >
          <span>{it.title}</span>
          <span className="blog-slash-hint">{it.hint}</span>
        </button>
      ))}
    </div>
  )
}
