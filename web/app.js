import { POD_CAVEAT, incidentMatches, presentEvidence, validateExternalURL } from './logic.mjs'

const byId = (id) => document.getElementById(id)
const state = { bundle: null, currentId: null }

function node(tag, { className = '', text = '', id = '', ...attributes } = {}, children = []) {
  const element = document.createElement(tag)
  if (className) element.className = className
  if (text !== '') element.textContent = text
  if (id) element.id = id
  for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, String(value))
  for (const child of children) element.append(child)
  return element
}

async function api(path) {
  const response = await fetch(path, { headers: { Accept: 'application/json' } })
  const data = await response.json()
  if (!response.ok) throw new Error(data?.error?.message || `Request failed (${response.status})`)
  return data
}

function badge(text, className = '') {
  return node('span', { className: `badge ${className}`.trim(), text })
}

function formatTime(value) {
  if (!value) return 'not recorded'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? String(value) : new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

function section(title, children, id = '') {
  return node('section', { className: 'detail-section', id }, [node('h2', { text: title }), ...children])
}

function definitions(fields) {
  const list = node('dl', { className: 'detail-grid' })
  for (const [label, value] of fields) {
    list.append(node('div', {}, [node('dt', { text: label }), node('dd', { text: value || 'not recorded' })]))
  }
  return list
}

function externalLink(title, url) {
  if (!validateExternalURL(url)) return node('span', { text: `${title}: invalid external URL` })
  const link = node('a', { className: 'external-link', text: title })
  link.href = url
  link.target = '_blank'
  link.rel = 'noopener noreferrer'
  return link
}

function renderCoverage() {
  const container = byId('coverage-list')
  container.replaceChildren()
  for (const item of state.bundle.coverage || []) {
    container.append(node('div', { className: `coverage-item ${item.covered ? 'covered' : 'uncovered'}` }, [
      badge(item.covered ? 'covered' : 'not covered', item.covered ? 'covered' : 'uncovered'),
      node('strong', { text: item.source }),
      node('span', { text: item.detail }),
    ]))
  }
}

function renderCollection() {
  const filters = {
    fleet: byId('filter-fleet').value,
    linked: byId('filter-linked').value,
    query: byId('filter-query').value,
  }
  const incidents = state.bundle.incidents.filter((item) => incidentMatches(item, filters))
  const cards = byId('incident-cards')
  cards.replaceChildren()
  for (const item of incidents) {
    const evidence = node('ul', { className: 'evidence-summary' })
    for (const entry of item.evidence || []) {
      const presented = presentEvidence(entry)
      evidence.append(node('li', { text: `${entry.kind}: ${presented.value}${presented.error ? ` (${presented.error})` : ''}` }))
    }
    const review = node('button', { className: 'button', text: 'Review incident', type: 'button' })
    review.addEventListener('click', () => showDetail(item.id))
    const card = node('article', { className: 'incident-card' }, [
      node('div', { className: 'badge-row' }, [
        badge(item.linkedRecord ? 'Linked incident' : 'Telemetry only', item.linkedRecord ? 'linked' : 'telemetry'),
        badge(item.fleet),
      ]),
      node('h2', { text: item.title }),
      node('p', { className: 'muted', text: `${item.nodeHint} · GPU ${item.gpuId}` }),
      node('p', { text: item.summary || 'No summary recorded.' }),
      evidence,
      review,
    ])
    for (const coverage of item.coverage || []) {
      card.append(node('p', { className: `coverage-note ${coverage.covered ? 'covered' : 'uncovered'}`, text: `${coverage.source}: ${coverage.covered ? 'covered' : 'not covered'} · ${coverage.detail}` }))
    }
    cards.append(card)
  }
  if (incidents.length === 0) cards.append(node('p', { className: 'empty-state', text: 'No incidents match these filters.' }))
  byId('collection-summary').textContent = `${incidents.length} of ${state.bundle.incidents.length} incidents · bundle generated ${formatTime(state.bundle.generatedAt)}`
}

async function showDetail(id) {
  try {
    const item = await api(`/v1/incidents/${encodeURIComponent(id)}`)
    state.currentId = id
    renderDetail(item)
    byId('collection-view').classList.add('hidden')
    byId('detail-view').classList.remove('hidden')
    byId('incident-title').focus()
  } catch (error) {
    byId('status').textContent = error.message
  }
}

function renderDetail(item) {
  const detail = byId('incident-detail')
  detail.replaceChildren()
  detail.setAttribute('aria-current', 'true')
  detail.append(node('header', { className: 'detail-header' }, [
    node('p', { className: 'eyebrow', text: item.id }),
    node('h1', { id: 'incident-title', tabindex: '-1', text: item.title }),
    node('p', { text: item.summary || 'No summary recorded.' }),
    node('div', { className: 'badge-row' }, [badge(item.linkedRecord ? 'Linked incident' : 'Telemetry only'), badge(`${item.fleet} · ${item.nodeHint} · GPU ${item.gpuId}`)]),
  ]))

  detail.append(section('Identity and ownership', [definitions([
    ['Fleet', item.fleet], ['Node hint', item.nodeHint], ['GPU ID', item.gpuId],
    ['Owner', item.owner || 'owner not recorded'], ['Assignees', (item.assignees || []).join(', ') || 'not recorded'],
  ])]))

  const evidenceRows = []
  for (const entry of item.evidence || []) {
    const presented = presentEvidence(entry)
    evidenceRows.push(node('tr', {}, [
      node('th', { scope: 'row', text: entry.kind }),
      node('td', { text: presented.value, className: presented.value === 'unknown' ? 'state-unknown' : '' }),
      node('td', { text: formatTime(entry.observedAt) }),
      node('td', { text: entry.source }),
      node('td', { text: presented.error || 'none recorded' }),
    ]))
  }
  const incidentCoverage = node('div', { className: 'coverage-list' })
  for (const coverage of item.coverage || []) {
    incidentCoverage.append(node('p', { className: `coverage-note ${coverage.covered ? 'covered' : 'uncovered'}`, text: `${coverage.source}: ${coverage.covered ? 'covered' : 'not covered'} · ${coverage.detail}` }))
  }
  const evidenceTable = node('div', { className: 'table-wrap' }, [node('table', {}, [
    node('caption', { className: 'sr-only', text: 'Current evidence with independent item states' }),
    node('thead', {}, [node('tr', {}, [node('th', { scope: 'col', text: 'Kind' }), node('th', { scope: 'col', text: 'Value' }), node('th', { scope: 'col', text: 'Observed' }), node('th', { scope: 'col', text: 'Source' }), node('th', { scope: 'col', text: 'Error' })])]),
    node('tbody', {}, evidenceRows),
  ])])
  detail.append(section('Current evidence', [incidentCoverage, evidenceTable]))

  const podRows = (item.pods || []).map((pod) => node('tr', {}, [
    node('th', { scope: 'row', text: `${pod.namespace}/${pod.name}` }),
    node('td', { text: pod.workloadKind }), node('td', { text: pod.workloadName }),
  ]))
  const pods = podRows.length ? node('div', { className: 'table-wrap' }, [node('table', {}, [
    node('caption', { className: 'sr-only', text: 'Pods observed on this node without attribution inference' }),
    node('thead', {}, [node('tr', {}, [node('th', { scope: 'col', text: 'Pod' }), node('th', { scope: 'col', text: 'Workload kind' }), node('th', { scope: 'col', text: 'Workload' })])]),
    node('tbody', {}, podRows),
  ])]) : node('p', { className: 'muted', text: 'No pods recorded.' })
  detail.append(section('Pods on this node', [node('p', { className: 'warning', text: POD_CAVEAT }), pods]))

  const lifecycle = []
  if (!item.linkedRecord) {
    lifecycle.push(node('p', { className: 'muted', text: 'No linked incident record' }))
  } else {
    const record = item.linkedRecord
    lifecycle.push(definitions([
      ['System', record.system], ['Ticket', record.ticketId], ['State', record.state], ['Owner', record.owner || 'owner not recorded'],
    ]))
    if (record.url) lifecycle.push(externalLink('Open linked incident record', record.url))
    const notes = node('ol', { className: 'note-list' })
    for (const note of record.notes || []) {
      notes.append(node('li', {}, [
        node('div', { className: 'badge-row' }, [badge(note.systemOwned ? 'system' : 'human'), node('time', { text: `${formatTime(note.createdAt)} · ${note.author}` })]),
        node('p', { text: note.body }),
      ]))
    }
    lifecycle.push(notes)
  }
  detail.append(section('Lifecycle notes', lifecycle))

  const related = node('ul', { className: 'related-list' })
  if (!(item.relatedEvidence || []).length) related.append(node('li', { className: 'muted', text: 'No related evidence recorded' }))
  for (const entry of item.relatedEvidence || []) {
    related.append(node('li', {}, [
      node('h3', { text: entry.title }), node('p', { text: entry.detail }),
      node('p', { className: 'muted', text: `${formatTime(entry.observedAt)} · ${entry.source}${entry.error ? ` · ${entry.error}` : ''}` }),
    ]))
  }
  detail.append(section('Related evidence', [related]))

  const links = node('ul', { className: 'link-list' })
  if (!(item.links || []).length) links.append(node('li', { className: 'muted', text: 'No runbooks, postmortems or external cases recorded' }))
  for (const link of item.links || []) {
    links.append(node('li', {}, [badge(link.kind.replaceAll('_', ' ')), externalLink(link.title, link.url)]))
  }
  detail.append(section('Runbooks, postmortems and external cases', [links]))
  byId('incident-title').tabIndex = -1
}

byId('filters').addEventListener('submit', (event) => { event.preventDefault(); renderCollection() })
for (const id of ['filter-fleet', 'filter-linked', 'filter-query']) byId(id).addEventListener('input', renderCollection)
function showCollection() {
  byId('detail-view').classList.add('hidden')
  byId('collection-view').classList.remove('hidden')
  byId('incident-detail').removeAttribute('aria-current')
}

byId('back-to-collection').addEventListener('click', showCollection)
byId('show-collection').addEventListener('click', showCollection)

async function start() {
  try {
    state.bundle = await api('/v1/incidents')
    const fleets = [...new Set(state.bundle.incidents.map((item) => item.fleet))].sort()
    for (const fleet of fleets) {
      const option = node('option', { text: fleet })
      option.value = fleet
      byId('filter-fleet').append(option)
    }
    renderCoverage()
    renderCollection()
  } catch (error) {
    byId('status').textContent = error.message
  }
}

start()
