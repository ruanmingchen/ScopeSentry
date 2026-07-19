<script setup lang="ts">
import { useI18n } from '@/hooks/web/useI18n'
import { ref } from 'vue'
import { Dialog } from '@/components/Dialog'
import { Form } from '@/components/Form'
import { useForm } from '@/hooks/web/useForm'
import { reactive, computed } from 'vue'
import { useValidator } from '@/hooks/web/useValidator'
import { FormSchema } from '@/components/Form'
import { useDesign } from '@/hooks/web/useDesign'
import { useLockStore } from '@/store/modules/lock'

const { getPrefixCls } = useDesign()
const prefixCls = getPrefixCls('lock-dialog')

const { required } = useValidator()

const { t } = useI18n()

const lockStore = useLockStore()

const props = defineProps({
  modelValue: {
    type: Boolean
  }
})

const emit = defineEmits(['update:modelValue'])

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => {
    console.log('set: ', val)
    emit('update:modelValue', val)
  }
})

const dialogTitle = ref(t('lock.lockScreen'))

const rules = reactive({
  password: [required()]
})

const schema: FormSchema[] = reactive([
  {
    label: t('lock.lockPassword'),
    field: 'password',
    component: 'Input',
    componentProps: {
      type: 'password',
      showPassword: true
    }
  }
])

const { formRegister, formMethods } = useForm()

const { getFormData, getElFormExpose } = formMethods

const handleLock = async () => {
  const formExpose = await getElFormExpose()
  formExpose?.validate(async (valid) => {
    if (valid) {
      dialogVisible.value = false
      const formData = await getFormData()
      lockStore.setLockInfo({
        isLock: true,
        ...formData
      })
    }
  })
}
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
      <span class="tg-user-overlay__name">Admin</span>
    </div>
    <Form :is-col="false" :schema="schema" :rules="rules" @register="formRegister" />
    <template #footer>
      <div class="tg-user-overlay__actions">
        <BaseButton type="primary" @click="handleLock">{{ t('lock.lock') }}</BaseButton>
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
