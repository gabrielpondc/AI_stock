<script setup>
import {
  EventsEmit,
  EventsOff,
  EventsOn,
  Quit,
  WindowFullscreen,
  WindowHide,
  WindowUnfullscreen,
  WindowSetTitle
} from '../wailsjs/runtime'
import {h, watch, computed, onBeforeMount, onBeforeUnmount, onMounted, ref} from "vue";
import {RouterLink, useRouter} from 'vue-router'
import {createDiscreteApi,darkTheme,lightTheme , NIcon, NText,NButton,dateZhCN,zhCN} from 'naive-ui'
import {
  AlarmOutline,
  AnalyticsOutline,
  BarChartSharp, Bonfire, BonfireOutline, EaselSharp,
  ExpandOutline, Flag,
  Flame, FlameSharp, InformationOutline,
  LogoGithub,
  NewspaperOutline,
  NewspaperSharp, Notifications,
  PowerOutline, Pulse,
  ReorderTwoOutline,
  SettingsOutline, Skull, SkullOutline, SkullSharp,
  SparklesOutline,
  StarOutline,
  Wallet, WarningOutline,
} from '@vicons/ionicons5'
import {AnalyzeSentiment, GetConfig, GetGroupList, GetVersionInfo, SyncHolidays} from "../wailsjs/go/main/App";
import HolidayCalendar from 'holiday-calendar';
const calendar = new HolidayCalendar();

import {Dragon, Fire, FirefoxBrowser, Gripfire, Robot} from "@vicons/fa";
import {ReportSearch} from "@vicons/tabler";
import {LocalFireDepartmentRound} from "@vicons/material";
import {BoxSearch20Regular, CommentNote20Filled} from "@vicons/fluent";
import {FireFilled, FireOutlined, NotificationFilled, StockOutlined} from "@vicons/antd";
import {
  cleanupColorSchemeListener,
  initColorSchemeListener,
  prefersDark
} from "./composables/colorScheme";




const router = useRouter()
const loading = ref(true)
const loadingMsg = ref("加载数据中...")
const enableNews = ref(false)
const contentStyle = ref("")
const enableFund = ref(false)
const enableAgent = ref(false)
const themeMode = ref('auto')
const currentTheme = computed(() => {
  if (themeMode.value === 'night') {
    return darkTheme
  }
  if (themeMode.value === 'day') {
    return lightTheme
  }
  return prefersDark.value ? darkTheme : lightTheme
})
const isDarkMode = computed(() =>
  themeMode.value === 'night' || (themeMode.value === 'auto' && prefersDark.value)
)

