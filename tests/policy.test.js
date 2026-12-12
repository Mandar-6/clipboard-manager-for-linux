import {test} from 'node:test';
import assert from 'node:assert/strict';
import {MAX_BYTES, chooseMime, decodeText} from '../extension/clipboard-manager-phase1@local/policy.js';
const encode = text => new TextEncoder().encode(text);
test('preserves whitespace, Unicode and BOM', () => {
    for (const text of ['  \n\t', 'Hello नमस्कार 👋\n', '\ufeffhello'])
        assert.equal(decodeText(encode(text)), text);
});
test('byte boundaries, invalid UTF-8, empty and NUL', () => {
    assert.equal(decodeText(encode('a'.repeat(MAX_BYTES))).length, MAX_BYTES);
    assert.equal(decodeText(encode('a'.repeat(MAX_BYTES + 1))), null);
    assert.equal(decodeText(encode('é'.repeat(MAX_BYTES / 2 + 1))), null);
    assert.equal(decodeText(new Uint8Array([0xc3, 0x28])), null);
    assert.equal(decodeText(encode('')), null);
    assert.equal(decodeText(encode('a\0b')), null);
});
test('sensitive and non-text MIME types are excluded', () => {
    assert.equal(chooseMime(['text/plain', 'x-kde-passwordManagerHint']), null);
    assert.equal(chooseMime(['image/png']), null);
    assert.equal(chooseMime(['text/plain', 'UTF8_STRING']), 'UTF8_STRING');
});
