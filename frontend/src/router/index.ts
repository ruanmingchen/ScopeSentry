import { createRouter, createWebHashHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import type { App } from 'vue'
import { Layout } from '@/utils/routerHelper'
import { useI18n } from '@/hooks/web/useI18n'
import { NO_RESET_WHITE_LIST } from '@/constants'

const { t } = useI18n()

export const constantRouterMap: AppRouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    name: 'Root',
    meta: {
      hidden: true
    }
  },
  {
    path: '/redirect',
    component: Layout,
    name: 'Redirect',
    children: [
      {
        path: '/redirect/:path(.*)',
        name: 'RedirectParent',
        component: () => import('@/views/Redirect/Redirect.vue'),
        meta: {}
      }
    ],
    meta: {
      hidden: true,
      noTagsView: true
    }
  },
  {
    path: '/login',
    component: () => import('@/views/Login/Login.vue'),
    name: 'Login',
    meta: {
      hidden: true,
      title: t('router.login'),
      noTagsView: true
    }
  },
  {
    path: '/403',
    component: () => import('@/views/Error/403.vue'),
    name: 'NoPermission',
    meta: {
      hidden: true,
      title: '403',
      noTagsView: true
    }
  },
  {
    path: '/404',
    component: () => import('@/views/Error/404.vue'),
    name: 'NoFind',
    meta: {
      hidden: true,
      title: '404',
      noTagsView: true
    }
  }
]