const setGlobalDarkClass = () => {
  if (typeof document === 'undefined') {
    return
  }
  const appElement = document.getElementById('app')
  if (!appElement) {
    return
  }
  if (isDarkMode.value) {
    appElement.classList.add('app-dark-mode')
    document.body.classList.add('app-dark-mode')
    appElement.style.backgroundColor = '#0f172a'
    appElement.style.color = '#f5f7ff'
  } else {
    appElement.classList.remove('app-dark-mode')
    document.body.classList.remove('app-dark-mode')
    appElement.style.removeProperty('background-color')
    appElement.style.removeProperty('color')
  }
}
watch(isDarkMode, () => {
  setGlobalDarkClass()
}, {immediate: true})
const content = ref('Design by gujiakai')
const isFullscreen = ref(false)
const activeKey = ref('stock')
const containerRef = ref({})
const realtimeProfit = ref(0)
const telegraph = ref([])
const groupList = ref([])
const officialStatement= ref("")
const isWebMode = ref(false)
const menuOptions = ref([
  {
    label: () =>
        h(
            RouterLink,
            {
              to: {
                name: 'stock',
                query: {
                  groupName: '全部',
                  groupId: 0,
                },
                params: {},
              },
              onClick: () => {
                activeKey.value = 'stock'
              },
            },
            {default: () => '股票自选',}
        ),
    key: 'stock',
    icon: renderIcon(StarOutline),
    children: [
      {
        label: () =>
            h(
                'a',
                {
                  href: '#',
                  type: 'info',
                  onClick: () => {
                    activeKey.value = 'stock'
                    //console.log("push",item)
                    router.push({
                      name: 'stock',
                      query: {
                        groupName: '全部',
                        groupId: 0,
                      },
                    })
                    EventsEmit("changeTab", {ID: 0, name: '全部'})
                  },
                  to: {
                    name: 'stock',
                    query: {
                      groupName: '全部',
                      groupId: 0,
                    },
                  }
                },
                {default: () => '全部',}
            ),
        key: 0,
      }
    ],
  },
  {
    label: () =>
        h(
            RouterLink,
            {
              href: '#',
              to: {
                name: 'market',
                params: {}
              },
              onClick: () => {
                activeKey.value = 'market'
                EventsEmit("changeMarketTab", {ID: 0, name: '市场快讯'})
              },
            },
            {default: () => '市场行情'}
        ),
    key: 'market',
    icon: renderIcon(NewspaperOutline),
    children: [
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "市场快讯",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '市场快讯'})
                  },
                },
                {default: () => '市场快讯',}
            ),
        key: 'market1',
        icon: renderIcon(NewspaperSharp),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "全球股指",
                    },
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '全球股指'})
                  },
                },
                {default: () => '全球股指',}
            ),
        key: 'market2',
        icon: renderIcon(BarChartSharp),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "重大指数",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '重大指数'})
                  },
                },
                {default: () => '重大指数',}
            ),
        key: 'market3',
        icon: renderIcon(AnalyticsOutline),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "行业排名",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '行业排名'})
                  },
                },
                {default: () => '行业排名',}
            ),
        key: 'market4',
        icon: renderIcon(Flag),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "个股资金流向",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '个股资金流向'})
                  },
                },
                {default: () => '个股资金流向',}
            ),
        key: 'market5',
        icon: renderIcon(Pulse),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "龙虎榜",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '龙虎榜'})
                  },
                },
                {default: () => '龙虎榜',}
            ),
        key: 'market6',
        icon: renderIcon(Dragon),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "个股研报",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '个股研报'})
                  },
                },
                {default: () => '个股研报',}
            ),
        key: 'market7',
        icon: renderIcon(StockOutlined),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "公司公告",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '公司公告'})
                  },
                },
                {default: () => '公司公告',}
            ),
        key: 'market8',
        icon: renderIcon(NotificationFilled),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "行业研究",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '行业研究'})
                  },
                },
                {default: () => '行业研究',}
            ),
        key: 'market9',
        icon: renderIcon(ReportSearch),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "当前热门",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '当前热门'})
                  },
                },
                {default: () => '当前热门',}
            ),
        key: 'market10',
        icon: renderIcon(Gripfire),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "指标选股",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '指标选股'})
                  },
                },
                {default: () => '指标选股',}
            ),
        key: 'market11',
        icon: renderIcon(BoxSearch20Regular),
      },
      {
        label: () =>
            h(
                RouterLink,
                {
                  href: '#',
                  to: {
                    name: 'market',
                    query: {
                      name: "名站优选",
                    }
                  },
                  onClick: () => {
                    activeKey.value = 'market'
                    EventsEmit("changeMarketTab", {ID: 0, name: '名站优选'})
                  },
                },
                {default: () => '名站优选',}
            ),
        key: 'market12',
        icon: renderIcon(FirefoxBrowser),
      },
    ]
  },
  {
    label: () =>
        h(
            RouterLink,
            {
              to: {
                name: 'fund',
                query: {
                  name: '基金自选',
                },
              },
              onClick: () => {
                activeKey.value = 'fund'
              },
            },
            {default: () => '基金自选',}
        ),
    show: enableFund.value,
    key: 'fund',
    icon: renderIcon(SparklesOutline),
    children: [
      {
        label: () => h(NText, {type: realtimeProfit.value > 0 ? 'error' : 'success'}, {default: () => '功能完善中！'}),
        key: 'realtimeProfit',
        show: realtimeProfit.value,
        icon: renderIcon(AlarmOutline),
      },
    ]
  },
  {
    label: () =>
        h(
            RouterLink,
            {
              to: {
                name: 'agent',
                query: {
                  name:"Ai智能体",
                },
                onClick: () => {
                  activeKey.value = 'agent'
                },
              }
            },
            {default: () => 'Ai智能体'}
        ),
    key: 'agent',
    show:enableAgent.value,
    icon: renderIcon(Robot),
  },
  {
    label: () =>
        h(
            RouterLink,
            {
              to: {
                name: 'settings',
                query: {
                  name:"设置",
                },
                onClick: () => {
                  activeKey.value = 'settings'
                },
              }
            },
            {default: () => '设置'}
        ),
    key: 'settings',
    icon: renderIcon(SettingsOutline),
  },
  {
    label: () => h("a", {
      href: '#',
      onClick: toggleFullscreen,
      title: '全屏 Ctrl+F 退出全屏 Esc',
    }, {default: () => isFullscreen.value ? '取消全屏' : '全屏'}),
    key: 'full',
    icon: renderIcon(ExpandOutline),
  },
  {
    label: () => h("a", {
      href: '#',
      onClick: WindowHide,
      title: '隐藏到托盘区 Ctrl+Z',
    }, {default: () => '隐藏到托盘区'}),
    key: 'hide',
    icon: renderIcon(ReorderTwoOutline),
    show: true,
  },
  // {
  //   label: ()=> h("a", {
  //     href: 'javascript:void(0)',
  //     style: 'cursor: move;',
  //     onClick: toggleStartMoveWindow,
  //   }, { default: () => '移动' }),
  //   key: 'move',
  //   icon: renderIcon(MoveOutline),
  // },
  {
    label: () => h("a", {
      href: '#',
      onClick: Quit,
    }, {default: () => '退出程序'}),
    key: 'exit',
    icon: renderIcon(PowerOutline),
    show: true,
  },
])

