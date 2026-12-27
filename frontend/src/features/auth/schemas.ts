import { z } from 'zod'

// Kiểm tra phía trình duyệt để báo lỗi nhanh. Backend vẫn kiểm tra lại (nguồn sự thật).

export const usernameSchema = z
  .string()
  .trim()
  .regex(/^[a-zA-Z0-9._-]{3,50}$/, 'Tên đăng nhập gồm 3-50 ký tự: chữ không dấu, số, dấu chấm, gạch dưới hoặc gạch ngang')

/** Mật khẩu mới theo chính sách: tối thiểu minLength, có chữ và số. */
export function passwordSchema(minLength: number) {
  return z
    .string()
    .min(minLength, `Mật khẩu phải có ít nhất ${minLength} ký tự`)
    .max(128, 'Mật khẩu tối đa 128 ký tự')
    .refine((v) => /\p{L}/u.test(v) && /\p{N}/u.test(v), 'Mật khẩu phải có cả chữ cái và chữ số')
}

export const loginSchema = z.object({
  username: z.string().trim().min(1, 'Vui lòng nhập tên đăng nhập'),
  password: z.string().min(1, 'Vui lòng nhập mật khẩu'),
})

export function registerSchema(minLength: number) {
  return z
    .object({
      username: usernameSchema,
      full_name: z.string().trim().min(1, 'Vui lòng nhập họ tên').max(150, 'Họ tên tối đa 150 ký tự'),
      rank: z.string().trim().max(50, 'Tối đa 50 ký tự'),
      position: z.string().trim().max(100, 'Tối đa 100 ký tự'),
      phone: z
        .string()
        .trim()
        .refine((v) => v === '' || /^[0-9+ .-]{9,20}$/.test(v), 'Số điện thoại không hợp lệ'),
      password: passwordSchema(minLength),
      confirm_password: z.string(),
    })
    .refine((v) => v.password === v.confirm_password, {
      path: ['confirm_password'],
      message: 'Mật khẩu nhập lại không khớp',
    })
}

export function changePasswordSchema(minLength: number) {
  return z
    .object({
      current_password: z.string().min(1, 'Vui lòng nhập mật khẩu hiện tại'),
      new_password: passwordSchema(minLength),
      confirm_password: z.string(),
    })
    .refine((v) => v.new_password === v.confirm_password, {
      path: ['confirm_password'],
      message: 'Mật khẩu nhập lại không khớp',
    })
    .refine((v) => v.new_password !== v.current_password, {
      path: ['new_password'],
      message: 'Mật khẩu mới phải khác mật khẩu hiện tại',
    })
}

export const forgotSchema = z.object({
  username: z.string().trim().min(1, 'Vui lòng nhập tên đăng nhập'),
  note: z.string().trim().max(255, 'Tối đa 255 ký tự'),
})
