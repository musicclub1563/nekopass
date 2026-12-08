import type {ProbeNode} from './api'

// Disk cards have three states: no sample yet, a working sample, or a sample
// that proves the configured path is unusable. The last one must name the path
// instead of falling back to "等待采样".
export type DiskState =
  | {state: 'ready'}
  | {state: 'waiting'}
  | {state: 'error'; message: string}

export function diskState(node: Pick<ProbeNode, 'disk_path' | 'metrics'>): DiskState {
  const probe = node.metrics
  if (!probe) return {state: 'waiting'}
  if (probe.disk_ready) return {state: 'ready'}
  // Only admins receive disk_path/disk_error; regular users get the bare reason.
  const path = node.disk_path ? `：${node.disk_path}` : ''
  const reason = probe.disk_error ? `（${probe.disk_error}）` : ''
  if (!path && !reason) return {state: 'error', message: '磁盘采样不可用'}
  return {state: 'error', message: `磁盘路径不可用${path}${reason}`}
}

// Short text for the chart body; the full reason stays in the card detail.
export function diskEmptyText(state: DiskState): string {
  return state.state === 'error' ? '磁盘不可用' : '等待采样'
}