function updateHideExitVisibility(visible) {
  menuOptions.value.forEach(item => {
    if (item.key === 'hide' || item.key === 'exit') {
      item.show = visible
    }
  })
}

function detectWebMode() {
  if (window.runtime?.Environment) {
    window.runtime.Environment().then((env) => {
      isWebMode.value = env && env.runtime === 'web'
    }).catch(() => {
      isWebMode.value = window.location.protocol.startsWith('http')
    })
  } else {
    isWebMode.value = window.location.protocol.startsWith('http')
  }
}

watch(isWebMode, (value) => {
  updateHideExitVisibility(!value)
})
updateHideExitVisibility(!isWebMode.value)

function renderIcon(icon) {
  return () => h(NIcon, null, {default: () => h(icon)})
}

function toggleFullscreen(e) {
  activeKey.value = 'full'
  //console.log(e)
  if (isFullscreen.value) {
    WindowUnfullscreen()
    //e.target.innerHTML = '全屏'
  } else {
    WindowFullscreen()
    // e.target.innerHTML = '取消全屏'
  }
  isFullscreen.value = !isFullscreen.value
}

// const drag = ref(false)
// const lastPos= ref({x:0,y:0})
// function toggleStartMoveWindow(e) {
//   drag.value=!drag.value
//   lastPos.value={x:e.clientX,y:e.clientY}
// }
// function dragstart(e) {
//   if (drag.value) {
//     let x=e.clientX-lastPos.value.x
//     let y=e.clientY-lastPos.value.y
//     WindowGetPosition().then((pos) => {
//       WindowSetPosition(pos.x+x,pos.y+y)
//     })
//   }
// }
// window.addEventListener('mousemove', dragstart)

