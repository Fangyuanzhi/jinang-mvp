<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { http, ApiError } from '@/utils/http'

const viewMode = ref<'month' | 'week'>('month')
const currentDate = ref(new Date())
const nodes = ref<any[]>([])
const loading = ref(false)
const errorMsg = ref('')
const selectedDate = ref('')
const selectedNodes = ref<any[]>([])
const showNodeDetail = ref(false)
const showAddForm = ref(false)

// Node type filter
const typeFilter = ref('')
const nodeTypes = ref<{ type: string; label: string; builtin: string }[]>([])

// Add form
const addForm = ref({
  type: 'custom',
  title: '',
  node_date: '',
  lunar: false,
  lead_days: 0
})

const weekdays = ['日', '一', '二', '三', '四', '五', '六']

const currentYearMonth = computed(() => {
  const d = currentDate.value
  return `${d.getFullYear()}年${d.getMonth() + 1}月`
})

const currentWeekLabel = computed(() => {
  const { start, end } = getWeekRange(currentDate.value)
  return `${formatDateShort(start)} - ${formatDateShort(end)}`
})

function formatDateShort(d: Date) {
  return `${d.getMonth() + 1}/${d.getDate()}`
}

function getWeekRange(date: Date) {
  const day = date.getDay()
  const diff = day === 0 ? 6 : day - 1 // Monday as first day
  const start = new Date(date)
  start.setDate(date.getDate() - diff)
  const end = new Date(start)
  end.setDate(start.getDate() + 6)
  return { start, end }
}

function getDaysInMonth(year: number, month: number) {
  return new Date(year, month + 1, 0).getDate()
}

function getFirstDayOfMonth(year: number, month: number) {
  return new Date(year, month, 1).getDay()
}

const calendarDays = computed(() => {
  const year = currentDate.value.getFullYear()
  const month = currentDate.value.getMonth()
  const daysInMonth = getDaysInMonth(year, month)
  const firstDay = getFirstDayOfMonth(year, month)

  const days: { date: string; day: number; current: boolean; nodes: any[] }[] = []

  // Previous month padding
  const prevMonthDays = getDaysInMonth(year, month - 1)
  for (let i = firstDay - 1; i >= 0; i--) {
    days.push({
      date: '',
      day: prevMonthDays - i,
      current: false,
      nodes: []
    })
  }

  // Current month
  const monthStr = String(month + 1).padStart(2, '0')
  for (let i = 1; i <= daysInMonth; i++) {
    const date = `${year}-${monthStr}-${String(i).padStart(2, '0')}`
    const dateNodes = nodes.value.filter(n => n.node_date === date)
    days.push({
      date,
      day: i,
      current: true,
      nodes: dateNodes
    })
  }

  // Next month padding to fill 6 rows (42 cells)
  const remaining = 42 - days.length
  for (let i = 1; i <= remaining; i++) {
    days.push({
      date: '',
      day: i,
      current: false,
      nodes: []
    })
  }

  return days
})

const weekDays = computed(() => {
  const { start } = getWeekRange(currentDate.value)
  const days: { date: string; day: number; label: string; nodes: any[] }[] = []

  for (let i = 0; i < 7; i++) {
    const d = new Date(start)
    d.setDate(start.getDate() + i)
    const date = d.toISOString().split('T')[0]
    const dateNodes = nodes.value.filter(n => n.node_date === date)
    days.push({
      date,
      day: d.getDate(),
      label: weekdays[i],
      nodes: dateNodes
    })
  }

  return days
})

function nodeTypeColor(type: string): string {
  const colors: Record<string, string> = {
    holiday: '#e54d42',
    solar_term: '#07C160',
    finance: '#8B5CF6',
    birthday: '#E6A23C',
    anniversary: '#F59E0B',
    exam: '#3B82F6',
    business: '#6366F1',
    travel: '#10B981',
    custom: '#6B7280'
  }
  return colors[type] || '#6B7280'
}

function nodeTypeLabel(type: string): string {
  const t = nodeTypes.value.find(x => x.type === type)
  return t?.label || type
}

async function loadTypes() {
  try {
    const r = await http.get<{ items: { type: string; label: string; builtin: string }[] }>('/nodes/types')
    nodeTypes.value = r.items || []
  } catch (e) {
    console.error('load types failed', e)
  }
}

