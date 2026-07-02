// Permission utilities with purpose explanation

const permissionDescriptions: Record<string, { title: string; purpose: string }> = {
  'scope.userLocation': {
    title: '地理位置权限',
    purpose: '用于获取当前位置的天气信息，为日常锦囊提供更精准的建议'
  },
  'scope.camera': {
    title: '相机权限',
    purpose: '用于拍摄头像照片或扫描二维码'
  },
  'scope.album': {
    title: '相册权限',
    purpose: '用于选择照片作为头像或分享海报保存'
  },
  'scope.writePhotosAlbum': {
    title: '保存到相册权限',
    purpose: '用于保存生成的分享海报到相册'
  },
  'scope.userInfo': {
    title: '用户信息权限',
    purpose: '用于获取微信昵称和头像，快速完成注册'
  }
}

/**
 * Request permission with purpose explanation modal
 */
export function requestPermission(scope: string): Promise<boolean> {
  return new Promise((resolve) => {
    const desc = permissionDescriptions[scope]
    if (!desc) {
      // Unknown permission, request directly
      doRequest(scope, resolve)
      return
    }

    // Show purpose explanation
    uni.showModal({
      title: `申请${desc.title}`,
      content: desc.purpose,
      confirmText: '同意授权',
      cancelText: '拒绝',
      success: (res) => {
        if (res.confirm) {
          doRequest(scope, resolve)
        } else {
          resolve(false)
        }
      },
      fail: () => resolve(false)
    })
  })
}

function doRequest(scope: string, resolve: (value: boolean) => void) {
  uni.authorize({
    scope,
    success: () => resolve(true),
    fail: () => {
      // Auth failed, guide to settings
      uni.showModal({
        title: '授权失败',
        content: '您可以在设置页面重新开启权限',
        confirmText: '去设置',
        cancelText: '取消',
        success: (res) => {
          if (res.confirm) {
            uni.openSetting()
          }
          resolve(false)
        }
      })
    }
  })
}

/**
 * Check if permission is already granted
 */
export function checkPermission(scope: string): Promise<boolean> {
  return new Promise((resolve) => {
    uni.getSetting({
      success: (res) => {
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        const authSetting = res.authSetting as any
        resolve(authSetting[scope] === true)
      },
      fail: () => resolve(false)
    })
  })
}

/**
 * Batch request multiple permissions
 */
export async function requestPermissions(scopes: string[]): Promise<Record<string, boolean>> {
  const results: Record<string, boolean> = {}
  for (const scope of scopes) {
    results[scope] = await requestPermission(scope)
  }
  return results
}
