import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AxiosError, AxiosResponse } from 'axios'

const mocks = vi.hoisted(() => ({
  error: vi.fn(),
  logout: vi.fn(),
  success: vi.fn()
}))

vi.mock('element-plus', () => ({
  ElMessage: {
    error: mocks.error,
    success: mocks.success
  }
}))

vi.mock('@/store/modules/user', () => ({
  useUserStoreWithOut: () => ({
    getToken: 'Bearer test-token',
    getTokenKey: 'Authorization',
    logout: mocks.logout
  })
}))

import request from './index'
import service, { handleResponseError } from './service'
import { defaultResponseInterceptors } from './config'

const successResponse = (feedback: RequestFeedback): AxiosResponse =>
  ({
    config: { feedback },
    data: { code: 200, data: { available: true }, message: 'loaded' },
    headers: { 'content-type': 'application/json' },
    status: 200,
    statusText: 'OK'
  }) as unknown as AxiosResponse

const responseError = (status: number, feedback: RequestFeedback): AxiosError =>
  ({
    config: { feedback },
    message: 'Request failed',
    response: {
      data: { data: '', message: 'unavailable' },
      status
    }
  }) as unknown as AxiosError

describe('traffic request feedback', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    mocks.error.mockReset()
    mocks.logout.mockReset()
    mocks.success.mockReset()
  })

  it('passes PATCH method, data and feedback to the axios service', async () => {
    const data = { reason: 'manual review' }
    const requestSpy = vi
      .spyOn(service, 'request')
      .mockResolvedValue({ code: 200, data: {}, message: '' })

    await request.patch({ url: '/api/traffic/blocks/1/unblock', data, feedback: 'silent' })

    expect(requestSpy).toHaveBeenCalledWith(
      expect.objectContaining({
        data,
        feedback: 'silent',
        method: 'patch',
        url: '/api/traffic/blocks/1/unblock'
      })
    )
  })

  it('suppresses success feedback for silent reads', () => {
    const response = successResponse('silent')

    expect(defaultResponseInterceptors(response)).toEqual(response.data)
    expect(mocks.success).not.toHaveBeenCalled()
  })

  it('suppresses error feedback for a silent 503 response', async () => {
    const error = responseError(503, 'silent')

    await expect(handleResponseError(error)).rejects.toBe(error)
    expect(mocks.error).not.toHaveBeenCalled()
    expect(mocks.logout).not.toHaveBeenCalled()
  })

  it('logs out for a silent 401 response', async () => {
    const error = responseError(401, 'silent')

    await expect(handleResponseError(error)).rejects.toBe(error)
    expect(mocks.error).not.toHaveBeenCalled()
    expect(mocks.logout).toHaveBeenCalledOnce()
  })

  it('preserves default success and error feedback', async () => {
    defaultResponseInterceptors(successResponse('default'))
    const error = responseError(503, 'default')
    await expect(handleResponseError(error)).rejects.toBe(error)

    expect(mocks.success).toHaveBeenCalledWith('loaded')
    expect(mocks.error).toHaveBeenCalledWith('unavailable')
  })
})
