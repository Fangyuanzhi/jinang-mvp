// Guest → cloud merge. Before a phone is bound, the mini-program stores
// contacts/nodes locally (uni.setStorageSync). After bind success we push
// them to the cloud and clear the local cache. The server dedupes by
// (user_id, name, birthday) for contacts — see add-account-system design.
//
// The /contacts/import and /calendar-nodes/import endpoints are implemented
// in the contact/calendar changes; until then this is a safe no-op when the
// local cache is empty, and tolerates endpoint absence without failing the
// bind flow.
import { http } from '@/utils/http'

const GUEST_CONTACTS = 'guest_contacts'
const GUEST_NODES = 'guest_nodes'

interface GuestContact {
  name: string
  relation?: string
  birthday?: string
  birthday_type?: string
  tags?: string
}

interface GuestNode {
  type: string
  title: string
  node_date: string
  lunar?: boolean
  lead_days?: number
}

/** Push locally-cached guest contacts & nodes to the cloud, then clear cache. */
export async function mergeGuestData(): Promise<void> {
  const contacts = (uni.getStorageSync(GUEST_CONTACTS) || []) as GuestContact[]
  const nodes = (uni.getStorageSync(GUEST_NODES) || []) as GuestNode[]

  if (contacts.length) {
    try {
      await http.post('/contacts/import', { items: contacts })
      uni.removeStorageSync(GUEST_CONTACTS)
    } catch (e) {
      // Endpoints may not exist yet (contact change pending); keep cache.
      console.warn('[guest-merge] contacts import failed', e)
    }
  }
  if (nodes.length) {
    try {
      await http.post('/calendar-nodes/import', { items: nodes })
      uni.removeStorageSync(GUEST_NODES)
    } catch (e) {
      console.warn('[guest-merge] nodes import failed', e)
    }
  }
}