async function loadNodes() {
  loading.value = true
  errorMsg.value = ''
  try {
    let start: string, end: string
    if (viewMode.value === 'month') {
      const year = currentDate.value.getFullYear()
      const month = currentDate.value.getMonth()
      const days = getDaysInMonth(year, month)
      start = `${year}-${String(month + 1).padStart(2, '0')}-01`
      end = `${year}-${String(month + 1).padStart(2, '0')}-${String(days).padStart(2, '0')}`
    } else {
      const range = getWeekRange(currentDate.value)
      start = range.start.toISOString().split('T')[0]
      end = range.end.toISOString().split('T')[0]
    }
    const params: any = { start, end }
    if (typeFilter.value) params.type = typeFilter.value

    const r = await http.get<{ items: any[]; start: string; end: string }>('/nodes', params)
    nodes.value = r.items || []
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

function prev() {
  if (viewMode.value === 'month') {
    currentDate.value = new Date(currentDate.value.getFullYear(), currentDate.value.getMonth() - 1, 1)
  } else {
    const d = new Date(currentDate.value)
    d.setDate(d.getDate() - 7)
    currentDate.value = d
  }
  loadNodes()
}

function next() {
  if (viewMode.value === 'month') {
    currentDate.value = new Date(currentDate.value.getFullYear(), currentDate.value.getMonth() + 1, 1)
  } else {
    const d = new Date(currentDate.value)
    d.setDate(d.getDate() + 7)
    currentDate.value = d
  }
  loadNodes()
}

function today() {
  currentDate.value = new Date()
  loadNodes()
}

function onDayClick(day: { date: string; nodes: any[] }) {
  if (!day.date) return
  selectedDate.value = day.date
  selectedNodes.value = day.nodes
  if (day.nodes.length > 0) {
    showNodeDetail.value = true
  } else {
    openAddForm(day.date)
  }
}

function openAddForm(date?: string) {
  addForm.value = {
    type: 'custom',
    title: '',
    node_date: date || selectedDate.value || new Date().toISOString().split('T')[0],
    lunar: false,
    lead_days: 0
  }
  showAddForm.value = true
}

async function saveNode() {
  if (!addForm.value.title) {
    uni.showToast({ title: '请输入标题', icon: 'none' })
    return
  }
  try {
    await http.post('/nodes', addForm.value)
    uni.showToast({ title: '已添加', icon: 'success' })
    showAddForm.value = false
    loadNodes()
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '添加失败', icon: 'none' })
  }
}

