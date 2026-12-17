import assert from 'node:assert/strict'
import test from 'node:test'

import {
  formatLinkSpeed,
  formatSessionDuration,
  formatSpeed,
  formatTrafficBytes,
} from '../src/utils/traffic-format.js'

test('formatSpeed scales cleanly across B/s, KB/s, MB/s, GB/s', () => {
  assert.equal(formatSpeed(0), '0 B/s')
  assert.equal(formatSpeed(-10), '0 B/s')
  assert.equal(formatSpeed(Number.NaN), '0 B/s')
  assert.equal(formatSpeed(512), '512 B/s')
  assert.equal(formatSpeed(12.5 * 1024), '12.5 KB/s')
  assert.equal(formatSpeed(512 * 1024), '512 KB/s')
  assert.equal(formatSpeed(2.44 * 1024 ** 2), '2.44 MB/s')
  assert.equal(formatSpeed(38.5 * 1024 ** 2), '38.5 MB/s')
  assert.equal(formatSpeed(119 * 1024 ** 2), '119 MB/s')
  assert.equal(formatSpeed(1.25 * 1024 ** 3), '1.25 GB/s')
})

test('formatTrafficBytes formats cumulative bytes accurately', () => {
  assert.equal(formatTrafficBytes(0), '0 B')
  assert.equal(formatTrafficBytes(600), '600 B')
  assert.equal(formatTrafficBytes(2048), '2.0 KB')
  assert.equal(formatTrafficBytes(5.5 * 1024 ** 2), '5.50 MB')
  assert.equal(formatTrafficBytes(1.25 * 1024 ** 3), '1.25 GB')
  assert.equal(formatTrafficBytes(2.5 * 1024 ** 4), '2.50 TB')
})

test('formatLinkSpeed uses decimal telecom units', () => {
  assert.equal(formatLinkSpeed(0), '—')
  assert.equal(formatLinkSpeed(100_000_000), '100 Mbps')
  assert.equal(formatLinkSpeed(866_000_000), '866 Mbps')
  assert.equal(formatLinkSpeed(1_000_000_000), '1 Gbps')
  assert.equal(formatLinkSpeed(2_500_000_000), '2.5 Gbps')
})

test('formatSessionDuration formats elapsed seconds cleanly', () => {
  assert.equal(formatSessionDuration(0), '0s')
  assert.equal(formatSessionDuration(42), '42s')
  assert.equal(formatSessionDuration(125), '2m 05s')
  assert.equal(formatSessionDuration(3725), '1h 02m')
})
