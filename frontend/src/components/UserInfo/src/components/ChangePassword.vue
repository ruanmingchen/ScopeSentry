<script setup lang="ts">
import { useI18n } from '@/hooks/web/useI18n'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Dialog } from '@/components/Dialog'
import { Form } from '@/components/Form'
import { useForm } from '@/hooks/web/useForm'
import { reactive, computed } from 'vue'
import { useValidator } from '@/hooks/web/useValidator'
import { FormSchema } from '@/components/Form'
import { useDesign } from '@/hooks/web/useDesign'
import { changePasswordApi } from '@/api/login'
import { useUserStore } from '@/store/modules/user'

const userStore = useUserStore()
const { getPrefixCls } = useDesign()
const prefixCls = getPrefixCls('lock-dialog')
const { required } = useValidator()

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: Boolean
  }
})

const emit = defineEmits(['update:modelValue'])

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => {
    emit('update:modelValue', val)
  }
})

const dialogTitle = ref(t('common.changePassword'))

const rules = reactive({
  newPassword: [required()]
})

const schema: FormSchema[] = reactive([
  {
    label: t('common.newPassword'),
    field: 'newPassword',
    component: 'Input',
    componentProps: {
      type: 'password'
    }
  }
])

const { formRegister, formMethods } = useForm()

const { getFormData, getElFormExpose } = formMethods

export interface changePassword {
  newPassword: string
}
const changePassword = async () => {
  const formExpose = await getElFormExpose()
  formExpose?.validate(async (valid) => {
    if (valid) {
      dialogVisible.value = false
      const formData = await getFormData()
      console.log(formData)
      const changePasswordData: changePassword = {
        newPassword: formData.newPassword
      }
      const res = await changePasswordApi(changePasswordData)
      console.log(res)
      if (res.code == 200) {
        ElMessage.success(res.data.message)
      }
    }
  })
}
const userInfo = userStore.getUserInfo
const username = userInfo!.username
</script>

<template>
  <Dialog
    v-model="dialogVisible"
    width="500px"
    max-height="170px"
    :class="prefixCls"
    :title="dialogTitle"
  >
    <div class="tg-user-overlay__identity">
      <img src="@/assets/imgs/avatar.jpg" alt="" class="tg-user-overlay__avatar" />
      <span class="tg-user-overlay__name"> {{ username }} </span>
    </div>
    <Form :is-col="false" :schema="schema" :rules="rules" @register="formRegister" />
    <template #footer>
      <div class="tg-user-overlay__actions">
        <BaseButton type="primary" @click="changePassword">{{ t('common.submit') }}</BaseButton>
      </div>
    </template>
  </Dialog>
</template>

<style lang="less" scoped>
:global(.v-lock-dialog) {
  border-radius: var(--tg-radius-panel);

  @media (width <= 767px) {
    max-width: calc(100vw - 16px);
  }
}

.tg-user-overlay {
  &__identity {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  &__avatar {
    width: 70px;
    height: 70px;
    border: 1px solid var(--tg-border-default);
    border-radius: 50%;
  }

  &__name {
    margin: var(--tg-space-2) 0;
    font-size: 14px;
    color: var(--tg-text-primary);
  }

  &__actions {
    display: flex;
    justify-content: flex-end;
  }
}
</style>
