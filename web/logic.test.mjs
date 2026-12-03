import test from 'node:test'
import assert from 'node:assert/strict'

import { POD_CAVEAT, incidentMatches, presentEvidence, validateExternalURL } from './logic.mjs'

test('one failed item does not hide a valid sibling', () => {
  assert.deepEqual(presentEvidence({ kind: 'xid', state: 'reported', value: '79' }), { value: '79' })
  const failed = presentEvidence({ kind: 'nvlink', state: 'unknown', error: 'query failed' })
  assert.equal(failed.value, 'unknown')
  assert.equal(failed.error, 'query failed')
})

test('absent and unknown are distinct states', () => {
  assert.deepEqual(presentEvidence({ kind: 'ecc', state: 'absent' }), { value: 'absent' })
  assert.equal(presentEvidence({ kind: 'nvlink', state: 'unknown', error: 'source unavailable' }).value, 'unknown')
  assert.equal(presentEvidence({ kind: 'xid', state: 'unsupported' }).value, 'unknown')
})

const incident = {
  id: 'incident-example-001',
  title: 'Synthetic XID 79 investigation',
  fleet: 'example-fleet-a',
  nodeHint: 'example-node-a',
  gpuId: '5',
  evidence: [{ kind: 'xid', state: 'reported', value: '79' }],
  linkedRecord: { ticketId: 'INC-1001' },
}

test('incident filters match fleet, linked state and evidence text', () => {
  assert.equal(incidentMatches(incident, { fleet: '', linked: 'all', query: '' }), true)
  assert.equal(incidentMatches(incident, { fleet: 'example-fleet-a', linked: 'linked', query: '79' }), true)
  assert.equal(incidentMatches(incident, { fleet: 'example-fleet-b', linked: 'all', query: '' }), false)
  assert.equal(incidentMatches(incident, { fleet: '', linked: 'telemetry', query: '' }), false)
  assert.equal(incidentMatches({ ...incident, linkedRecord: null }, { fleet: '', linked: 'telemetry', query: 'node-a' }), true)
})

test('external URL validation rejects a literal fragment and allows encoded path data', () => {
  assert.equal(validateExternalURL('https://runbooks.example/gpu#'), false)
  assert.equal(validateExternalURL('https://runbooks.example/gpu#notes'), false)
  assert.equal(validateExternalURL('http://runbooks.example/gpu'), false)
  assert.equal(validateExternalURL('https://user@runbooks.example/gpu'), false)
  assert.equal(validateExternalURL('https://runbooks.example/gpu?token=x'), false)
  assert.equal(validateExternalURL('https://runbooks.example/gpu%23notes'), true)
})

test('pod attribution caveat is explicit', () => {
  assert.equal(POD_CAVEAT, 'GPU attachment, attribution and impact are not inferred.')
})