EventsOn("realtime_profit", (data) => {
  realtimeProfit.value = data
})
EventsOn("telegraph", (data) => {
  telegraph.value = data
})

EventsOn("loadingMsg", (data) => {
  if(data==="done"){
    loadingMsg.value = "加载完成..."
    EventsEmit("loadingDone", "app")
    loading.value  = false
  }else{
    loading.value  = true
    loadingMsg.value = data
  }
})

EventsOn("updateSettings", (data) => {
  themeMode.value = data?.themeMode || 'auto'
})

onBeforeUnmount(() => {
  EventsOff("realtime_profit")
  EventsOff("loadingMsg")
  EventsOff("telegraph")
  EventsOff("newsPush")
  EventsOff("updateSettings")
  cleanupColorSchemeListener()
})

window.onerror = function (msg, source, lineno, colno, error) {
  // 将错误信息发送给后端
  EventsEmit("frontendError", {
    page: "App.vue",
    message: msg,
    source: source,
    lineno: lineno,
    colno: colno,
    error: error ? error.stack : null,
  });
  return true;
};

onBeforeMount(() => {
  detectWebMode()
  initColorSchemeListener()
  GetVersionInfo().then(result => {
    if(result.officialStatement){
      content.value = result.officialStatement+"\n\n"+content.value
      officialStatement.value = result.officialStatement
    }
  })

  GetGroupList().then(result => {
    groupList.value = result || []
    menuOptions.value.map((item) => {
      //console.log(item)
      if (item.key === 'stock') {
        if (Array.isArray(groupList.value)) {
          item.children.push(...groupList.value.map(item => {
            return {
              label: () =>
                  h(
                      'a',
                      {
                        href: '#',
                        type: 'info',
                        onClick: () => {
                          //console.log("push",item)
                          router.push({
                            name: 'stock',
                            query: {
                              groupName: item.name,
                              groupId: item.ID,
                            },
                          })
                          setTimeout(() => {
                            EventsEmit("changeTab", item)
                          }, 100)
                        },
                        to: {
                          name: 'stock',
                          query: {
                            groupName: item.name,
                            groupId: item.ID,
                          },
                        },
                      },
                      {default: () => item.name,}
                  ),
              key: item.ID,
            }
          }))
        }
      }
    })
  })


  GetConfig().then((res) => {
    //console.log(res)
    enableFund.value = res.enableFund
    enableAgent.value = res.enableAgent

    menuOptions.value.filter((item) => {
      if (item.key === 'fund') {
        item.show = res.enableFund
      }
      if (item.key === 'agent') {
        item.show = res.enableAgent
      }
    })

    themeMode.value = res.themeMode || 'auto'
  })
})

const syncHolidays = async () => {
  try {
    const years = [new Date().getFullYear(), new Date().getFullYear() + 1];
    let allHolidays = [];
    for (const year of years) {
      try {
        const dates = await calendar.getDates('CN', year);
        if (dates) {
          allHolidays = allHolidays.concat(dates);
        }
      } catch (e) {
        console.warn(`获取${year}年节假日失败:`, e);
      }
    }
    if (allHolidays.length > 0) {
      await SyncHolidays(allHolidays);
    }
  } catch (error) {
    console.error('同步节假日失败:', error);
  }
};

