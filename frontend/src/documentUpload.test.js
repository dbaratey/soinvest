import assert from 'node:assert/strict'
import test from 'node:test'
import { documentUploadError, MAX_DOCUMENT_FILE_BYTES as limit } from './documentUpload.js'

test('accepts a file above the old nginx limit and the exact per-file limit', () => {
  assert.equal(documentUploadError([{ size: 5 * 1024 * 1024 }]), '')
  assert.equal(documentUploadError([{ size: limit }]), '')
})

test('rejects a file one byte above the per-file limit', () => {
  assert.match(documentUploadError([{ size: limit + 1 }]), /15 МБ/)
})

test('accepts four maximum-size files and rejects a batch above 60 MiB', () => {
  const batch = Array.from({ length: 4 }, () => ({ size: limit }))
  assert.equal(documentUploadError(batch), '')
  assert.match(documentUploadError([...batch, { size: 1 }]), /60 МБ/)
})
