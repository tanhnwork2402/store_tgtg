import { useEffect, useState } from 'react'

/** Trả về giá trị sau khi người dùng ngừng gõ `ms` mili giây (đỡ gọi API mỗi phím bấm). */
export function useDebounce<T>(value: T, ms = 300): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return debounced
}