onMounted(() => {
  syncHolidays()

  WindowSetTitle("go-stock：AI赋能股票分析✨ "+officialStatement.value+" 顾家楷设计开发")
  contentStyle.value = "max-height: calc(92vh);overflow: hidden"
  GetConfig().then((res) => {
    if (res.enableNews) {
      enableNews.value = true
    }
    enableFund.value = res.enableFund
    enableAgent.value = res.enableAgent
    const {notification } =createDiscreteApi(["notification"], {
      configProviderProps: {
        theme: currentTheme.value,
        max: 3,
      },
    })
    EventsOn("newsPush", (data) => {
      //console.log(data)
      if(data.isRed){
        notification.create({
          //type:"error",
         // avatar: () => h(NIcon,{component:Notifications,color:"red"}),
          title: data.time,
          content: () => h('div',{type:"error",style:{
              "text-align":"left",
              "font-size":"14px",
              "color":"#f67979"
            }}, { default: () => data.content }),
          meta: () => h(NText,{type:"warning"}, { default: () => data.source}),
          duration:1000*40,
        })
      }else{
         notification.create({
          //type:"info",
          //avatar: () => h(NIcon,{component:Notifications}),
          title: data.time,
          content: () => h('div',{type:"info",style:{
            "text-align":"left",
              "font-size":"14px",
              "color": data.source==="go-stock"?"#F98C24":"#549EC8"
            }}, { default: () => data.content }),
          meta: () => h(NText,{type:"warning"}, { default: () => data.source}),
          duration:1000*30 ,
        })
      }
    })
  })
})
</script>
<template>
  <n-config-provider ref="containerRef" :theme="currentTheme" :locale="zhCN" :date-locale="dateZhCN">
    <n-message-provider>
      <n-notification-provider>
        <n-modal-provider>
          <n-dialog-provider>
            <n-watermark
                :content="''"
                cross
                selectable
                :font-size="16"
                :line-height="16"
                :width="500"
                :height="400"
                :x-offset="50"
                :y-offset="150"
                :rotate="-15"
            >
            <n-flex class="app-root-flex">
                <n-grid x-gap="12" :cols="1">
                  <n-gi>
                    <n-spin :show="loading">
                      <template #description>
                        {{ loadingMsg }}
                      </template>
                      <n-marquee :speed="100" style="position: relative;top:0;z-index: 19;width: 100%"
                                 v-if="(telegraph.length>0)&&(enableNews)">
                        <n-tag type="warning" v-for="item in telegraph" style="margin-right: 10px">
                          {{ item }}
                        </n-tag>
                      </n-marquee>
                      <n-scrollbar :style="contentStyle" class="app-scrollbar">
                        <n-skeleton v-if="loading" height="calc(100vh)" />
                        <RouterView/>
                      </n-scrollbar>
                    </n-spin>
                  </n-gi>
                  <n-gi style="position: fixed;bottom:0;z-index: 9;width: 100%;">
                    <n-card size="small" class="app-menu-card" style="--wails-draggable:no-drag">
                      <div class="app-menu-card-inner">
                        <div class="app-menu-card-menu">
                          <n-menu style="font-size: 18px;"
                                  v-model:value="activeKey"
                                  mode="horizontal"
                                  :options="menuOptions"
                                  class="app-menu"
                                  responsive
                          />
                        </div>
                        <div id="app-menu-card-toolbar" class="app-menu-card-toolbar"></div>
                      </div>
                    </n-card>
                  </n-gi>
                </n-grid>
              </n-flex>
            </n-watermark>
          </n-dialog-provider>
        </n-modal-provider>
      </n-notification-provider>
    </n-message-provider>
  </n-config-provider>
