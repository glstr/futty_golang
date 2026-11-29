const API = 'http://127.0.0.1:8882/snow/clipper/create'

chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.create({
    id: 'snow-clip',
    title: '剪藏到 Snow',
    contexts: ['page', 'selection'],
  })
})

async function clipPage(tabId, selectionText) {
  const [{ result }] = await chrome.scripting.executeScript({
    target: { tabId },
    func: (sel) => ({
      url: location.href,
      title: document.title,
      content: sel || (window.getSelection && String(window.getSelection())) || '',
    }),
    args: [selectionText || ''],
  })
  const res = await fetch(API, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(result),
  })
  return res.json()
}

chrome.contextMenus.onClicked.addListener(async (info, tab) => {
  if (info.menuItemId !== 'snow-clip' || !tab?.id) return
  try {
    await clipPage(tab.id, info.selectionText)
  } catch (e) {
    console.error('clip failed', e)
  }
})

chrome.action.onClicked.addListener(async (tab) => {
  if (!tab?.id) return
  try {
    await clipPage(tab.id, '')
  } catch (e) {
    console.error('clip failed', e)
  }
})
