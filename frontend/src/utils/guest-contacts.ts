// Local contact storage for the guest (pre-bind) state. When the user is not
// logged in, contacts are written here; on phone bind, mergeGuestData() pushes
// them to /contacts/import. Keep the shape compatible with ContactInput.
const GUEST_CONTACTS = 'guest_contacts'

export interface GuestContact {
  name: string
  relation?: string
  birthday_type?: string
  birthday?: string
  anniversary?: string
  tags?: string
  budget_min?: number
  budget_max?: number
  notify_enabled?: boolean
}

export function getGuestContacts(): GuestContact[] {
  return (uni.getStorageSync(GUEST_CONTACTS) || []) as GuestContact[]
}

export function addGuestContact(c: GuestContact): GuestContact[] {
  const list = getGuestContacts()
  // Silent dedupe by (name, birthday) — matches server-side import semantics.
  const exists = list.some(
    (x) => x.name === c.name && (x.birthday || '') === (c.birthday || ''),
  )
  if (!exists) list.push(c)
  uni.setStorageSync(GUEST_CONTACTS, list)
  return list
}

export function clearGuestContacts() {
  uni.removeStorageSync(GUEST_CONTACTS)
}