async function deleteNode(id: number) {
  const res = await uni.showModal({ title: '确认删除？', content: '删除后不可恢复' })
  if (!res.confirm) return
  try {
    await http.del(`/nodes/${id}`)
    uni.showToast({ title: '已删除', icon: 'success' })
    showNodeDetail.value = false
    loadNodes()
  } catch (e) {
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}

function isBuiltinNode(node: any): boolean {
  return node.user_id === 0
}

function goToPouch(node: any) {
  // TODO: navigate to pouch detail when pouch system is ready
  uni.showToast({ title: '锦囊功能开发中', icon: 'none' })
}

onMounted(() => {
  loadTypes()
  loadNodes()
})

onShow(() => {
  loadNodes()
})

watch(typeFilter, () => loadNodes())
</script>

<template>
  <view class="page">
    <!-- Header -->
    <view class="header">
      <view class="nav-row">
        <view class="view-switch">
          <text :class="['tab', viewMode === 'month' ? 'active' : '']" @tap="viewMode = 'month'; loadNodes()">月</text>
          <text :class="['tab', viewMode === 'week' ? 'active' : '']" @tap="viewMode = 'week'; loadNodes()">周</text>
        </view>
        <view class="date-nav">
          <text class="arrow" @tap="prev">‹</text>
          <text class="title">{{ viewMode === 'month' ? currentYearMonth : currentWeekLabel }}</text>
          <text class="arrow" @tap="next">›</text>
        </view>
        <text class="today-btn" @tap="today">今天</text>
      </view>

      <!-- Filter -->
      <scroll-view class="type-filter" scroll-x>
        <text :class="['filter-item', typeFilter === '' ? 'active' : '']" @tap="typeFilter = ''">全部</text>
        <text
          v-for="t in nodeTypes"
          :key="t.type"
          :class="['filter-item', typeFilter === t.type ? 'active' : '']"
          :style="{ color: typeFilter === t.type ? nodeTypeColor(t.type) : '' }"
          @tap="typeFilter = t.type"
        >
          {{ t.label }}
        </text>
      </scroll-view>
    </view>

    <!-- Month View -->
    <view v-if="viewMode === 'month'" class="calendar">
      <view class="weekdays">
        <text v-for="w in weekdays" :key="w" class="weekday">{{ w }}</text>
      </view>
      <view class="days-grid">
        <view
          v-for="(d, i) in calendarDays"
          :key="i"
          :class="['day-cell', d.current ? 'current' : 'muted', d.date === selectedDate ? 'selected' : '']"
          @tap="onDayClick(d)"
        >
          <text class="day-num">{{ d.day }}</text>
          <view v-if="d.nodes.length > 0" class="dots">
            <view
              v-for="n in d.nodes.slice(0, 4)"
              :key="n.id"
              class="dot"
              :style="{ background: nodeTypeColor(n.type) }"
            />
          </view>
        </view>
      </view>
    </view>

    <!-- Week View -->
    <view v-else class="week-view">
      <view class="week-row">
        <view
          v-for="d in weekDays"
          :key="d.date"
          :class="['week-cell', d.date === selectedDate ? 'selected' : '']"
          @tap="onDayClick(d)"
        >
          <text class="week-label">{{ d.label }}</text>
          <text class="week-day">{{ d.day }}</text>
          <view v-if="d.nodes.length > 0" class="dots">
            <view
              v-for="n in d.nodes.slice(0, 3)"
              :key="n.id"
              class="dot"
              :style="{ background: nodeTypeColor(n.type) }"
            />
          </view>
        </view>
      </view>
    </view>

    <!-- Add Button -->
    <button class="fab" @tap="openAddForm()">+</button>

    <!-- Node Detail Popup -->
    <view v-if="showNodeDetail" class="popup-overlay" @tap="showNodeDetail = false">
      <view class="popup" @tap.stop>
        <view class="popup-header">
          <text class="popup-title">{{ selectedDate }} ({{ selectedNodes.length }}个节点)</text>
          <text class="close" @tap="showNodeDetail = false">×</text>
        </view>
        <view class="popup-body">
          <view v-for="n in selectedNodes" :key="n.id" class="node-item" @tap="goToPouch(n)">
            <view class="node-dot" :style="{ background: nodeTypeColor(n.type) }" />
            <view class="node-info">
              <text class="node-title">{{ n.title }}</text>
              <text class="node-type">{{ nodeTypeLabel(n.type) }}</text>
              <text v-if="n.lead_days > 0" class="node-lead">提前 {{ n.lead_days }} 天提醒</text>
            </view>
            <view v-if="!isBuiltinNode(n)" class="node-actions">
              <text class="action-del" @tap.stop="deleteNode(n.id)">删除</text>
            </view>
          </view>
        </view>
        <button class="add-node-btn" @tap="showNodeDetail = false; openAddForm(selectedDate)">+ 添加节点</button>
      </view>
    </view>

    <!-- Add Form Popup -->
    <view v-if="showAddForm" class="popup-overlay" @tap="showAddForm = false">
      <view class="popup" @tap.stop>
        <view class="popup-header">
          <text class="popup-title">添加节点</text>
          <text class="close" @tap="showAddForm = false">×</text>
        </view>
        <view class="popup-body">
          <view class="form-field">
            <text class="label">类型</text>
            <picker mode="selector" :range="nodeTypes.map(t => t.label)" :value="nodeTypes.findIndex(t => t.type === addForm.type)" @change="(e: any) => addForm.type = nodeTypes[e.detail.value].type">
              <view class="picker">{{ nodeTypeLabel(addForm.type) }}</view>
            </picker>
          </view>
          <view class="form-field">
            <text class="label">标题</text>
            <input v-model="addForm.title" class="input" placeholder="如：国庆出行" maxlength="64" />
          </view>
          <view class="form-field">
            <text class="label">日期</text>
            <picker mode="date" :value="addForm.node_date" @change="(e: any) => addForm.node_date = e.detail.value">
              <view class="picker">{{ addForm.node_date }}</view>
            </picker>
          </view>
          <view class="form-field switch">
            <text class="label">农历日期</text>
            <switch :checked="addForm.lunar" @change="(e: any) => addForm.lunar = e.detail.value" />
          </view>
          <view class="form-field">
            <text class="label">提前提醒天数</text>
            <slider :value="addForm.lead_days" min="0" max="30" show-value @change="(e: any) => addForm.lead_days = e.detail.value" />
          </view>
        </view>
        <view class="popup-footer">
          <button class="btn-primary" @tap="saveNode">保存</button>
        </view>
      </view>
    </view>

    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>
  </view>
</template>

<style lang="scss" scoped>
.page { min-height: 100vh; background: #f8f9fa; }

.header {
  background: #fff;
  padding: 24rpx 0;
}

.nav-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 32rpx;
  margin-bottom: 20rpx;
}

.view-switch {
  display: flex;
  background: #f5f5f5;
  border-radius: 32rpx;
  overflow: hidden;
}

.tab {
  padding: 12rpx 32rpx;
  font-size: 26rpx;
  color: #666;
}

.tab.active {
  background: #E6A23C;
  color: #fff;
}

.date-nav {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.arrow {
  font-size: 40rpx;
  color: #666;
  padding: 0 16rpx;
}

.title {
  font-size: 32rpx;
  font-weight: 600;
}

.today-btn {
  font-size: 24rpx;
  color: #E6A23C;
  padding: 8rpx 20rpx;
  background: #FFF8E7;
  border-radius: 24rpx;
}

.type-filter {
  white-space: nowrap;
  padding: 0 24rpx;
}

.filter-item {
  display: inline-block;
  padding: 8rpx 24rpx;
  margin: 0 8rpx;
  font-size: 24rpx;
  color: #666;
  background: #f5f5f5;
  border-radius: 24rpx;
}

.filter-item.active {
  background: #E6A23C;
  color: #fff;
}

.calendar {
  padding: 24rpx;
}

.weekdays {
  display: flex;
  margin-bottom: 16rpx;
}

.weekday {
  flex: 1;
  text-align: center;
  font-size: 24rpx;
  color: #999;
}

.days-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 8rpx;
}

.day-cell {
  aspect-ratio: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: #fff;
  border-radius: 12rpx;
  padding: 8rpx;
}

.day-cell.muted {
  opacity: 0.4;
  background: #f5f5f5;
}

.day-cell.selected {
  background: #FFF8E7;
  border: 2rpx solid #E6A23C;
}

.day-num {
  font-size: 28rpx;
  color: #333;
}

.dots {
  display: flex;
  gap: 4rpx;
  margin-top: 4rpx;
}

.dot {
  width: 8rpx;
  height: 8rpx;
  border-radius: 50%;
}

.week-view {
  padding: 24rpx;
}

.week-row {
  display: flex;
  gap: 16rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
}

.week-cell {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx 0;
  border-radius: 12rpx;
}

.week-cell.selected {
  background: #FFF8E7;
  border: 2rpx solid #E6A23C;
}

.week-label {
  font-size: 22rpx;
  color: #999;
  margin-bottom: 8rpx;
}

.week-day {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 8rpx;
}

.fab {
  position: fixed;
  right: 48rpx;
  bottom: 120rpx;
  width: 96rpx;
  height: 96rpx;
  line-height: 96rpx;
  border-radius: 50%;
  background: #E6A23C;
  color: #fff;
  font-size: 48rpx;
  font-weight: 300;
  box-shadow: 0 4rpx 16rpx rgba(230, 162, 60, 0.4);
}

.popup-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.popup {
  width: 86%;
  max-height: 70vh;
  background: #fff;
  border-radius: 24rpx;
  overflow: hidden;
}

.popup-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1px solid #f5f5f5;
}

