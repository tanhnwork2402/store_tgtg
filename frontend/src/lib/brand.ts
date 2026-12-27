import logoUrl from '@/assets/logo.png'

/**
 * Thông tin đơn vị sử dụng, hiển thị trên menu, trang đăng nhập, tiêu đề tab.
 * (Sau này phiếu in / báo cáo sẽ lấy tên đơn vị từ system_settings để admin tự sửa.)
 */
export const BRAND = {
  logoUrl,
  unitName: 'Trại tạm giam số 1',
  parentUnit: 'Công an tỉnh Đồng Tháp',
  appName: 'Hệ thống bán hàng TGTG',
} as const
