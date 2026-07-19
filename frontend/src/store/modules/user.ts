import { defineStore } from 'pinia'
import { store } from '../index'
import { UserLoginType, UserType } from '@/api/login/types'
import { ElMessageBox } from 'element-plus'
import { useI18n } from '@/hooks/web/useI18n'
import { useTagsViewStore } from './tagsView'
import router from '@/router'
import { trafficPermissionsByRole } from '@/constants/trafficPermissions'
import { decodeJwtRole } from '@/utils/jwt'

interface UserState {
  userInfo?: UserType
  tokenKey: string
  token: string
  roleRouters?: string[] | AppCustomRouteRecordRaw[]
  permissions: string[]
  rememberMe: boolean
  loginInfo?: UserLoginType
}

export const useUserStore = defineStore('user', {
  state: (): UserState => {
    return {
      userInfo: undefined,
      tokenKey: 'Authorization',
      token: '',
      roleRouters: undefined,
      permissions: [],
      // 记住我
      rememberMe: true,
      loginInfo: undefined
    }
  },
  getters: {
    getTokenKey(): string {
      return this.tokenKey
    },
    getToken(): string {
      return this.token
    },
    getUserInfo(): UserType | undefined {
      return this.userInfo
    },
    getRoleRouters(): string[] | AppCustomRouteRecordRaw[] | undefined {
      return this.roleRouters
    },
    getPermissions(): string[] {
      if (this.permissions.length > 0) {
        return this.permissions
      }
      const role = this.userInfo?.role || decodeJwtRole(this.token)
      return [...(trafficPermissionsByRole[role] ?? [])]
    },
    getRememberMe(): boolean {
      return this.rememberMe
    },
    getLoginInfo(): UserLoginType | undefined {
      return this.loginInfo
    }
  },
  actions: {
    setTokenKey(tokenKey: string) {
      this.tokenKey = tokenKey
    },
    setToken(token: string) {
      const normalizedToken = token.trim()
      this.token = normalizedToken
        ? /^Bearer\s+/i.test(normalizedToken)
          ? normalizedToken
          : `Bearer ${normalizedToken}`
        : ''
    },
    setSession(token: string, username: string) {
      const role = decodeJwtRole(token)
      this.setToken(token)
      this.setUserInfo({ username, password: '', role, roleId: '' })
      this.permissions = [...(trafficPermissionsByRole[role] ?? [])]
    },
    setUserInfo(userInfo?: UserType) {
      this.userInfo = userInfo
    },
    setUsername(name: string) {
      this.userInfo = this.userInfo ?? { username: '', password: '', role: '', roleId: '' }
      this.userInfo.username = name
    },
    setRoleRouters(roleRouters: string[] | AppCustomRouteRecordRaw[]) {
      this.roleRouters = roleRouters
    },
    logoutConfirm() {
      const { t } = useI18n()
      ElMessageBox.confirm(t('common.loginOutMessage'), t('common.reminder'), {
        confirmButtonText: t('common.ok'),
        cancelButtonText: t('common.cancel'),
        type: 'warning'
      })
        .then(async () => {
          this.reset()
        })
        .catch(() => {})
    },
    reset() {
      const tagsViewStore = useTagsViewStore()
      tagsViewStore.delAllViews()
      this.setToken('')
      this.setUserInfo(undefined)
      this.setRoleRouters([])
      this.permissions = []
      router.replace('/login')
    },
    logout() {
      this.reset()
    },
    setRememberMe(rememberMe: boolean) {
      this.rememberMe = rememberMe
    },
    setLoginInfo(loginInfo: UserLoginType | undefined) {
      this.loginInfo = loginInfo
    }
  },
  persist: true
})

export const useUserStoreWithOut = () => {
  return useUserStore(store)
}
