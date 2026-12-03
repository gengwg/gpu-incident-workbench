export const POD_CAVEAT = 'GPU attachment, attribution and impact are not inferred.'

export function presentEvidence(item) {
  switch (item.state) {
    case 'reported':
      return { value: item.value || '' }
    case 'absent':
      return { value: 'absent' }
    case 'unknown':
      return { value: 'unknown', error: item.error || 'reason not recorded' }
    default:
      return { value: 'unknown', error: 'unsupported evidence state' }
  }
}

export function incidentMatches(item, filters) {
  if (filters.fleet && item.fleet !== filters.fleet) return false
  if (filters.linked === 'linked' && !item.linkedRecord) return false
  if (filters.linked === 'telemetry' && item.linkedRecord) return false
  const query = (filters.query || '').trim().toLowerCase()
  if (!query) return true
  const haystack = [
    item.title, item.summary, item.fleet, item.nodeHint, item.gpuId, item.owner,
    item.linkedRecord?.ticketId,
    ...(item.evidence || []).flatMap((entry) => [entry.kind, entry.value, entry.source, entry.error]),
  ].filter(Boolean).join(' ').toLowerCase()
  return haystack.includes(query)
}

export function validateExternalURL(value) {
  try {
    const url = new URL(value)
    return url.protocol === 'https:' && Boolean(url.hostname) && !url.username && !url.password && !url.search && !value.includes('#')
  } catch {
    return false
  }
}
