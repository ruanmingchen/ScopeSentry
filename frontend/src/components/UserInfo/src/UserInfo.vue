<script setup lang="ts">
import { ElDropdown, ElDropdownMenu, ElDropdownItem, ElTooltip } from 'element-plus'
import { useI18n } from '@/hooks/web/useI18n'
import { useDesign } from '@/hooks/web/useDesign'
import LockDialog from './components/LockDialog.vue'
import ChangePassword from './components/ChangePassword.vue'
import { ref, computed } from 'vue'
import LockPage from './components/LockPage.vue'
import { useLockStore } from '@/store/modules/lock'
import { useUserStore } from '@/store/modules/user'

const userStore = useUserStore()

const lockStore = useLockStore()

const getIsLock = computed(() => lockStore.getLockInfo?.isLock ?? false)

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('user-info')

const { t } = useI18n()

const loginOut = () => {
  userStore.logoutConfirm()
}

const dialogVisible = ref<boolean>(false)

// 锁定屏幕
const lockScreen = () => {
  dialogVisible.value = true
}
const changePasswordDialogVisible = ref<boolean>(false)
const showChangePassword = () => {
  changePasswordDialogVisible.value = true
}
</script>

<template>
  <ElTooltip :content="userStore.getUserInfo?.username || t('login.username')" placement="bottom">
    <ElDropdown
      class="custom-hover"
      :class="prefixCls"
      trigger="click"
      popper-class="scope-user-menu"
      :aria-label="userStore.getUserInfo?.username || t('login.username')"
    >
      <button
        type="button"
        class="flex items-center"
        :aria-label="userStore.getUserInfo?.username || t('login.username')"
      >
        <img
          src="@/assets/imgs/avatar.jpg"
          :alt="userStore.getUserInfo?.username || t('login.username')"
          class="w-[calc(var(--logo-height)-25px)] rounded-[50%]"
        />
        <span class="<lg:hidden text-14px pl-[5px] text-[var(--top-header-text-color)]">{{
          userStore.getUserInfo?.username
        }}</span>
      </button>
      <template #dropdown>
        <ElDropdownMenu>
          <ElDropdownItem>
            <div @click="showChangePassword">{{ t('common.changePassword') }}</div>
          </ElDropdownItem>
          <ElDropdownItem divided>
            <div @click="lockScreen">{{ t('lock.lockScreen') }}</div>
          </ElDropdownItem>
          <ElDropdownItem>
            <div @click="loginOut">{{ t('common.loginOut') }}</div>
          </ElDropdownItem>
        </ElDropdownMenu>
      </template>
    </ElDropdown>
  </ElTooltip>

  <LockDialog v-if="dialogVisible" v-model="dialogVisible" />
  <ChangePassword v-if="changePasswordDialogVisible" v-model="changePasswordDialogVisible" />
  <teleport to="body">
    <transition name="fade-bottom" mode="out-in">
      <LockPage v-if="getIsLock" />
    </transition>
  </teleport>
</template>

<style scoped lang="less">
.fade-bottom-enter-active,
.fade-bottom-leave-active {
  transition:
    opacity 0.25s,
    transform 0.3s;
}

.fade-bottom-enter-from {
  opacity: 0;
  transform: translateY(-10%);
}

.fade-bottom-leave-to {
  opacity: 0;
  transform: translateY(10%);
}

:global(.scope-user-menu.el-popper) {
  padding: 4px;
  color: var(--tg-text-primary);
  background: var(--tg-surface-raised);
  border: 1px solid var(--tg-border-default);
  border-radius: 8px;
  box-shadow: var(--el-box-shadow-light);
}

:global(.scope-user-menu .el-dropdown-menu) {
  background: transparent;
}

:global(.scope-user-menu .el-dropdown-menu__item) {
  border-radius: 4px;
}
</style>
