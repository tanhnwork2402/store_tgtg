import { z } from 'zod'

import { usernameSchema } from '@/features/auth/schemas'

export const profileSchema = z.object({
  full_name: z.string().trim().min(1, 'Vui lòng nhập họ tên').max(150, 'Họ tên tối đa 150 ký tự'),
  rank: z.string().trim().max(50, 'Tối đa 50 ký tự'),
  position: z.string().trim().max(100, 'Tối đa 100 ký tự'),
  phone: z
    .string()
    .trim()
    .refine((v) => v === '' || /^[0-9+ .-]{9,20}$/.test(v), 'Số điện thoại không hợp lệ'),
  location_id: z.number().nullable(),
})

export const createUserSchema = profileSchema.extend({
  username: usernameSchema,
  role_ids: z.array(z.number()).min(1, 'Chọn ít nhất 1 vai trò'),
})

export type ProfileValues = z.infer<typeof profileSchema>
export type CreateUserValues = z.infer<typeof createUserSchema>