</template>
<style scoped>
  .app-root-flex {
    min-height: 100vh;
    flex-direction: column;
    width: 100%;
    padding-bottom: 120px;
  }

  .app-scrollbar {
    min-height: calc(100vh - 220px);
    padding-bottom: 140px;
    padding-inline: 0.8rem;
  }

  .app-menu-card {
    border-radius: 16px 16px 0 0;
    box-shadow: 0 0 24px rgba(0, 0, 0, 0.18);
    padding: 0.6rem 1.2rem;
    margin: 0 auto;
    max-width: 1100px;
  }

  .app-menu-card-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    flex-wrap: wrap;
  }

  .app-menu-card-menu {
    flex: 1 1 0;
    min-width: 220px;
  }

  .app-menu-card-toolbar {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .app-menu-card-toolbar:empty {
    display: none;
  }

  .app-menu :deep(.n-menu) {
    display: flex;
    justify-content: space-between;
    flex-wrap: wrap;
  }

  .app-menu :deep(.n-base-menu) {
    gap: 0.4rem;
  }

  .app-menu :deep(.n-menu-item) {
    flex: 1 0 70px;
    min-width: 70px;
    text-align: center;
  }

  @media (max-width: 768px) {
    .app-root-flex {
      padding-bottom: 160px;
    }

    .app-scrollbar {
      min-height: calc(100vh - 240px);
      padding-bottom: 160px;
    }

    .app-menu-card {
      padding: 0.4rem 0.6rem;
    }

    .app-menu :deep(.n-menu) {
      justify-content: space-around;
    }

    .app-menu :deep(.n-menu-item) {
      min-width: 60px;
      font-size: 14px;
    }

    .app-menu-card-inner {
      flex-direction: column;
      align-items: stretch;
    }

    .app-menu-card-toolbar {
      width: 100%;
      justify-content: flex-end;
    }
  }

  @media (max-width: 480px) {
    .app-scrollbar {
      min-height: calc(100vh - 260px);
    }

    .app-menu-card {
      border-radius: 0;
      padding: 0.3rem 0.4rem;
    }

    .app-menu :deep(.n-menu) {
      justify-content: center;
    }

    .app-menu-card-toolbar {
      justify-content: center;
    }
  }

  :global(.app-dark-mode .ant-card-head) {
    background-color: #111827;
    border-color: #1f2937;
  }

  :global(.app-dark-mode .ant-card-head-title) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-card-body) {
    background-color: #0f172a;
    color: #f5f7ff;
  }

  :global(.app-dark-mode .settings-card) {
    background-color: #0f172a;
    border-color: #1f2937;
    color: #f5f7ff;
  }

  :global(.app-dark-mode .settings-card .ant-form-item-label > label) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .settings-card .ant-form-item-control) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .settings-card .ant-input) {
    background-color: #0f172a;
    border-color: #1f2937;
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-input) {
    background-color: #0f172a;
    border-color: #1f2937;
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-input::placeholder, .app-dark-mode input::placeholder, .app-dark-mode textarea::placeholder) {
    color: rgba(245, 247, 255, 0.6);
  }

  :global(.app-dark-mode .ant-input:hover, .app-dark-mode input:hover, .app-dark-mode textarea:hover) {
    border-color: #5b5f72;
  }

  :global(.app-dark-mode .ant-modal-content) {
    background-color: #0f172a;
    color: #f5f7ff;
    border-color: #1f2937;
  }

  :global(.app-dark-mode .ant-modal-header) {
    border-color: #1f2937;
    background-color: #111827;
  }

  :global(.app-dark-mode .ant-modal-title) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-modal-body) {
    background-color: #0f172a;
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-modal-content, .app-dark-mode .ant-modal-body) {
    border-color: #1f2937;
  }

  :global(.app-dark-mode .ant-divider-inner-text) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-typography, .app-dark-mode .ant-form-item-control) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .settings-card *) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-modal-content *) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode span) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-tag, .app-dark-mode .ant-tag-processing, .app-dark-mode .ant-tag-borderless) {
    color: #f5f7ff;
    background-color: #1f2937;
    border-color: #374151;
  }

  :global(.app-dark-mode .card-subtitle) {
    color: #cbd5f5 !important;
  }

  :global(.app-dark-mode .ant-form-item-label > label, .app-dark-mode label) {
    color: #f5f7ff;
  }

  :global(.app-dark-mode .ant-btn-default) {
    color: #f5f7ff;
    background-color: #1f2937;
    border-color: #1f2937;
  }

  :global(.app-dark-mode .ant-btn-default:hover) {
    background-color: #374151;
    border-color: #374151;
  }
</style>
