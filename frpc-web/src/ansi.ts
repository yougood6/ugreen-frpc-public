const FG: Record<number, string> = {
  30: '#abb2bf',
  31: '#e06c75',
  32: '#98c379',
  33: '#e5c07b',
  34: '#61afef',
  35: '#c678dd',
  36: '#56b6c2',
  37: '#dcdcdc',
  90: '#5c6370',
  91: '#ff7b86',
  92: '#b5e890',
  93: '#ffd580',
  94: '#79b8ff',
  95: '#d9a0ff',
  96: '#7ceff6',
  97: '#ffffff',
}

const BG: Record<number, string> = {
  40: '#282c34',
  41: '#4a2020',
  42: '#243524',
  43: '#4a4020',
  44: '#203040',
  45: '#402840',
  46: '#204040',
  47: '#404040',
}

export function escapeHtml(text: unknown): string {
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

export function ansiToHtml(input: unknown): string {
  if (input == null || input === '') return ''

  const text = String(input)
  const re = /\u001b\[([0-9;]*)m/g
  let html = ''
  let last = 0
  const stack: string[] = []
  let match: RegExpExecArray | null

  function closeAll() {
    while (stack.length) {
      html += '</span>'
      stack.pop()
    }
  }

  function pushStyle(style: string) {
    html += `<span style="${style}">`
    stack.push(style)
  }

  function applySgr(param: string) {
    if (!param) {
      closeAll()
      return
    }

    const codes = param.split(';').map((part) => (part === '' ? 0 : parseInt(part, 10)))
    for (const code of codes) {
      if (Number.isNaN(code)) continue
      switch (code) {
        case 0:
          closeAll()
          break
        case 1:
          pushStyle('font-weight:600')
          break
        case 3:
          pushStyle('font-style:italic')
          break
        case 22:
        case 23:
          closeAll()
          break
        default:
          if (code >= 30 && code <= 37) pushStyle(`color:${FG[code]}`)
          else if (code >= 90 && code <= 97) pushStyle(`color:${FG[code]}`)
          else if (code >= 40 && code <= 47) pushStyle(`background:${BG[code]}`)
          break
      }
    }
  }

  while ((match = re.exec(text)) !== null) {
    html += escapeHtml(text.slice(last, match.index))
    applySgr(match[1])
    last = match.index + match[0].length
  }

  html += escapeHtml(text.slice(last))
  closeAll()
  return html
}
