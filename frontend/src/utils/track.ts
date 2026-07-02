// Analytics tracking SDK
import { http } from './http'

interface TrackEvent {
  name: string
  props?: Record<string, any>
  user_id?: number
  anon_id: string
  ts: number
}

const QUEUE_KEY = 'track_queue'
const ANON_ID_KEY = 'track_anon_id'
const FLUSH_SIZE = 10
const FLUSH_INTERVAL = 5000

let queue: TrackEvent[] = []
let flushTimer: ReturnType<typeof setInterval> | null = null
let isOffline = false

/**
 * Initialize tracking SDK
 */
export function initTrack() {
  // Load pending events from storage
  try {
    const pending = uni.getStorageSync(QUEUE_KEY)
    if (pending && Array.isArray(pending)) {
      queue = pending
    }
  } catch {
    queue = []
  }

  // Start flush timer
  flushTimer = setInterval(flush, FLUSH_INTERVAL)

  // Listen for network status
  uni.onNetworkStatusChange((res) => {
    isOffline = !res.isConnected
    if (!isOffline && queue.length > 0) {
      flush()
    }
  })
}

/**
 * Generate or retrieve anonymous ID
 */
function getAnonId(): string {
  let anonId = uni.getStorageSync(ANON_ID_KEY)
  if (!anonId) {
    anonId = generateId()
    uni.setStorageSync(ANON_ID_KEY, anonId)
  }
  return anonId
}

function generateId(): string {
  return 'anon_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9)
}

/**
 * Track an event
 */
export function track(name: string, props?: Record<string, any>) {
  const event: TrackEvent = {
    name,
    props,
    anon_id: getAnonId(),
    ts: Date.now()
  }

  queue.push(event)

  // Persist to storage
  uni.setStorageSync(QUEUE_KEY, queue)

  // Flush if queue is full
  if (queue.length >= FLUSH_SIZE) {
    flush()
  }
}

/**
 * Track with user ID (for authenticated users)
 */
export function trackWithUser(name: string, userId: number, props?: Record<string, any>) {
  const event: TrackEvent = {
    name,
    props,
    user_id: userId,
    anon_id: getAnonId(),
    ts: Date.now()
  }

  queue.push(event)
  uni.setStorageSync(QUEUE_KEY, queue)

  if (queue.length >= FLUSH_SIZE) {
    flush()
  }
}

/**
 * Flush events to server
 */
async function flush() {
  if (queue.length === 0 || isOffline) return

  const batch = queue.splice(0, FLUSH_SIZE)
  const anonId = getAnonId()

  try {
    await http.post('/events/batch', {
      events: batch,
      anon_id: anonId
    })

    // Update storage with remaining queue
    uni.setStorageSync(QUEUE_KEY, queue)
  } catch (e) {
    // Put back failed events
    queue.unshift(...batch)
    uni.setStorageSync(QUEUE_KEY, queue)
    console.error('track flush failed', e)
  }
}

/**
 * Force flush all pending events
 */
export function flushAll(): Promise<void> {
  return new Promise((resolve) => {
    const doFlush = () => {
      if (queue.length === 0) {
        resolve()
        return
      }
      flush().then(() => {
        if (queue.length > 0) {
          setTimeout(doFlush, 100)
        } else {
          resolve()
        }
      })
    }
    doFlush()
  })
}

/**
 * Page view tracking helper
 */
export function trackPageView(page: string, params?: Record<string, any>) {
  track('page_view', { page, ...params })
}

/**
 * Pouch interaction tracking
 */
export function trackPouchClick(pouchId: number, kind: string) {
  track('pouch_click', { pouch_id: pouchId, kind })
}

export function trackPouchOpen(pouchId: number, kind: string, rarity: string) {
  track('pouch_open', { pouch_id: pouchId, kind, rarity })
}

export function trackFavorite(pouchId: number, action: 'add' | 'remove') {
  track('favorite', { pouch_id: pouchId, action })
}

/**
 * Share tracking
 */
export function trackShare(channel: string, target?: string) {
  track('share', { channel, target })
}

/**
 * Contact tracking
 */
export function trackContactAdd(relation?: string) {
  track('contact_add', { relation })
}

/**
 * Special pouch generation tracking
 */
export function trackSpecialGenerate(scene: string, success: boolean) {
  track('special_generate', { scene, success })
}

/**
 * Ad tracking
 */
export function trackAdWatch(adType: string, completed: boolean) {
  track('ad_watch', { ad_type: adType, completed })
}

/**
 * Invite tracking
 */
export function trackInviteSuccess(inviteeId?: number) {
  track('invite_success', { invitee_id: inviteeId })
}

/**
 * Bind phone tracking
 */
export function trackBindPhone(success: boolean) {
  track('bind_phone', { success })
}

/**
 * Subscribe tracking
 */
export function trackSubscribe(subscribed: boolean) {
  track('subscribe', { subscribed })
}

/**
 * Cleanup tracking SDK
 */
export function destroyTrack() {
  if (flushTimer) {
    clearInterval(flushTimer)
    flushTimer = null
  }
  flushAll()
}
