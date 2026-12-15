export function formatDateTime(value: string | null | undefined): string {
  if (!value) return "—"
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, "0")
  return (
    date.getFullYear() +
    "-" +
    pad(date.getMonth() + 1) +
    "-" +
    pad(date.getDate()) +
    " " +
    pad(date.getHours()) +
    ":" +
    pad(date.getMinutes())
  )
}

export function formatBytes(bytes: number | null | undefined): string {
  if (typeof bytes !== "number" || !Number.isFinite(bytes) || bytes < 0) return "—"
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1).replace(/\.0$/, "") + " MB"
  if (bytes >= 1024) return Math.round(bytes / 1024) + " KB"
  return bytes + " B"
}

export function formatDimensions(width: number | null | undefined, height: number | null | undefined): string {
  if (!width || !height) return "—"
  return width + " × " + height + " px"
}

export function formatMime(mime: string | null | undefined): string {
  if (!mime) return "—"
  return mime.replace(/^image\//i, "").toUpperCase()
}

export function countLabel(count: number): string {
  return String(Number.isFinite(count) ? count : 0)
}
