import { useMemo } from 'react'

import { useAuth } from '@/features/auth/useAuth'

import { filterNav, NAV, searchEntries } from './nav'

/** Menu + danh sách tìm kiếm đã lọc theo quyền của người đang đăng nhập. */
export function useNav() {
  const { user } = useAuth()
  const perms = user?.permissions
  return useMemo(() => {
    const nav = filterNav(NAV, perms ?? [])
    return { nav, entries: searchEntries(nav) }
  }, [perms])
}
