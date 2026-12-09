// +----------------------------------------------------------------------
// | Kumo Admin [ 管理系统 ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 大连星韵网络科技有限公司 All rights reserved.
// +----------------------------------------------------------------------
// | Licensed ( https://opensource.org/licenses/MIT )
// +----------------------------------------------------------------------
// | Author: 喜羊羊 <751300685@qq.com>
// +----------------------------------------------------------------------

/**
 * 路由注册核心类
 *
 * 负责动态路由的注册、验证和管理
 * 所有后台动态路由自动添加 ADMIN_BASE_PATH 前缀
 *
 * @module router/core/RouteRegistry
 */

import type { Router, RouteRecordRaw } from 'vue-router'
import type { AppRouteRecord } from '@/types/router'
import { ComponentLoader } from './ComponentLoader'
import { RouteValidator } from './RouteValidator'
import { RouteTransformer } from './RouteTransformer'
import { ADMIN_BASE_PATH } from '@/router/routesAlias'

export class RouteRegistry {
  private router: Router
  private componentLoader: ComponentLoader
  private validator: RouteValidator
  private transformer: RouteTransformer
  private removeRouteFns: (() => void)[] = []
  private registered = false

  constructor(router: Router) {
    this.router = router
    this.componentLoader = new ComponentLoader()
    this.validator = new RouteValidator()
    this.transformer = new RouteTransformer(this.componentLoader)
  }

  /**
   * 注册动态路由
   * 自动为所有路由路径添加 /admin 前缀
   */
  register(menuList: AppRouteRecord[]): void {
    if (this.registered) {
      console.warn('[RouteRegistry] 路由已注册，跳过重复注册')
      return
    }

    // 验证路由配置
    const validationResult = this.validator.validate(menuList)
    if (!validationResult.valid) {
      throw new Error(`路由配置验证失败: ${validationResult.errors.join(', ')}`)
    }

    // 转换并注册路由
    const removeRouteFns: (() => void)[] = []

    menuList.forEach((route) => {
      if (route.name && !this.router.hasRoute(route.name)) {
        const routeConfig = this.transformer.transform(route)
        // 为所有后台路由添加 /admin 前缀
        this.prefixAdminPaths(routeConfig)
        const removeRouteFn = this.router.addRoute(routeConfig as RouteRecordRaw)
        removeRouteFns.push(removeRouteFn)
      }
    })

    this.removeRouteFns = removeRouteFns
    this.registered = true
  }

  /**
   * 递归为路由及其子路由的绝对路径添加 /admin 前缀
   */
  private prefixAdminPaths(route: any): void {
    if (route.path && route.path.startsWith('/') && !route.path.startsWith(ADMIN_BASE_PATH)) {
      route.path = ADMIN_BASE_PATH + route.path
    }
    if (route.redirect && typeof route.redirect === 'string'
        && route.redirect.startsWith('/') && !route.redirect.startsWith(ADMIN_BASE_PATH)) {
      route.redirect = ADMIN_BASE_PATH + route.redirect
    }
    if (route.children) {
      for (const child of route.children) {
        this.prefixAdminPaths(child)
      }
    }
  }

  /**
   * 移除所有动态路由
   */
  unregister(): void {
    this.removeRouteFns.forEach((fn) => fn())
    this.removeRouteFns = []
    this.registered = false
  }

  /**
   * 检查是否已注册
   */
  isRegistered(): boolean {
    return this.registered
  }

  /**
   * 获取移除函数列表（用于 store 管理）
   */
  getRemoveRouteFns(): (() => void)[] {
    return this.removeRouteFns
  }

  /**
   * 标记为已注册（用于错误处理场景，避免重复请求）
   */
  markAsRegistered(): void {
    this.registered = true
  }
}
