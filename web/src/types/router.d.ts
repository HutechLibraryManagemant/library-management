import 'vue-router'
import type { Component } from 'vue'
import type { Permission } from './auth'

declare module 'vue-router' {
  interface RouteMeta {
    /** Mã quyền cần có; route con kế thừa yêu cầu của route cha */
    permission?: Permission
    requiresAuth?: boolean
    /** Tiêu đề trang, cũng là nhãn trên sidebar quản trị */
    title?: string
    icon?: Component
    /** Sprint làm màn hình này (trang giữ chỗ hiển thị) */
    sprint?: number
  }
}