export const asyncRouterMap: AppRouteRecordRaw[] = [
  {
    path: '/dashboard',
    component: Layout,
    redirect: '/dashboard/index',
    name: 'Dashboard',
    meta: {},
    children: [
      {
        path: 'index',
        component: () => import('@/views/Dashboard/Analysis.vue'),
        name: 'index',
        meta: {
          title: t('router.dashboard'),
          icon: 'ant-design:dashboard-filled',
          noCache: true
        }
      }
    ]
  },
  {
    path: '/traffic',
    component: Layout,
    redirect: '/traffic/dashboard',
    name: 'Traffic',
    meta: {
      title: t('router.traffic'),
      icon: 'mdi:network-outline'
    },
    children: [
      {
        path: 'dashboard',
        component: () => import('@/views/Traffic/Dashboard.vue'),
        name: 'TrafficDashboard',
        meta: {
          title: t('router.trafficDashboard'),
          icon: 'mdi:view-dashboard-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'source-profiles',
        component: () => import('@/views/Traffic/SourceProfiles.vue'),
        name: 'TrafficSourceProfiles',
        meta: {
          title: t('router.trafficSourceProfiles'),
          icon: 'mdi:account-network-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'statistics',
        component: () => import('@/views/Traffic/Statistics.vue'),
        name: 'TrafficStatistics',
        meta: {
          title: t('router.trafficStatistics'),
          icon: 'mdi:chart-box-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'engine-rules',
        component: () => import('@/views/Traffic/EngineRules.vue'),
        name: 'TrafficEngineRules',
        meta: {
          title: t('router.trafficEngineRules'),
          icon: 'mdi:engine-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'knowledge-base',
        component: () => import('@/views/Traffic/KnowledgeBase.vue'),
        name: 'TrafficKnowledgeBase',
        meta: {
          title: t('router.trafficKnowledgeBase'),
          icon: 'mdi:book-open-page-variant-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'whitelists',
        component: () => import('@/views/Traffic/Whitelists.vue'),
        name: 'TrafficWhitelists',
        meta: {
          title: t('router.trafficWhitelists'),
          icon: 'mdi:shield-check-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'blocks',
        component: () => import('@/views/Traffic/Blocks.vue'),
        name: 'TrafficBlocks',
        meta: {
          title: t('router.trafficBlocks'),
          icon: 'mdi:shield-lock-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'alerts',
        component: () => import('@/views/Traffic/Alerts.vue'),
        name: 'TrafficAlerts',
        meta: {
          title: t('router.trafficAlerts'),
          icon: 'mdi:shield-alert-outline',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      },
      {
        path: 'flows',
        component: () => import('@/views/Traffic/Flows.vue'),
        name: 'TrafficFlows',
        meta: {
          title: t('router.trafficFlows'),
          icon: 'mdi:swap-horizontal-bold',
          noCache: false,
          requiredPermissions: ['traffic:read']
        }
      }
    ]
  },
  {
    path: '/asset-information',
    component: Layout,
    name: 'AssetInformation',
    redirect: '/asset-information/index',
    meta: {},
    children: [
      {
        path: 'index',
        component: () => import('@/views/Asset/Asset.vue'),
        name: 'Asset-Information',
        meta: {
          title: t('router.externalAssetWebRisk'),
          icon: 'carbon:view',
          noCache: true
        }
      }
    ]
  },
  {
    path: '/task-management',
    component: Layout,
    name: 'TaskManagement',
    meta: {
      // 架构改造 P0-F1:任务管理定位为"扫描编排"。
      title: t('router.scanOrchestration'),
      icon: 'bi:list-task'
    },
    children: [
      {
        path: 'ScanTask',
        component: () => import('@/views/Task/Task.vue'),
        name: 'ScanTask',
        meta: {
          title: t('router.scanTask'),
          icon: 'emojione:eye',
          noCache: true
        }
      },
      {
        path: 'ScheduledTask',
        component: () => import('@/views/Task/ScheduledTask.vue'),
        name: 'ScheduledTask',
        meta: {
          title: t('router.scheduledTask'),
          icon: 'mdi:invoice-scheduled-outline',
          noCache: true
        }
      },
      {
        path: 'ScanTemplate',
        component: () => import('@/views/Task/ScanTemplate.vue'),
        name: 'ScanTemplate',
        meta: {
          title: t('router.scanTemplate'),
          icon: 'icon-park:page-template',
          noCache: true
        }
      }
    ]
  },
  {
    // 架构改造 P0-F1:扫描能力配置聚合(POC/指纹/敏感规则/字典/subfinder/rad)。
    // 仅收敛前端信息架构, 各自 API/后端/数据/节点依赖不变。
    path: '/scan-capability',
    component: Layout,
    name: 'ScanCapability',
    redirect: '/scan-capability/poc',
    meta: {
      title: t('router.scanCapability'),
      icon: 'carbon:settings-adjust'
    },
    children: [
      {
        path: 'poc',
        component: () => import('@/views/Poc/Poc.vue'),
        name: 'POC-Management',
        meta: {
          title: t('router.pocManagement'),
          icon: 'ant-design:bug-filled',
          noCache: true
        }
      },
      {
        path: 'fingerprint',
        component: () => import('@/views/Fingerprint/Fingerprint.vue'),
        name: 'Fingerprint-Management',
        meta: {
          title: t('router.fingerprintManagement'),
          icon: 'material-symbols:fingerprint',
          noCache: true
        }
      },
      {
        path: 'sensitive',
        component: () => import('@/views/Sensitive/Sensitive.vue'),
        name: 'Sensitive-information-rules',
        meta: {
          title: t('router.sensitiveInformationRules'),
          icon: 'carbon:deploy-rules',
          noCache: true
        }
      },
      {
        path: 'dictionary',
        component: () => import('@/views/DictionaryManagement/manage.vue'),
        name: 'Dictionary-management',
        meta: {
          title: t('router.dictionaryManagement'),
          icon: 'arcticons:dictionaryformids',
          noCache: true
        }
      },
      {
        path: 'port',
        component: () => import('@/views/DictionaryManagement/PortDictionary.vue'),
        name: 'PortDictionary management',
        meta: {
          title: t('router.portDictionary'),
          icon: 'jam:beatport',
          noCache: true
        }
      },
      {
        path: 'subfinder',
        component: () => import('@/views/Configuration/Subfinder.vue'),
        name: 'subfinder configuration',
        meta: {
          title: t('router.subfinder'),
          icon: 'ri:tools-line',
          noCache: true
        }
      },
      {
        path: 'rad',
        component: () => import('@/views/Configuration/rad.vue'),
        name: 'rad configuration',
        meta: {
          title: t('router.rad'),
          icon: 'game-icons:web-spit',
          noCache: true
        }
      }
    ]
  },
  {
    path: '/plugin-management',
    component: Layout,
    name: 'Plugin Management',
    redirect: '/plugin-management/index',
    meta: {},
    children: [
      {
        path: 'index',
        component: () => import('@/views/Plugins/plugin.vue'),
        name: 'PluginManagement',
        meta: {
          title: t('router.pluginsManager'),
          icon: 'mingcute:plugin-2-fill',
          noCache: true
        }
      }
    ]
  },
  {
    path: '/node-management',
    component: Layout,
    name: 'NodeManagement',
    redirect: '/node-management/index',
    meta: {},
    children: [
      {
        path: 'index',
        component: () => import('@/views/Node/Node.vue'),
        name: 'Node-Management',
        meta: {
          title: t('router.nodeManagement'),
          icon: 'material-symbols:network-node',
          noCache: true
        }
      }
    ]
  },
  {
    path: '/project-management',
    component: Layout,
    name: 'ProjectManagement',
    redirect: '/project-management/index',
    meta: {},
    children: [
      {
        path: 'index',
        component: () => import('@/views/Project/Project.vue'),
        name: 'Project-Management',
        meta: {
          title: t('router.projectManagement'),
          icon: 'eos-icons:project-outlined',
          noCache: true
        }
      },
      {
        path: 'project-detail',
        component: () => import('@/views/Project/detail/ProjectDetail.vue'),
        name: 'ProjectDetail',
        meta: {
          title: t('asset.assetDetail'),
          noTagsView: true,
          noCache: true,
          hidden: true,
          canTo: true,
          activeMenu: '/project-management'
        }
      }
    ]
  },
  {
    // 架构改造 P0-F3:配置中心定位为"系统", About(关于/版本)并入。
    path: '/configuration',
    component: Layout,
    name: 'configuration',
    meta: {
      title: t('router.systemCenter'),
      icon: 'tdesign:system-setting'
    },
    children: [
      {
        path: 'system',
        component: () => import('@/views/Configuration/system.vue'),
        name: 'system configuration',
        meta: {
          title: t('router.system'),
          icon: 'uil:setting',
          noCache: true
        }
      },
      {
        path: 'apikey',
        component: () => import('@/views/Configuration/ApiKey.vue'),
        name: 'apikey management',
        meta: {
          title: t('router.apiKeyManagement'),
          icon: 'mdi:key-variant',
          noCache: true
        }
      },
      {
        path: 'about',
        component: () => import('@/views/about.vue'),
        name: 'About ScopeSentry',
        meta: {
          title: t('router.about'),
          icon: 'mdi:information-outline',
          noCache: true
        }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  strict: true,
  routes: constantRouterMap as RouteRecordRaw[],
  scrollBehavior: () => ({ left: 0, top: 0 })
})

export const resetRouter = (): void => {
  router.getRoutes().forEach((route) => {
    const { name } = route
    if (name && !NO_RESET_WHITE_LIST.includes(name as string)) {
      router.hasRoute(name) && router.removeRoute(name)
    }
  })
}

export const setupRouter = (app: App<Element>) => {
  app.use(router)
}

export default router
