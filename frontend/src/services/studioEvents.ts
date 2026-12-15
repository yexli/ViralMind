import { EventsOff, EventsOn } from "../../wailsjs/runtime/runtime"
import type { ChatDeltaPayload, ChatStatePayload } from "../types"

export interface StudioEventHandlers {
  onDelta(payload: ChatDeltaPayload): void
  onState(payload: ChatStatePayload): void
}

const CHAT_STATES = new Set(["queued", "streaming", "succeeded", "failed", "cancelled", "interrupted"])

function isRecord(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object"
}

export function isChatDeltaPayload(value: unknown): value is ChatDeltaPayload {
  if (!isRecord(value)) return false
  return typeof value.turnId === "string" && typeof value.sessionId === "string"
}

export function isChatStatePayload(value: unknown): value is ChatStatePayload {
  if (!isRecord(value)) return false
  return (
    typeof value.turnId === "string" &&
    typeof value.sessionId === "string" &&
    typeof value.state === "string" &&
    CHAT_STATES.has(value.state)
  )
}

function runtimeAvailable(): boolean {
  return (
    typeof window !== "undefined" &&
    Boolean(window.runtime) &&
    typeof window.runtime?.EventsOnMultiple === "function"
  )
}

function release(off: unknown, eventName: string): void {
  try {
    if (typeof off === "function") (off as () => void)()
    else EventsOff(eventName)
  } catch {
    // The runtime may already be gone during window teardown.
  }
}

/**
 * Subscribes to the two chat streams Wails emits. The returned function is the
 * only cleanup path: it calls the unsubscribe function returned by EventsOn and
 * falls back to EventsOff when the runtime does not provide one.
 */
export function subscribeStudioEvents(handlers: StudioEventHandlers): () => void {
  if (!runtimeAvailable()) return () => {}

  let offDelta: unknown
  let offState: unknown
  try {
    offDelta = EventsOn("chat:delta", (payload: unknown) => {
      if (isChatDeltaPayload(payload)) handlers.onDelta(payload)
    })
    offState = EventsOn("chat:state", (payload: unknown) => {
      if (isChatStatePayload(payload)) handlers.onState(payload)
    })
  } catch {
    release(offDelta, "chat:delta")
    release(offState, "chat:state")
    return () => {}
  }

  let closed = false
  return () => {
    if (closed) return
    closed = true
    release(offDelta, "chat:delta")
    release(offState, "chat:state")
  }
}
