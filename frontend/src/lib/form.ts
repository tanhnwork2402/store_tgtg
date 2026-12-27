import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'

import { ApiError, errorMessage } from './api'

/**
 * Gắn lỗi theo trường từ backend (error.fields) vào form.
 * Trả về thông báo chung để hiện phía trên form (hoặc "" nếu chỉ có lỗi theo trường).
 */
export function applyServerErrors<T extends FieldValues>(err: unknown, setError: UseFormSetError<T>): string {
  if (err instanceof ApiError && Object.keys(err.fields).length > 0) {
    for (const [field, message] of Object.entries(err.fields)) {
      setError(field as Path<T>, { type: 'server', message })
    }
    return ''
  }
  return errorMessage(err)
}
