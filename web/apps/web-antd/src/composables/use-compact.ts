import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';

/**
 * Điện thoại và máy tính bảng dọc (dưới 1024px, khớp `lg` của Tailwind): khu quản trị đổi sidebar
 * thành thanh điều hướng gọn, bảng đổi thành thẻ, nút chính nằm cố định ở cuối màn hình.
 */
export function useCompact() {
  return useBreakpoints(breakpointsTailwind).smaller('lg');
}
