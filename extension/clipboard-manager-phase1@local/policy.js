export const MAX_BYTES = 256 * 1024;
export const TEXT_TYPES = ['text/plain;charset=utf-8', 'UTF8_STRING', 'text/plain'];

export function chooseMime(types) {
    if (types.includes('x-kde-passwordManagerHint'))
        return null;
    return TEXT_TYPES.find(type => types.includes(type)) ?? null;
}

export function decodeText(bytes) {
    if (bytes.length === 0 || bytes.length > MAX_BYTES)
        return null;
    try {
        const text = new TextDecoder('utf-8', {fatal: true, ignoreBOM: true}).decode(bytes);
        return text.includes('\0') ? null : text;
    } catch {
        return null;
    }
}
