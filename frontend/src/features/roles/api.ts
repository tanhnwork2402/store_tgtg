import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api'

export type Permission = {
  id: number
  code: string
  module: string
  name: string
  description: string | null
  sort_order: number
}

export type Role = {
  id: number
  code: string
  name: string
  description: string | null
  is_system: boolean
  is_active: boolean
  created_at: string
  updated_at: string
}

export type RoleSummary = Role & { user_count: number; permission_count: number }
export type RoleDetail = Role & { permission_ids: number[] }

export type RoleInput = {
  code?: string
  name: string
  description: string
  is_active?: boolean
  permission_ids: number[]
}

export const rolesApi = {
  permissions: () => api.get<{ items: Permission[] }>('/permissions').then((r) => r.items),
  list: () => api.get<{ items: RoleSummary[] }>('/roles').then((r) => r.items),
  get: (id: number) => api.get<RoleDetail>(`/roles/${id}`),
  create: (input: RoleInput) => api.post<RoleDetail>('/roles', input),
  update: (id: number, input: RoleInput) => api.put<RoleDetail>(`/roles/${id}`, input),
  remove: (id: number, reason: string) => api.post<void>(`/roles/${id}/delete`, { reason }),
}

export const roleKeys = {
  all: ['roles'] as const,
  list: ['roles', 'list'] as const,
  detail: (id: number) => ['roles', 'detail', id] as const,
  permissions: ['permissions'] as const,
}

export function usePermissionList() {
  return useQuery({ queryKey: roleKeys.permissions, queryFn: rolesApi.permissions, staleTime: 10 * 60_000 })
}

export function useRoles() {
  return useQuery({ queryKey: roleKeys.list, queryFn: rolesApi.list })
}

/** Nhóm quyền theo module, giữ thứ tự sort_order. */
export function groupByModule(perms: Permission[]): { module: string; items: Permission[] }[] {
  const groups: { module: string; items: Permission[] }[] = []
  for (const p of perms) {
    const g = groups.find((x) => x.module === p.module)
    if (g) g.items.push(p)
    else groups.push({ module: p.module, items: [p] })
  }
  return groups
}
