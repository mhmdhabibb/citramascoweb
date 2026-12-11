export type RoomUnitStatusCode =
  | 'VC'
  | 'VD'
  | 'OC'
  | 'OD'
  | 'OOO'
  | 'OOS'
  | 'DND'
  | 'SO'
  | 'reserved'

const statusMap: Record<string, string> = {
  vc: 'VC',
  'vacant_clean': 'VC',
  'vacant clean': 'VC',
  available: 'VC',
  vd: 'VD',
  dirty: 'VD',
  'vacant_dirty': 'VD',
  'vacant dirty': 'VD',
  oc: 'OC',
  occupied: 'OC',
  'occupied_clean': 'OC',
  'occupied clean': 'OC',
  od: 'OD',
  'occupied_dirty': 'OD',
  ooo: 'OOO',
  maintenance: 'OOO',
  'out of order': 'OOO',
  oos: 'OOS',
  'out of service': 'OOS',
  dnd: 'DND',
  'do not disturb': 'DND',
  so: 'SO',
  'sleep out': 'SO',
  reserved: 'reserved',
}

export function normalizeRoomUnitStatus(status?: string | null): string {
  if (!status) return 'VC'
  const st = String(status).trim()
  const mapped = statusMap[st.toLowerCase()]
  if (mapped) return mapped
  return st.toUpperCase()
}

export function isRoomUnitVacantClean(unit: { status?: string | null } | null | undefined): boolean {
  if (!unit) return false
  return normalizeRoomUnitStatus(unit.status) === 'VC'
}

export function isRoomUnitOccupied(unit: { status?: string | null } | null | undefined): boolean {
  if (!unit) return false
  const s = normalizeRoomUnitStatus(unit.status)
  return s === 'OC' || s === 'OD'
}

export function isRoomUnitDirty(unit: { status?: string | null } | null | undefined): boolean {
  if (!unit) return false
  const s = normalizeRoomUnitStatus(unit.status)
  return s === 'VD' || s === 'OD'
}

export function isRoomUnitMaintenance(unit: { status?: string | null } | null | undefined): boolean {
  if (!unit) return false
  const s = normalizeRoomUnitStatus(unit.status)
  return s === 'OOO' || s === 'OOS'
}
