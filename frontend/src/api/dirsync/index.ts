import { get, post, del } from '@/utils/request'

export interface SyncDir {
  id: string
  kb_id: string
  path: string
  enabled: boolean
  status: 'idle' | 'scanning' | 'error'
  last_scan_at?: string | null
  last_scan_files: number
  last_scan_added: number
  last_scan_updated: number
  last_scan_deleted: number
  last_error: string
}

export interface SyncFile {
  id: string
  path: string
  state: 'active' | 'deleted'
  knowledge_id: string
}

const base = (kbId: string) => `/knowledge-bases/${kbId}/sync-dirs`

export function listSyncDirs(kbId: string) {
  return get<SyncDir[]>(base(kbId))
}

export function createSyncDir(kbId: string, path: string) {
  return post<SyncDir>(base(kbId), { path })
}

export function deleteSyncDir(kbId: string, dirId: string) {
  return del(base(kbId) + '/' + dirId)
}

export function scanSyncDir(kbId: string, dirId: string) {
  return post(base(kbId) + '/' + dirId + '/scan')
}

export function listSyncFiles(kbId: string, dirId: string) {
  return get<SyncFile[]>(base(kbId) + '/' + dirId + '/files')
}
