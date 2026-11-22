/** Client-side ustar + gzip packing for folder uploads (mirrors CLI excludes). */

const SKIP_DIR_NAMES = new Set([
  ".git",
  "node_modules",
  ".next",
  "bin",
  ".DS_Store",
]);

const MAX_UPLOAD_BYTES = 64 * 1024 * 1024;

export const DEPLOY_UPLOAD_MAX_BYTES = MAX_UPLOAD_BYTES;

function shouldSkipPath(relPath: string): boolean {
  const parts = relPath.split(/[/\\]/).filter(Boolean);
  return parts.some((p) => SKIP_DIR_NAMES.has(p));
}

function padBlock(data: Uint8Array): Uint8Array {
  const rem = data.length % 512;
  if (rem === 0) return data;
  const out = new Uint8Array(data.length + (512 - rem));
  out.set(data);
  return out;
}

function encodeOctal(value: number, length: number): string {
  const s = value.toString(8);
  return s.padStart(length - 1, "0") + "\0";
}

function writeString(buf: Uint8Array, offset: number, value: string, len: number) {
  const enc = new TextEncoder().encode(value);
  buf.set(enc.slice(0, len - 1), offset);
}

function checksumHeader(header: Uint8Array): number {
  let sum = 0;
  for (let i = 0; i < header.length; i++) {
    sum += header[i]!;
  }
  return sum;
}

function makeUstarHeader(name: string, size: number, type: string): Uint8Array {
  const header = new Uint8Array(512);
  // checksum field must be spaces during calculation
  for (let i = 148; i < 156; i++) header[i] = 0x20;

  writeString(header, 0, name, 100);
  writeString(header, 100, encodeOctal(0o644, 8), 8);
  writeString(header, 108, encodeOctal(0, 8), 8);
  writeString(header, 116, encodeOctal(0, 8), 8);
  writeString(header, 124, encodeOctal(size, 12), 12);
  writeString(header, 136, encodeOctal(Math.floor(Date.now() / 1000), 12), 12);
  header[156] = type.charCodeAt(0); // '0' file, '5' dir
  writeString(header, 257, "ustar", 6);
  writeString(header, 263, "00", 2);

  const sum = checksumHeader(header);
  writeString(header, 148, encodeOctal(sum, 7) + " ", 8);
  return header;
}

async function gzipBytes(raw: Uint8Array): Promise<Uint8Array> {
  if (typeof CompressionStream === "undefined") {
    throw new Error("This browser cannot compress uploads (CompressionStream missing)");
  }
  const stream = new Blob([raw as BlobPart]).stream().pipeThrough(new CompressionStream("gzip"));
  const ab = await new Response(stream).arrayBuffer();
  return new Uint8Array(ab);
}

export type PackProgress = { files: number; bytes: number };

/**
 * Pack a FileList from `<input webkitdirectory>` into a .tar.gz Blob.
 */
export async function packFilesToTarGz(
  files: FileList | File[],
  onProgress?: (p: PackProgress) => void,
): Promise<Blob> {
  const list = Array.from(files).filter((f) => {
    const rel = f.webkitRelativePath || f.name;
    return !shouldSkipPath(rel);
  });

  const parts: Uint8Array[] = [];
  let total = 0;
  let count = 0;

  for (const file of list) {
    const rel = (file.webkitRelativePath || file.name).replace(/^\/+/, "");
    if (!rel || rel.endsWith("/")) continue;
    const data = new Uint8Array(await file.arrayBuffer());
    parts.push(makeUstarHeader(rel, data.length, "0"));
    parts.push(padBlock(data));
    total += data.length;
    count += 1;
    onProgress?.({ files: count, bytes: total });
    if (total > MAX_UPLOAD_BYTES) {
      throw new Error(`Folder is larger than ${MAX_UPLOAD_BYTES / (1024 * 1024)} MiB after packing`);
    }
  }

  // Two empty blocks end the archive
  parts.push(new Uint8Array(1024));

  let rawLen = 0;
  for (const p of parts) rawLen += p.length;
  const raw = new Uint8Array(rawLen);
  let off = 0;
  for (const p of parts) {
    raw.set(p, off);
    off += p.length;
  }

  const gz = await gzipBytes(raw);
  if (gz.byteLength > MAX_UPLOAD_BYTES) {
    throw new Error(`Archive exceeds ${MAX_UPLOAD_BYTES / (1024 * 1024)} MiB limit`);
  }
  return new Blob([gz as BlobPart], { type: "application/gzip" });
}

export function isTarGzFile(file: File): boolean {
  const n = file.name.toLowerCase();
  return n.endsWith(".tar.gz") || n.endsWith(".tgz");
}

const MANIFEST_NAMES = new Set(["baks.toml", "baks.yaml", "baks.yml"]);

/**
 * True when the picked folder has a Dockerfile or baks manifest at the
 * effective root (after unwrapping a single top-level directory).
 */
export function folderHasDeployRoot(files: FileList | File[]): {
  ok: boolean;
  rootLabel: string;
  reason?: string;
} {
  const paths = Array.from(files)
    .map((f) => (f.webkitRelativePath || f.name).replace(/^\/+/, ""))
    .filter((p) => p && !p.endsWith("/") && !shouldSkipPath(p));

  if (paths.length === 0) {
    return {
      ok: false,
      rootLabel: "",
      reason: "That folder looks empty after skipping .git / node_modules / .next / bin.",
    };
  }

  const top = new Set(paths.map((p) => p.split("/")[0] || p));
  let strip = "";
  if (top.size === 1) {
    const only = [...top][0]!;
    const hasNested = paths.some((p) => p.includes("/"));
    if (hasNested) strip = only + "/";
  }

  const atRoot = (name: string) =>
    paths.some((p) => {
      const rel = strip && p.startsWith(strip) ? p.slice(strip.length) : p;
      return rel === name;
    });

  const hasDocker = atRoot("Dockerfile");
  const hasManifest = [...MANIFEST_NAMES].some((n) => atRoot(n));
  const rootLabel = strip ? strip.slice(0, -1) : "selected folder";

  if (!hasDocker && !hasManifest) {
    return {
      ok: false,
      rootLabel,
      reason: `No Dockerfile or baks.toml at the root of “${rootLabel}”. Pick an app folder (for example examples/hello), not the whole monorepo.`,
    };
  }
  return { ok: true, rootLabel };
}

