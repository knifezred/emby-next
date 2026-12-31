// Shared display labels and pagination helpers used by admin and media views.

const PERSON_KIND_LABELS = { actor: '演员', director: '导演', writer: '编剧' }
const SCAN_STATUS_LABELS = { completed: '已完成', aborted: '已中止', running: '进行中', error: '失败' }

export function personKindLabel(kind) {
  return PERSON_KIND_LABELS[String(kind || '').toLowerCase()] || kind || ''
}

export function versionLabel(name) {
  return !name || name === 'Default' ? '默认版本' : name
}

export function resourceLabel(label) {
  return !label || label === 'Default' ? '默认' : label
}

export function resourceStatusLabel(status) {
  if (status === 'ok') return '正常'
  if (status === 'needs_review') return '待核对'
  return status || '未知'
}

export function scanStatusLabel(status) {
  return SCAN_STATUS_LABELS[String(status || '').toLowerCase()] || status || '未知'
}

// pager returns the shared Naive UI pagination props for remote tables.
export function pager(page, pageSize, total) {
  return {
    page,
    pageSize,
    itemCount: total,
    showSizePicker: false,
    pageSlot: 5,
    showQuickJumper: total > pageSize * 5,
  }
}
