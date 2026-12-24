// Small helpers the other files share.

const encoder = new TextEncoder();

// utf8 refuses broken text. TextEncoder would quietly replace it, and Go and Rust would then disagree.
export function utf8(text: string, name: string): Uint8Array<ArrayBuffer> {
  if (!text) throw new Error(`${name} must not be empty`);
  if (!text.isWellFormed()) throw new Error(`${name} must be valid Unicode`);
  return encoder.encode(text);
}

export function concat(...parts: Uint8Array[]): Uint8Array<ArrayBuffer> {
  const out = new Uint8Array(parts.reduce((total, part) => total + part.length, 0));
  let at = 0;
  for (const part of parts) {
    out.set(part, at);
    at += part.length;
  }
  return out;
}

export const randomBytes = (length: number) => crypto.getRandomValues(new Uint8Array(length));

export function checkLength(bytes: Uint8Array, length: number, name: string) {
  if (bytes.length !== length) throw new Error(`${name} must be ${length} bytes, got ${bytes.length}`);
}
