<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { reservationService } from '@/services/admin/reservationService'
import { serviceRequestService } from '@/services/admin/serviceRequestService'
import type { Reservation } from '@/types'

const route = useRoute()

const loading = ref(true)
const submitting = ref(false)
const errorMsg = ref('')
const successMsg = ref('')
const reservation = ref<Reservation | null>(null)

const roomUnitId = computed(() => String(route.query.room_unit_id || route.query.roomUnitId || ''))
const roomNumber = computed(() => String(route.query.room_number || route.query.roomNumber || route.query.room || ''))

const guestName = ref('')
const guestPhone = ref('')
const category = ref('amenities_request')
const title = ref('')
const description = ref('')
const priority = ref('medium')

const matchedReservationRoom = computed(() => {
  const res = reservation.value as any
  if (!res) return null
  const rooms = res.rooms || []
  if (roomUnitId.value) {
    const found = rooms.find((r: any) => r.room_unit_id === roomUnitId.value)
    if (found) return found
  }
  if (roomNumber.value) {
    const found = rooms.find((r: any) => String(r.room_unit?.room_number || '') === roomNumber.value)
    if (found) return found
  }
  return rooms[0] || null
})

const activeRoomUnit = computed(() => {
  const res = reservation.value as any
  if (!res) return null
  const fromResRoom = (matchedReservationRoom.value as any)?.room_unit
  if (fromResRoom) return fromResRoom
  if (res.room_unit) return res.room_unit
  return null
})

const activeRoom = computed(() => {
  const res = reservation.value as any
  if (!res) return null
  return (matchedReservationRoom.value as any)?.room || res.room || (activeRoomUnit.value as any)?.room || null
})

const displayRoomNumber = computed(() => {
  return (activeRoomUnit.value as any)?.room_number || roomNumber.value || '-'
})

const displayRoomName = computed(() => {
  const room = activeRoom.value as any
  return room?.name || room?.category?.name || 'Room'
})

const canSubmit = computed(() => {
  return !!reservation.value && !!(activeRoom.value as any)?.id && !!guestName.value.trim() && !!title.value.trim() && !!description.value.trim()
})

const loadCurrentGuest = async () => {
  loading.value = true
  errorMsg.value = ''
  try {
    const params: { roomUnitId?: string; roomNumber?: string } = {}
    if (roomUnitId.value) params.roomUnitId = roomUnitId.value
    if (roomNumber.value) params.roomNumber = roomNumber.value
    if (!params.roomUnitId && !params.roomNumber) {
      errorMsg.value = 'QR code kamar tidak valid (room unit tidak ditemukan).'
      return
    }
    const res = await reservationService.getCurrentByRoomUnit(params)
    reservation.value = res
    if (!res) {
      errorMsg.value = 'Tidak ada tamu aktif (checked-in) di kamar ini saat ini.'
      return
    }
    const r: any = res
    guestName.value = r.full_name || r.guest?.full_name || ''
    guestPhone.value = r.phone || r.guest?.phone || ''
  } catch (e: any) {
    errorMsg.value = e?.message || 'Gagal memuat data tamu aktif.'
  } finally {
    loading.value = false
  }
}

onMounted(loadCurrentGuest)

const submit = async () => {
  if (!reservation.value || !(activeRoom.value as any)?.id) return
  submitting.value = true
  errorMsg.value = ''
  successMsg.value = ''
  try {
    await serviceRequestService.create({
      room_id: (activeRoom.value as any).id,
      reservation_id: (reservation.value as any).id,
      guest_name: guestName.value.trim(),
      guest_phone: guestPhone.value.trim() || undefined,
      category: category.value as any,
      title: title.value.trim(),
      description: description.value.trim(),
      priority: priority.value as any,
    })
    successMsg.value = 'Permintaan layanan berhasil dikirim. Tim kami akan segera membantu.'
    title.value = ''
    description.value = ''
  } catch (e: any) {
    errorMsg.value = e?.message || 'Gagal mengirim permintaan layanan.'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-slate-50 py-10 px-4">
    <div class="max-w-2xl mx-auto">
      <div class="bg-white rounded-2xl shadow-sm border border-slate-200 overflow-hidden">
        <div class="px-6 py-5 border-b border-slate-100 bg-slate-900 text-white">
          <p class="text-xs uppercase tracking-[0.2em] text-slate-300">In-Room Service</p>
          <h1 class="text-2xl font-bold mt-1">Permintaan Layanan Kamar</h1>
          <p class="text-sm text-slate-300 mt-1">Scan QR kamar ini untuk meminta bantuan. Data tamu diambil otomatis dari tamu yang sedang check-in.</p>
        </div>

        <div class="p-6">
          <div v-if="loading" class="py-10 text-center text-slate-500">Memuat data tamu aktif...</div>

          <div v-else>
            <div v-if="errorMsg" class="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
              {{ errorMsg }}
            </div>
            <div v-if="successMsg" class="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
              {{ successMsg }}
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-6">
              <div class="rounded-xl border border-slate-200 bg-slate-50 px-4 py-3">
                <p class="text-xs text-slate-500">Nomor Kamar</p>
                <p class="font-semibold text-slate-900">{{ displayRoomNumber }}</p>
                <p class="text-xs text-slate-500 mt-0.5">{{ displayRoomName }}</p>
              </div>
              <div class="rounded-xl border border-slate-200 bg-slate-50 px-4 py-3">
                <p class="text-xs text-slate-500">Tamu Aktif (Checked-in)</p>
                <p class="font-semibold text-slate-900">{{ guestName || '-' }}</p>
                <p class="text-xs text-slate-500 mt-0.5">{{ reservation ? `Reservasi: ${(reservation as any).code || (reservation as any).id}` : 'Belum ada tamu aktif' }}</p>
              </div>
            </div>

            <form v-if="reservation" class="space-y-4" @submit.prevent="submit">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-1">Nama Tamu</label>
                  <input v-model="guestName" type="text" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" required />
                </div>
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-1">No. HP (opsional)</label>
                  <input v-model="guestPhone" type="text" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-1">Kategori</label>
                  <select v-model="category" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
                    <option value="amenities_request">Amenities (handuk, sabun, dll)</option>
                    <option value="extra_cleaning">Extra Cleaning / Ganti sprei</option>
                    <option value="maintenance_repair">Maintenance / Perbaikan</option>
                    <option value="incident_broken_item">Barang rusak/pecah</option>
                    <option value="other">Lainnya</option>
                  </select>
                </div>
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-1">Prioritas</label>
                  <select v-model="priority" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">
                    <option value="low">Low</option>
                    <option value="medium">Medium</option>
                    <option value="high">High</option>
                    <option value="urgent">Urgent</option>
                  </select>
                </div>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-1">Judul Permintaan</label>
                <input v-model="title" type="text" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" placeholder="Contoh: Minta tambahan handuk" required />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-1">Detail</label>
                <textarea v-model="description" rows="4" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" placeholder="Jelaskan kebutuhan Anda..." required></textarea>
              </div>

              <button type="submit" :disabled="submitting || !canSubmit" class="w-full rounded-lg bg-slate-900 text-white py-2.5 text-sm font-semibold hover:bg-slate-800 disabled:opacity-60">
                {{ submitting ? 'Mengirim...' : 'Kirim Permintaan' }}
              </button>
            </form>

            <div v-else class="text-sm text-slate-500">
              QR ini akan otomatis menampilkan tamu yang sedang check-in di kamar ini. Jika belum ada tamu check-in, form tidak dapat dikirim.
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