.popup-title {
  font-size: 32rpx;
  font-weight: 600;
}

.close {
  font-size: 40rpx;
  color: #999;
}

.popup-body {
  padding: 24rpx 32rpx;
  max-height: 50vh;
  overflow-y: auto;
}

.node-item {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 1px solid #f5f5f5;
}

.node-dot {
  width: 12rpx;
  height: 12rpx;
  border-radius: 50%;
  margin-right: 20rpx;
  flex-shrink: 0;
}

.node-info {
  flex: 1;
}

.node-title {
  font-size: 28rpx;
  color: #333;
  display: block;
}

.node-type {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
  display: block;
}

.node-lead {
  font-size: 20rpx;
  color: #E6A23C;
  margin-top: 4rpx;
  display: block;
}

.node-actions {
  flex-shrink: 0;
}

.action-del {
  font-size: 24rpx;
  color: #e54d42;
  padding: 8rpx 16rpx;
}

.add-node-btn {
  margin: 24rpx 32rpx;
  height: 80rpx;
  line-height: 80rpx;
  background: #f5f5f5;
  color: #666;
  border-radius: 12rpx;
  font-size: 28rpx;
}

.form-field {
  margin-bottom: 32rpx;
}

.form-field.switch {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.label {
  font-size: 24rpx;
  color: #666;
  margin-bottom: 12rpx;
  display: block;
}

.input {
  width: 100%;
  height: 80rpx;
  padding: 0 20rpx;
  border: 1px solid #eee;
  border-radius: 12rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.picker {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 20rpx;
  border: 1px solid #eee;
  border-radius: 12rpx;
  font-size: 28rpx;
  color: #555;
}

.popup-footer {
  padding: 24rpx 32rpx 48rpx;
  border-top: 1px solid #f5f5f5;
}

.btn-primary {
  width: 100%;
  height: 88rpx;
  line-height: 88rpx;
  background: #E6A23C;
  color: #fff;
  border-radius: 12rpx;
  font-size: 30rpx;
}

.error {
  display: block;
  text-align: center;
  color: #e54d42;
  margin: 32rpx;
}
</style>
