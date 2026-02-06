<script setup>
import {computed, defineComponent, h, nextTick, onBeforeMount, onBeforeUnmount, onMounted, reactive, ref, watch} from 'vue'
import * as echarts from 'echarts';
import { Button, Card, Collapse, Modal, AutoComplete, Tabs, TabPane } from 'ant-design-vue';
import { BubbleList, Sender } from 'ant-design-x-vue';
import MarkdownIt from 'markdown-it';
import {
  AddGroup,
  AddStockGroup,
  Follow,
  GetAiConfigs,
  GetAIResponseResult,
  GetConfig,
  GetFollowList,
  GetGroupList,
  GetPromptTemplates,
  GetStockKLine,
  GetStockList,
  GetStockMinutePriceLineData,
  GetStockAiContextData,
  GetVersionInfo,
  Greet,
  InitializeGroupSort,
  NewChatStream,
  OpenURL,
  RemoveGroup,
  RemoveStockGroup,
  SaveAIResponseResult,
  SaveAsMarkdown,
  SaveWordFile,
  SendDingDingMessage,
  SendDingDingMessageByType,
  SetAlarmChangePercent,
  SetCostPriceAndVolume,
  SetStockAICron,
  SetStockSort,
  StockChatWithPrompt,
  ShareAnalysis,
  UnFollow,
  UpdateGroupSort
} from '../../wailsjs/go/main/App'
import {
  NAvatar,
  useMessage,
  useNotification
} from 'naive-ui'
import {
  Environment,
  EventsEmit,
  EventsOff,
  EventsOn,
  WindowFullscreen,
  WindowReload,
  WindowUnfullscreen
} from '../../wailsjs/runtime'
import { Add, ChatboxOutline, CaretDown, CaretUp, Analytics, ChatboxEllipses } from '@vicons/ionicons5'
import {MdEditor, MdPreview} from 'md-editor-v3';
// preview.css相比style.css少了编辑器那部分样式
//import 'md-editor-v3/lib/preview.css';
import 'md-editor-v3/lib/style.css';

import {ExportPDF} from '@vavt/v3-extension';
import '@vavt/v3-extension/lib/asset/ExportPDF.css';
import {asBlob} from 'html-docx-js-typescript';

import vueDanmaku from 'vue3-danmaku'
import {keys, padStart} from "lodash";
import {useRoute, useRouter} from 'vue-router'
import MoneyTrend from "./moneyTrend.vue";
import StockSparkLine from "./stockSparkLine.vue";
import {
  cleanupColorSchemeListener,
  initColorSchemeListener
} from "../composables/colorScheme";

const route = useRoute()
const router = useRouter()

const stockButtonSizeMap = {
  tiny: 'small',
  small: 'small',
  medium: 'middle',
  large: 'large'
}

const stockButtonTypeMap = {
  primary: {type: 'primary'},
  warning: {type: 'default'},
  error: {type: 'primary', danger: true},
  success: {type: 'primary'},
  info: {type: 'default'},
  default: {type: 'default'}
}

const StockButton = defineComponent({
  name: 'StockButton',
  props: {
    type: {type: String, default: 'default'},
    size: {type: String, default: 'middle'},
    secondary: {type: Boolean, default: false},
    ghost: {type: Boolean, default: false},
    block: {type: Boolean, default: false}
  },
  setup(props, {attrs, slots}) {
      return () => {
        const mapping = stockButtonTypeMap[props.type] ?? stockButtonTypeMap.default
        const buttonSize = stockButtonSizeMap[props.size] ?? props.size
        const buttonGhost = props.ghost || mapping.ghost || false
        return h(Button, {
          ...attrs,
          type: mapping.type,
          size: buttonSize,
          danger: mapping.danger ?? false,
        ghost: buttonGhost,
          block: props.block
        }, slots.default && slots.default())
      }
  }
})

const StockCard = defineComponent({
  name: 'StockCard',
  props: {
    title: {type: String, default: ''},
    bordered: {type: Boolean, default: true},
    hoverable: {type: Boolean, default: false}
  },
  setup(props, {attrs, slots}) {
    return () => {
      const headerExtraNodes = slots['header-extra'] ? slots['header-extra']() : undefined
      const sections = []
      if (headerExtraNodes) {
        const normalized =
          Array.isArray(headerExtraNodes) ? headerExtraNodes : [headerExtraNodes]
        sections.push(
          h('div', {class: 'stock-card-header-extra'}, normalized)
        )
      }
      if (slots.default) {
        const body = slots.default()
        if (body) {
          if (Array.isArray(body)) {
            sections.push(...body)
          } else {
            sections.push(body)
          }
        }
      }
      if (slots.action) {
        sections.push(h('div', {class: 'stock-card-action-wrapper'}, slots.action()))
      }
      if (slots.footer) {
        sections.push(h('div', {class: 'stock-card-footer-wrapper'}, slots.footer()))
      }
      return h(Card, {
        ...attrs,
        title: props.title,
        bordered: props.bordered,
        hoverable: props.hoverable
      }, {
        default: () => sections
      })
    }
  }
})

const danmus = ref([])
const ws = ref(null)
const toolbars = [0];

const upColor = '#ec0000';
const upBorderColor = '';
const downColor = '#00da3c';
const downBorderColor = '';
const kLineChartRef = ref(null);
const kLineChartRef2 = ref(null);


const handleProgress = (progress) => {
  //console.log(`Export progress: ${progress.ratio * 100}%`);
};
const enableEditor = ref(false)
const mdPreviewRef = ref(null)
const mdEditorRef = ref(null)
const tipsRef = ref(null)
const message = useMessage()
const notify = useNotification()
const stocks = ref([])
const results = ref({})
const stockList = ref([])
const followList = ref([])
const groupList = ref([])
const options = ref([])
const modalShow = ref(false)
const modalShow2 = ref(false)
const modalShow3 = ref(false)
const modalShow4 = ref(false)
const modalShow5 = ref(false)
const addBTN = ref(true)
const enableTools = ref(false)
const defaultCronValue = '@every 1h'
const cronDropdownOptions = [
  { label: '每分钟 (@every 1m)', key: 'every-minute', command: '@every 1m' },
  { label: '每小时 (@every 1h)', key: 'every-hour', command: '@every 1h' }
]

const formModel = ref({
  name: "",
  code: "",
  costPrice: 0.000,
  volume: 0,
  alarm: 0,
  alarmPrice: 0,
  sort: 999,
  cron: "",
  enableAlarm: true,
})

const promptTemplates = ref([])
const aiConfigs = ref([])
const sysPromptOptions = ref([])
const userPromptOptions = ref([])
const data = reactive({
  modelName: "",
  chatId: "",
  question: "",
  sysPromptId: null,
  aiConfigId: null,
  name: "",
  code: "",
  fenshiURL: "",
  kURL: "",
  resultText: "Please enter your name below 👇",
  fullscreen: false,
  airesult: "",
  openAiEnable: false,
  loading: true,
  enableDanmu: false,
  darkTheme: false,
  changePercent: 0,
  kType: 'day'
})

const aiChatModalVisible = ref(false)
const aiChatContextLoading = ref(false)
const aiChatMessages = ref([])
const aiChatInput = ref('')
const aiChatIsStreamLoad = ref(false)
const aiChatLoading = ref(false)
const aiChatActiveAssistant = ref(null)
const aiChatStreamStarted = ref(false)
const aiChatInitialStreamLoading = computed(() => {
  return aiChatIsStreamLoad.value && !aiChatStreamStarted.value
})
const aiChatRef = ref(null)
const aiChatStockName = ref('')
const aiChatStockCode = ref('')
const aiChatSenderKey = ref(0)
const aiChatAnnouncements = ref([])
const aiChatContext = reactive({
  systemPrompt: "",
  weeklyK: "",
  minuteSummary: ""
})
const aiContextExpanded = ref(false)
const aiChatUserAvatar = 'https://tdesign.gtimg.com/site/avatar.jpg'

const mentionOptions = ref([
  {label: '{{stockName}}', value: '{{stockName}}'},
  {label: '{{stockCode}}', value: '{{stockCode}}'},
  {label: '{{dailyKLine}}', value: '{{dailyKLine}}'},
  {label: '{{weeklyKLine}}', value: '{{weeklyKLine}}'},
  {label: '{{minuteData}}', value: '{{minuteData}}'},
  {label: '{{costPrice}}', value: '{{costPrice}}'},
])
const feishiInterval = ref(null)


const currentGroupId = ref(0)


const theme = computed(() => {
  return data.darkTheme ? 'dark' : 'light'
})

const danmakuColor = computed(() => {
  return data.darkTheme ? 'color:#fff' : 'color:#000'
})

const windowWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1200)
const watchlistColumns = computed(() => {
  if (windowWidth.value <= 640) {
    return 1
  }
  if (windowWidth.value <= 1024) {
    return 2
  }
  return 3
})
let resizeListener = null

const isDarkMode = computed(() => data.darkTheme)

const setAppAppearance = () => {
  if (typeof document === 'undefined') {
    return
  }
  const appElement = document.getElementById('app')
  if (!appElement) {
    return
  }
  if (isDarkMode.value) {
    appElement.style.backgroundColor = '#0f172a'
    appElement.style.color = '#f5f7ff'
  } else {
    appElement.style.removeProperty('background-color')
    appElement.style.removeProperty('color')
  }
}
watch(isDarkMode, () => {
  setAppAppearance()
}, {immediate: true})


watch(aiChatModalVisible, (visible) => {
  if (!visible) {
    aiChatIsStreamLoad.value = false
    aiChatLoading.value = false
    aiChatActiveAssistant.value = null
    aiChatInput.value = ''
  }
})

const icon = ref('https://raw.githubusercontent.com/ArvinLovegood/go-stock/master/build/appicon.png');
const aiChatAssistantAvatar = () => h(NAvatar, { src: icon.value, size: 32, round: true });
const aiChatMarkdown = new MarkdownIt({ breaks: true, linkify: true });
const renderAiChatMarkdown = (text) => aiChatMarkdown.render(text || '');

const aiChatBubbleRoles = computed(() => ({
  assistant: {
    placement: 'start',
    avatar: aiChatAssistantAvatar(),
    style: { maxWidth: '72%' },
  },
  user: {
    placement: 'end',
    avatar: h(NAvatar, { src: aiChatUserAvatar, size: 32, round: true }),
    style: { maxWidth: '72%' },
  },
}))

const aiChatBubbleItems = computed(() => {
  return [...aiChatMessages.value].reverse().map((item, index) => {
    const isAssistant = item.role === 'assistant'
    const content = isAssistant
      ? { text: item.content || '', reasoning: item.reasoning || '' }
      : (item.content || '')
    const key = `${item.role || 'message'}-${item.datetime || index}-${index}`
    const bubbleItem = {
      key,
      role: isAssistant ? 'assistant' : 'user',
      content,
    }
    if (isAssistant && item === aiChatActiveAssistant.value && aiChatInitialStreamLoading.value) {
      bubbleItem.loading = true
    }
    return bubbleItem
  })
})

watch(aiChatBubbleItems, () => {
  nextTick(() => {
    if (!aiChatRef.value || !aiChatRef.value.scrollTo) {
      return
    }
    const items = aiChatBubbleItems.value
    const lastItem = items[items.length - 1]
    if (lastItem) {
      aiChatRef.value.scrollTo({ key: lastItem.key, block: 'nearest' })
    }
  })
})

const sortedResults = computed(() => {
  const sortedKeys = keys(results.value).sort();
  const sortedObject = {};
  sortedKeys.forEach(key => {
    sortedObject[key] = results.value[key];
  });
  return sortedObject
});

const groupResults = computed(() => {
  const group = {}
  if (currentGroupId.value === 0) {
    return sortedResults.value
  } else {
    for (const key in sortedResults.value) {
      if (stocks.value.includes(sortedResults.value[key]['股票代码'])) {
        group[key] = sortedResults.value[key]
      }
    }
    return group
  }
})
// 拖拽相关变量
const dragSourceIndex = ref(null)
const dragTargetIndex = ref(null)

// 拖拽处理函数
function handleTabDragStart(event, name) {
  // "全部"标签（name=0）不应该触发拖拽
  if (name === 0) {
    event.preventDefault();
    return;
  }
  dragSourceIndex.value = name;
  event.dataTransfer.effectAllowed = 'move';
  event.target.classList.add('tab-dragging');
}


function handleTabDragOver(event) {
  event.preventDefault()
  event.dataTransfer.dropEffect = 'move'
}

function handleTabDragEnter(event, name) {
  event.preventDefault();
  // "全部"标签（name=0）不应该作为拖拽目标
  if (name > 0) {
    dragTargetIndex.value = name;
    if (event.target.classList) {
      // 查找最近的标签元素并添加高亮样式
      let tabElement = event.target.closest('.ant-tabs-tab');
      if (tabElement) {
        tabElement.classList.add('tab-drag-over');
      }
    }
  }
}

function handleTabDragLeave(event) {
  // 查找最近的标签元素并移除高亮样式
  let tabElement = event.target.closest('.ant-tabs-tab')
  if (tabElement && tabElement.classList) {
    tabElement.classList.remove('tab-drag-over')
  }
  // 不要重置 dragTargetIndex，因为可能会在元素间快速移动
}

function handleTabDrop(event) {
  event.preventDefault();

  // 移除所有高亮样式
  const tabs = document.querySelectorAll('.ant-tabs-tab');
  tabs.forEach(tab => {
    tab.classList.remove('tab-drag-over');
  });

  if (dragSourceIndex.value !== null && dragTargetIndex.value !== null &&
      dragSourceIndex.value !== dragTargetIndex.value) {

    // 确保索引有效（排除"全部"选项卡）
    if (dragSourceIndex.value > 0 && dragTargetIndex.value > 0) {
      // 查找源分组和目标分组
      const sourceGroup = groupList.value.find(g => g.ID === dragSourceIndex.value);
      const targetGroup = groupList.value.find(g => g.ID === dragTargetIndex.value);

      if (sourceGroup && targetGroup) {
        // 计算新的位置序号（使用目标分组的sort值）
        const newSortPosition = targetGroup.sort;

        // 调用后端API更新组排序
        UpdateGroupSort(sourceGroup.ID, newSortPosition).then(result => {
          if (result) {
            message.success('分组排序更新成功');
            // 重新获取分组列表以更新界面
            GetGroupList().then(result => {
              groupList.value = result;
            });
          } else {
            message.error('分组排序更新失败');
          }
        }).catch(error => {
          message.error('分组排序更新失败: ' + error.message);
        });
      }
    }
  }

  // 重置状态
  dragSourceIndex.value = null;
  dragTargetIndex.value = null;
}

function handleTabDragEnd(event) {
  // 移除所有高亮样式
  const tabs = document.querySelectorAll('.ant-tabs-tab')
  tabs.forEach(tab => {
    tab.classList.remove('tab-drag-over', 'tab-dragging')
  })

  dragSourceIndex.value = null
  dragTargetIndex.value = null
}

onBeforeMount(() => {
  initColorSchemeListener()
  GetGroupList().then(result => {
    groupList.value = result
    // 检查是否存在相同的序号
    const sorts = result.map(item => item.sort);
    const uniqueSorts = new Set(sorts);
    // 如果存在重复的序号，则重新初始化序号
    if (sorts.length !== uniqueSorts.size) {
      // 调用InitializeGroupSort重新初始化序号
      // 然后重新获取分组列表
      fetchGroupList();
    } else {
      // 没有重复序号，继续正常流程
      if (route.query.groupId) {
        message.success("切换分组:" + route.query.groupName)
        currentGroupId.value = Number(route.query.groupId)
      }
    }
  })
  GetStockList("").then(result => {
    stockList.value = result
    options.value = result.map(item => {
      return {
        label: item.name + " - " + item.ts_code,
        value: item.ts_code
      }
    })
  })
  GetConfig().then(result => {
    if (result.openAiEnable) {
      data.openAiEnable = true
    }
    if (result.enableDanmu) {
      data.enableDanmu = true
    }
    if (result.darkTheme) {
      data.darkTheme = true
    }
  })
  GetPromptTemplates("", "").then(res => {
    promptTemplates.value = res

    sysPromptOptions.value = promptTemplates.value.filter(item => item.type === '模型系统Prompt')
    userPromptOptions.value = promptTemplates.value.filter(item => item.type === '模型用户Prompt')

  })

  GetAiConfigs().then(res => {
    aiConfigs.value = res
    data.aiConfigId = res[0].ID
  })

  EventsOn("loadingDone", (data) => {
    message.loading("刷新股票基础数据...")
    GetStockList("").then(result => {
      stockList.value = result
      options.value = result.map(item => {
        return {
          label: item.name + " - " + item.ts_code,
          value: item.ts_code
        }
      })
    })
  })

  EventsOn("refresh", (data) => {
    message.success(data)
  })

  EventsOn("showSearch", (data) => {
    addBTN.value = data === 1;
  })

  EventsOn("stock_price", (data) => {
    updateData(data)
  })

  EventsOn("refreshFollowList", (data) => {

    WindowReload()
  })

  EventsOn("newChatStream", async (msg) => {
    data.loading = false
    if (msg === "DONE") {
      SaveAIResponseResult(data.code, data.name, data.airesult, data.chatId, data.question, data.aiConfigId)
      message.info("AI分析完成！")
      message.destroyAll()
    } else {
      if (msg.chatId) {
        data.chatId = msg.chatId
      }
      if (msg.question) {
        data.question = msg.question
      }
      if (msg.content) {
        data.airesult += msg.content
      }
      if (msg.extraContent) {
        data.airesult += msg.extraContent
      }

    }
  })

  EventsOn("stock-ai-message", handleStockAiMessage)

  EventsOn("changeTab", async (msg) => {
    currentGroupId.value = Number(msg.ID)
    nextTick(() => {
      updateTab(currentGroupId.value);
    });
  })


  EventsOn("updateVersion", async (msg) => {
    const githubTimeStr = msg.published_at;
    // 创建一个 Date 对象
    const utcDate = new Date(githubTimeStr);
// 获取本地时间
    const date = new Date(utcDate.getTime());
    const year = date.getFullYear();
// getMonth 返回值是 0 - 11，所以要加 1
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    const seconds = String(date.getSeconds()).padStart(2, '0');

    const formattedDate = `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;

    notify.info({
      avatar: () =>
          h(NAvatar, {
            size: 'small',
            round: false,
            src: icon.value
          }),
      title: '发现新版本: ' + msg.tag_name,
      content: () => {
        //return h(MdPreview, {theme:'dark',modelValue:msg.commit?.message}, null)
        return h('div', {
          style: {
            'text-align': 'left',
            'font-size': '14px',
          }
        }, {default: () => msg.commit?.message})
      },
      duration: 5000,
      meta: "发布时间:" + formattedDate,
      action: () => {
        return h(StockButton, {
          type: 'primary',
          size: 'small',
          onClick: () => {
            Environment().then(env => {
              if (env.runtime === 'web') {
                window.open(msg.html_url, '_blank')
                return
              }
              switch (env.platform) {
                case 'windows':
                  window.open(msg.html_url)
                  break
                default :
                  OpenURL(msg.html_url)
                  break
              }
            }).catch(() => window.open(msg.html_url, '_blank'))
          }
        }, {default: () => '查看'})
      }
    })
  })

  EventsOn("warnMsg", async (msg) => {
    notify.error({
      avatar: () =>
          h(NAvatar, {
            size: 'small',
            round: false,
            src: icon.value
          }),
      title: '警告',
      duration: 5000,
      content: () => {
        return h('div', {
          style: {
            'text-align': 'left',
            'font-size': '14px',
          }
        }, {default: () => msg})
      },
    })
  })
})

onMounted(() => {
  if (typeof window !== 'undefined') {
    resizeListener = () => {
      windowWidth.value = window.innerWidth
    }
    window.addEventListener('resize', resizeListener)
  }

  nextTick(() => {
    initDraggableTabs();
  });

  // 监听分组列表变化，重新初始化拖拽
  const unwatch = watch(groupList, () => {
    nextTick(() => {
      initDraggableTabs();
    });
  });

  // 在组件卸载时清理监听器
  onBeforeUnmount(() => {
    unwatch();
  });
  message.loading("Loading...")
  GetFollowList(currentGroupId.value).then(result => {

    followList.value = result
    for (const followedStock of result) {
      if (followedStock.StockCode.startsWith("us")) {
        followedStock.StockCode = "gb_" + followedStock.StockCode.replace("us", "").toLowerCase()
      }
      if (!stocks.value.includes(followedStock.StockCode)) {
        stocks.value.push(followedStock.StockCode)
      }
      Greet(followedStock.StockCode).then(result => {
        updateData(result)
      })
    }
    //monitor()
    message.destroyAll()
  })

  GetVersionInfo().then((res) => {
    icon.value = res.icon;
  });
  // 创建 WebSocket 连接
  // 创建 WebSocket 连接
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  ws.value = new WebSocket(`${protocol}//${window.location.host}/ws`);

  ws.value.onopen = () => {
    //console.log('WebSocket 连接已打开');
  };

  ws.value.onmessage = (event) => {
    if (data.enableDanmu) {
      danmus.value.push(event.data);
    }
  };

  ws.value.onerror = (error) => {
    console.error('WebSocket 错误:', error);
  };

  ws.value.onclose = () => {
    //console.log('WebSocket 连接已关闭');
  };
})
// 清理拖拽事件监听器
// 清理拖拽事件监听器
function cleanupDraggableTabs() {
  const tabs = document.querySelectorAll('.ant-tabs-tab');
  tabs.forEach((tab) => {
    // 移除所有可能的拖拽事件监听器
    tab.removeEventListener('dragstart', handleTabDragStart);
    tab.removeEventListener('dragover', handleTabDragOver);
    tab.removeEventListener('dragenter', handleTabDragEnter);
    tab.removeEventListener('dragleave', handleTabDragLeave);
    tab.removeEventListener('drop', handleTabDrop);
    tab.removeEventListener('dragend', handleTabDragEnd);
    // 移除draggable属性
    tab.removeAttribute('draggable');
  });
}

// 初始化可拖拽选项卡
function initDraggableTabs() {
  // 移除之前可能添加的事件监听器
  cleanupDraggableTabs();

  // 添加拖拽事件监听器到选项卡元素
  setTimeout(() => {
    try {
      const tabs = document.querySelectorAll('.ant-tabs-tab');
      tabs.forEach((tab, index) => {
        if (!tab) return;
        // Ant Design Vue tabs put the key in a different attribute or we need to infer it
        // Usually it's related to the aria-controls or data-node-key if available.
        // Let's try to find the key from the tab node.
        // Ant Design Vue 3/4 uses data-node-key on the tab element.
        const dataIndex = tab.getAttribute('data-node-key');
        if (!dataIndex) return;
        const name = parseInt(dataIndex, 10);

        // 只为分组标签（name > 0）添加拖拽功能
        if (name > 0) {
          tab.setAttribute('draggable', 'true');
          tab.addEventListener('dragstart', (e) => handleTabDragStart(e, name));
          tab.addEventListener('dragover', handleTabDragOver);
          tab.addEventListener('dragenter', (e) => handleTabDragEnter(e, name));
          tab.addEventListener('dragleave', handleTabDragLeave);
          tab.addEventListener('drop', handleTabDrop);
          tab.addEventListener('dragend', handleTabDragEnd);
        }
      });
    } catch (e) {
      console.error("initDraggableTabs error:", e);
    }
  }, 100);
}

onBeforeUnmount(() => {
  if (resizeListener && typeof window !== 'undefined') {
    window.removeEventListener('resize', resizeListener)
  }
  // //console.log(`the component is now unmounted.`)
  //clearInterval(ticker.value)
  ws.value.close()
  message.destroyAll()
  notify.destroyAll()
  clearInterval(feishiInterval.value)

  EventsOff("refresh")
  EventsOff("showSearch")
  EventsOff("stock_price")
  EventsOff("refreshFollowList")
  EventsOff("newChatStream")
  EventsOff("stock-ai-message")
  EventsOff("changeTab")
  EventsOff("updateVersion")
  EventsOff("warnMsg")
  EventsOff("loadingDone")

  cleanupDraggableTabs()
  cleanupColorSchemeListener()

})

//判断是否是A股交易时间
function isTradingTime() {
  const now = new Date();
  const day = now.getDay(); // 获取星期几，0表示周日，1-6表示周一至周六
  if (day >= 1 && day <= 5) { // 周一至周五
    const hours = now.getHours();
    const minutes = now.getMinutes();
    const totalMinutes = hours * 60 + minutes;
    const startMorning = 9 * 60 + 15; // 上午9点15分换算成分钟数
    const endMorning = 11 * 60 + 30; // 上午11点30分换算成分钟数
    const startAfternoon = 13 * 60; // 下午13点换算成分钟数
    const endAfternoon = 15 * 60; // 下午15点换算成分钟数
    if ((totalMinutes >= startMorning && totalMinutes < endMorning) ||
        (totalMinutes >= startAfternoon && totalMinutes < endAfternoon)) {
      return true;
    }
  }
  return false;
}

// 添加一个获取分组列表的函数，用于处理初始化逻辑
function fetchGroupList() {
  InitializeGroupSort().then(initResult => {
    if (initResult) {
      GetGroupList().then(result => {
        groupList.value = result
        if (route.query.groupId) {
          message.success("切换分组:" + route.query.groupName)
          currentGroupId.value = Number(route.query.groupId)
        }
      })
    } else {
      message.error("初始化分组序号失败")
    }
  })
}

function AddStock() {
  if (!data?.code) {
    message.error("请输入有效股票代码");
    return;
  }
  if (!stocks.value.includes(data.code)) {
    Follow(data.code).then(result => {
      if (result === "关注成功") {
        if (data.code.startsWith("us")) {
          data.code = "gb_" + data.code.replace("us", "").toLowerCase()
        }
        stocks.value.push(data.code)
        message.success(result)
        GetFollowList(currentGroupId.value).then(result => {
          followList.value = result
        })
        monitor();
      } else {
        message.error(result)
      }
    })
  } else {
    message.error("已经关注了")
  }
}


function removeMonitor(code, name, key) {
  //console.log("removeMonitor",name,code,key)
  stocks.value.splice(stocks.value.indexOf(code), 1)
  //console.log("removeMonitor-key",key)
  //console.log("removeMonitor-v",results.value[key])

  delete results.value[key]
  //console.log("removeMonitor-v",results.value[key])

  UnFollow(code).then(result => {
    message.success(result)
    monitor()
  })
}


function SendDanmu() {
  //danmus.value.push(data.name)
  //console.log("SendDanmu",data.name)
  //console.log("SendDanmu-readyState", ws.value.readyState)
  ws.value.send(data.name)
}

function getStockList(value) {


  // //console.log("getStockList",value)
  let result;
  result = stockList.value.filter(item => item.name.includes(value) || item.ts_code.includes(value))
  options.value = result.map(item => {
    return {
      label: item.name + " - " + item.ts_code,
      value: item.ts_code
    }
  })
  if (value && value.indexOf("-") <= 0) {
    data.code = value
  }

  //console.log("getStockList-options",data.code)

  if (data.code) {
    let findId = data.code
    if (findId.startsWith("us")) {
      findId = "gb_" + findId.replace("us", "").toLowerCase()
    }
    blinkBorder(findId)
  }


}

function blinkBorder(findId) {
  // 获取要滚动到的元素
  let element = document.getElementById(findId);
  //console.log("blinkBorder",findId,element)
  if (element) {
    // 滚动到该元素
    element.scrollIntoView({behavior: 'smooth'});
    const pelement = document.getElementById(findId + '_gi');
    if (pelement) {
      // 添加闪烁效果
      pelement.classList.add('blink-border');
      // 3秒后移除闪烁效果
      setTimeout(() => {
        pelement.classList.remove('blink-border');
      }, 1000 * 5);
    } else {
      console.error(`Element with ID ${findId}_gi not found`);
    }
  }
}

async function updateData(result) {
  ////console.log("stock_price",result['日期'],result['时间'],result['股票代码'],result['股票名称'],result['当前价格'],result['盘前盘后'])

  if (result["当前价格"] <= 0) {
    result["当前价格"] = result["卖一报价"]
  }

  if (result.changePercent > 0) {
    result.type = "error"
    result.color = "#E88080"
  } else if (result.changePercent < 0) {
    result.type = "success"
    result.color = "#63E2B7"
  } else {
    result.type = "default"
    result.color = "#FFFFFF"
  }

  if (result.profitAmount > 0) {
    result.profitType = "error"
  } else if (result.profitAmount < 0) {
    result.profitType = "success"
  }
  if (result["当前价格"] && result.enableAlarm) {
    if (result.alarmChangePercent > 0 && Math.abs(result.changePercent) >= result.alarmChangePercent) {
      SendMessage(result, 1)
    }

    if (result.alarmPrice > 0 && result["当前价格"] >= result.alarmPrice) {
      SendMessage(result, 2)
    }

    if (result.costPrice > 0 && result["当前价格"] >= result.costPrice) {
      SendMessage(result, 3)
    }
  }

  // result.key=result.sort
  results.value = Object.fromEntries(
      Object.entries(results.value).filter(
          ([key]) => !key.includes(result["股票代码"])
      ));

  result.key = GetSortKey(result.sort, result["股票代码"])
  results.value[result.key] = result
  if (!stocks.value.includes(result["股票代码"])) {
    delete results.value[result.key]
  }
}


async function monitor() {
  for (let code of stocks.value) {
    Greet(code).then(result => {
      updateData(result)
    })
  }
}


function GetSortKey(sort, code) {
  return padStart(sort, 8, '0') + "_" + code
}

function onSelect(item) {
  ////console.log("onSelect",item)

  if (item.indexOf("-") > 0) {
    item = item.split("-")[1].toLowerCase()
  }
  if (item.indexOf(".") > 0) {
    data.code = item.split(".")[1].toLowerCase() + item.split(".")[0]
  }

}

function openCenteredWindow(url, width, height) {
  const left = (window.screen.width - width) / 2;
  const top = (window.screen.height - height) / 2;
  Environment().then(env => {
    if (env.runtime === 'web') {
      window.open(url, '_blank')
      return
    }
    switch (env.platform) {
      case 'windows':
        window.open(
            url,
            'centeredWindow',
            `width=${width},height=${height},left=${left},top=${top},location=no,menubar=no,toolbar=no,display=standalone`
        )
        break
      default :
        OpenURL(url)
        break
    }
  }).catch(() => window.open(url, '_blank'))


  //
  // return window.open(
  //     url,
  //     'centeredWindow',
  //     `width=${width},height=${height},left=${left},top=${top}`
  // );
}

function search(code, name) {
  setTimeout(() => {
    //window.open("https://xueqiu.com/S/"+code)
    //window.open("https://www.cls.cn/stock?code="+code)
    //window.open("https://quote.eastmoney.com/"+code+".html")
    //window.open("https://finance.sina.com.cn/realstock/company/"+code+"/nc.shtml")
    //window.open("https://www.iwencai.com/unifiedwap/result?w=" + name)
    //window.open("https://www.iwencai.com/chat/?question="+code)

    openCenteredWindow("https://www.iwencai.com/unifiedwap/result?w=" + name, 1000, 800)

  }, 500)
}

function setStock(code, name) {
  let res = followList.value.filter(item => item.StockCode === code)
  ////console.log("res:",res)
  formModel.value.name = name
  formModel.value.code = code
  formModel.value.volume = res[0].Volume ? res[0].Volume : 0
  formModel.value.costPrice = res[0].CostPrice
  formModel.value.alarm = res[0].AlarmChangePercent
  formModel.value.alarmPrice = res[0].AlarmPrice
  formModel.value.sort = res[0].Sort
  formModel.value.cron = res[0].Cron || defaultCronValue
  formModel.value.enableAlarm = res[0].EnableAlarm
  modalShow.value = true
}

function applyCronPreset(option) {
  const preset = option?.command ?? option?.value
  if (preset) {
    formModel.value.cron = preset
  }
}

function clearFeishi() {
  //console.log("clearFeishi")
  clearInterval(feishiInterval.value)
}

function showFsChart(code, name) {
  data.name = name
  data.code = code
  const chart = echarts.init(kLineChartRef2.value);
  GetStockMinutePriceLineData(code, name).then(result => {
    // console.log("GetStockMinutePriceLineData", result)
    const priceData = result.priceData
    let category = []
    let price = []
    let openprice = 0
    let closeprice = 0
    let volume = []
    let volumeRate = []
    let min = 0
    let max = 0
    openprice = priceData[0].price
    closeprice = priceData[priceData.length - 1].price
    for (let i = 0; i < priceData.length; i++) {
      category.push(priceData[i].time)
      price.push(priceData[i].price)
      if (min === 0 || min > priceData[i].price) {
        min = priceData[i].price
      }
      if (max < priceData[i].price) {
        max = priceData[i].price
      }
      if (i > 0) {
        let b = priceData[i].volume - priceData[i - 1].volume
        volumeRate.push(((b - volume[i - 1]) / volume[i - 1] * 100).toFixed(2))
        volume.push(b)
      } else {
        volume.push(priceData[i].volume)
        volumeRate.push(0)
      }
    }

    let option = {
      title: {
        subtext: "[" + result.date + "] 开盘:" + openprice + " 最新:" + closeprice + " 最高:" + max + " 最低:" + min,
        left: 'center',
        top: '10',
        textStyle: {
          color: data.darkTheme ? '#ccc' : '#456'
        }
      },
      legend: {
        data: ['股价', '成交量'],
        //orient: 'vertical',
        textStyle: {
          color: data.darkTheme ? '#ccc' : '#456'
        },
        right: 50,
      },
      darkMode: data.darkTheme,
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'cross',
          animation: false,
          label: {
            backgroundColor: '#505765'
          }
        }
      },
      axisPointer: {
        link: [
          {
            xAxisIndex: 'all'
          }
        ],
        label: {
          backgroundColor: '#888'
        }
      },
      xAxis: [
        {
          type: 'category',
          data: category,
          axisLabel: {
            show: false
          }
        },
        {
          gridIndex: 1,
          type: 'category',
          data: category,
        },
      ],
      grid: [
        {
          left: '8%',
          right: '8%',
          height: '50%',
        },
        {
          left: '8%',
          right: '8%',
          top: '70%',
          height: '15%'
        },
      ],
      yAxis: [
        {
          axisLine: {
            show: true
          },
          splitLine: {
            show: false
          },
          name: "股价",
          min: (min - min * 0.01).toFixed(2),
          max: (max + max * 0.01).toFixed(2),
          minInterval: 0.01,
          type: 'value'
        },
        {
          gridIndex: 1,
          axisLine: {
            show: true
          },
          splitLine: {
            show: false
          },
          name: "成交量",
          type: 'value',
        },
      ],
      visualMap: {
        type: 'piecewise',
        seriesIndex: 0,
        top: 0,
        left: 10,
        orient: 'horizontal',
        textStyle: {
          color: data.darkTheme ? '#fff' : '#456'
        },
        pieces: [
          {
            text: '低于开盘价',
            gt: 0,
            lte: openprice,
            color: '#31F113',
            textStyle: {
              color: data.darkTheme ? '#fff' : '#456'
            },
          },
          {
            text: '大于开盘价小于收盘价',
            gt: openprice,
            lte: closeprice,
            color: '#1651EF',
            textStyle: {
              color: data.darkTheme ? '#fff' : '#456'
            },
          },
          {
            text: '大于收盘价',
            gt: closeprice,
            color: '#AC3B2A',
            textStyle: {
              color: data.darkTheme ? '#fff' : '#456'
            },
          }
        ],
      },
      series: [
        {
          name: "股价",
          data: price,
          type: 'line',
          smooth: false,
          showSymbol: false,
          lineStyle: {
            width: 3
          },
          markPoint: {
            symbol: 'arrow',
            symbolRotate: 90,
            symbolSize: [10, 20],
            symbolOffset: [10, 0],
            itemStyle: {
              color: '#FC290D'
            },
            label: {
              position: 'right',
            },
            data: [
              {type: 'max', name: 'Max'},
              {type: 'min', name: 'Min'}
            ]
          },
          markLine: {
            symbol: 'none',
            data: [
              {type: 'average', name: 'Average'},
              {
                lineStyle: {
                  color: '#FFCB00',
                  width: 0.5
                },
                yAxis: openprice,
                name: '开盘价'
              },
              {
                yAxis: closeprice,
                symbol: 'none',
                lineStyle: {
                  color: 'red',
                  width: 0.5
                },
              }
            ]
          },
        },
        {
          xAxisIndex: 1,
          yAxisIndex: 1,
          name: "成交量",
          data: volume,
          type: 'bar',
        },

      ]
    };
    chart.setOption(option);
  })
}

function showFenshi(code, name, changePercent) {
  data.code = code
  data.name = name
  data.changePercent = changePercent
  data.fenshiURL = 'http://image.sinajs.cn/newchart/min/n/' + data.code + '.gif' + "?t=" + Date.now()

  if (code.startsWith('hk')) {
    data.fenshiURL = 'http://image.sinajs.cn/newchart/hk_stock/min/' + data.code.replace("hk", "") + '.gif' + "?t=" + Date.now()
  }
  if (code.startsWith('gb_')) {
    data.fenshiURL = 'http://image.sinajs.cn/newchart/usstock/min/' + data.code.replace("gb_", "") + '.gif' + "?t=" + Date.now()
  }

  modalShow2.value = true
}

function handleFeishi() {
  showFsChart(data.code, data.name);
  feishiInterval.value = setInterval(() => {
    showFsChart(data.code, data.name);
  }, 1000 * 10)
}

function calculateMA(dayCount, values) {
  var result = [];
  for (var i = 0, len = values.length; i < len; i++) {
    if (i < dayCount) {
      result.push('-');
      continue;
    }
    var sum = 0;
    for (var j = 0; j < dayCount; j++) {
      sum += +values[i - j][1];
    }
    result.push((sum / dayCount).toFixed(2));
  }
  return result;
}

function handleKLine() {
  GetStockKLine(data.code, data.name, data.kType, 365).then(result => {
    //console.log("GetStockKLine",result)
    const chart = echarts.init(kLineChartRef.value);
    const categoryData = [];
    const values = [];
    const volumns = [];
    for (let i = 0; i < result.length; i++) {
      let resultElement = result[i]
      //console.log("resultElement:{}",resultElement)
      categoryData.push(resultElement.day)
      let flag = resultElement.close > resultElement.open ? 1 : -1
      values.push([
        resultElement.open,
        resultElement.close,
        resultElement.low,
        resultElement.high
      ])
      volumns.push([i, resultElement.volume / 10000, flag])
    }
    ////console.log("categoryData",categoryData)
    ////console.log("values",values)
    let option = {
      darkMode: data.darkTheme,
      //backgroundColor: '#1c1c1c',
      // color:['#5470c6', '#91cc75', '#fac858', '#ee6666', '#73c0de', '#3ba272', '#fc8452', '#9a60b4', '#ea7ccc'],
      animation: false,
      legend: {
        bottom: 10,
        left: 'center',
        data: [data.kType === 'week' ? '周K' : '日K', 'MA5', 'MA10', 'MA20', 'MA30'],
        textStyle: {
          color: data.darkTheme ? '#ccc' : '#456'
        },
      },
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'cross',
          lineStyle: {
            color: '#376df4',
            width: 1,
            opacity: 1
          }
        },
        borderWidth: 2,
        borderColor: data.darkTheme ? '#456' : '#ccc',
        backgroundColor: data.darkTheme ? '#456' : '#fff',
        padding: 10,
        textStyle: {
          color: data.darkTheme ? '#ccc' : '#456'
        },
        formatter: function (params) {//修改鼠标划过显示为中文
          //console.log("params",params)
          let volum = params[5].data;//ma5的值
          let ma5 = params[1].data;//ma5的值
          let ma10 = params[2].data;//ma10的值
          let ma20 = params[3].data;//ma20的值
          let ma30 = params[4].data;//ma30的值
          params = params[0];//开盘收盘最低最高数据汇总
          let currentItemData = params.data;

          return params.name + '<br>' +
              '开盘:' + currentItemData[1] + '<br>' +
              '收盘:' + currentItemData[2] + '<br>' +
              '最低:' + currentItemData[3] + '<br>' +
              '最高:' + currentItemData[4] + '<br>' +
              '成交量(万手):' + volum[1] + '<br>' +
              'MA5' + (data.kType === 'week' ? '周' : '日') + '均线:' + ma5 + '<br>' +
              'MA10' + (data.kType === 'week' ? '周' : '日') + '均线:' + ma10 + '<br>' +
              'MA20' + (data.kType === 'week' ? '周' : '日') + '均线:' + ma20 + '<br>' +
              'MA30' + (data.kType === 'week' ? '周' : '日') + '均线:' + ma30
        }
        // position: function (pos, params, el, elRect, size) {
        //   const obj = {
        //     top: 10
        //   };
        //   obj[['left', 'right'][+(pos[0] < size.viewSize[0] / 2)]] = 30;
        //   return obj;
        // }
        // extraCssText: 'width: 170px'
      },
      axisPointer: {
        link: [
          {
            xAxisIndex: 'all'
          }
        ],
        label: {
          backgroundColor: '#888'
        }
      },
      visualMap: {
        show: false,
        seriesIndex: 5,
        dimension: 2,
        pieces: [
          {
            value: -1,
            color: downColor
          },
          {
            value: 1,
            color: upColor
          }
        ]
      },
      grid: [
        {
          left: '10%',
          right: '8%',
          height: '50%',
        },
        {
          left: '10%',
          right: '8%',
          top: '63%',
          height: '16%'
        }
      ],
      xAxis: [
        {
          type: 'category',
          data: categoryData,
          boundaryGap: false,
          axisLine: {onZero: false},
          splitLine: {show: false},
          min: 'dataMin',
          max: 'dataMax',
          axisPointer: {
            z: 100
          }
        },
        {
          type: 'category',
          gridIndex: 1,
          data: categoryData,
          boundaryGap: false,
          axisLine: {onZero: false},
          axisTick: {show: false},
          splitLine: {show: false},
          axisLabel: {show: false},
          min: 'dataMin',
          max: 'dataMax'
        }
      ],
      yAxis: [
        {
          scale: true,
          splitArea: {
            show: true
          }
        },
        {
          scale: true,
          gridIndex: 1,
          splitNumber: 2,
          axisLabel: {show: false},
          axisLine: {show: false},
          axisTick: {show: false},
          splitLine: {show: false}
        }
      ],
      dataZoom: [
        {
          type: 'inside',
          xAxisIndex: [0, 1],
          start: 86,
          end: 100
        },
        {
          show: true,
          xAxisIndex: [0, 1],
          type: 'slider',
          top: '85%',
          start: 86,
          end: 100
        }
      ],

      series: [
        {
          name: data.kType === 'week' ? '周K' : '日K',
          type: 'candlestick',
          data: values,
          itemStyle: {
            color: upColor,
            color0: downColor,
            // borderColor: upBorderColor,
            // borderColor0: downBorderColor
          },
          markPoint: {
            label: {
              formatter: function (param) {
                return param != null ? param.value + '' : '';
              }
            },
            data: [
              {
                name: '最高',
                type: 'max',
                valueDim: 'highest'
              },
              {
                name: '最低',
                type: 'min',
                valueDim: 'lowest'
              },
              {
                name: '平均收盘价',
                type: 'average',
                valueDim: 'close'
              }
            ],
            tooltip: {
              formatter: function (param) {
                return param.name + '<br>' + (param.data.coord || '');
              }
            }
          },
          markLine: {
            symbol: ['none', 'none'],
            data: [
              [
                {
                  name: 'from lowest to highest',
                  type: 'min',
                  valueDim: 'lowest',
                  symbol: 'circle',
                  symbolSize: 10,
                  label: {
                    show: false
                  },
                  emphasis: {
                    label: {
                      show: false
                    }
                  }
                },
                {
                  type: 'max',
                  valueDim: 'highest',
                  symbol: 'circle',
                  symbolSize: 10,
                  label: {
                    show: false
                  },
                  emphasis: {
                    label: {
                      show: false
                    }
                  }
                }
              ],
              {
                name: 'min line on close',
                type: 'min',
                valueDim: 'close'
              },
              {
                name: 'max line on close',
                type: 'max',
                valueDim: 'close'
              }
            ]
          }
        },
        {
          name: 'MA5',
          type: 'line',
          data: calculateMA(5, values),
          smooth: true,
          showSymbol: false,
          lineStyle: {
            opacity: 0.6
          }
        },
        {
          name: 'MA10',
          type: 'line',
          data: calculateMA(10, values),
          smooth: true,
          showSymbol: false,
          lineStyle: {
            opacity: 0.6
          }
        },
        {
          name: 'MA20',
          type: 'line',
          data: calculateMA(20, values),
          smooth: true,
          showSymbol: false,
          lineStyle: {
            opacity: 0.6
          }
        },
        {
          name: 'MA30',
          type: 'line',
          data: calculateMA(30, values),
          smooth: true,
          showSymbol: false,
          lineStyle: {
            opacity: 0.6
          }
        },
        {
          name: '成交量(手)',
          type: 'bar',
          xAxisIndex: 1,
          yAxisIndex: 1,
          itemStyle: {
            color: '#7fbe9e'
          },
          data: volumns
        }
      ]
    };
    chart.setOption(option);
    chart.on('click', {seriesName: '日K'}, function (params) {
      //console.log("click:",params);
    });
  })
}

function showMoney(code, name) {
  data.code = code
  data.name = name
  modalShow5.value = true
}

function showK(code, name) {
  data.code = code
  data.name = name
  data.kType = 'day'
  data.kURL = 'http://image.sinajs.cn/newchart/daily/n/' + data.code + '.gif' + "?t=" + Date.now()
  if (code.startsWith('hk')) {
    data.kURL = 'http://image.sinajs.cn/newchart/hk_stock/daily/' + data.code.replace("hk", "") + '.gif' + "?t=" + Date.now()
  }
  if (code.startsWith('gb_')) {
    data.kURL = 'http://image.sinajs.cn/newchart/usstock/daily/' + data.code.replace("gb_", "") + '.gif' + "?t=" + Date.now()
  }
  modalShow3.value = true
}

function showWeeklyK(code, name) {
  data.code = code
  data.name = name
  data.kType = 'week'
  data.kURL = 'http://image.sinajs.cn/newchart/weekly/n/' + data.code + '.gif' + "?t=" + Date.now()
  if (code.startsWith('hk')) {
    data.kURL = 'http://image.sinajs.cn/newchart/hk_stock/weekly/' + data.code.replace("hk", "") + '.gif' + "?t=" + Date.now()
  }
  if (code.startsWith('gb_')) {
    data.kURL = 'http://image.sinajs.cn/newchart/usstock/weekly/' + data.code.replace("gb_", "") + '.gif' + "?t=" + Date.now()
  }
  modalShow3.value = true
}


function updateCostPriceAndVolumeNew(code, price, volume, alarm, formModel) {
  if (formModel.sort) {
    SetStockSort(formModel.sort, code).then(result => {
      //message.success(result)
    })
  }
  if (formModel.cron) {
    SetStockAICron(formModel.cron, code).then(result => {
      //message.success(result)
    })
  }

  SetAlarmChangePercent(alarm, formModel.alarmPrice, formModel.enableAlarm, code).then(result => {
    //message.success(result)
  })
  SetCostPriceAndVolume(code, price, volume).then(result => {
    modalShow.value = false
    message.success(result)
    GetFollowList(currentGroupId.value).then(result => {
      followList.value = result
      stocks.value = []
      for (const followedStock of result) {
        if (!stocks.value.includes(followedStock.StockCode)) {
          stocks.value.push(followedStock.StockCode)
        }
      }
      monitor()
      message.destroyAll()
    })
  })
}

function fullscreen() {
  if (data.fullscreen) {
    WindowUnfullscreen()
  } else {
    WindowFullscreen()
  }
  data.fullscreen = !data.fullscreen
}


//type 报警类型: 1 涨跌报警;2 股价报警 3 成本价报警
function SendMessage(result, type) {
  let typeName = getTypeName(type)
  let img = 'http://image.sinajs.cn/newchart/min/n/' + result["股票代码"] + '.gif' + "?t=" + Date.now()
  let markdown = "### go-stock [" + typeName + "]\n\n" +
      "### " + result["股票名称"] + "(" + result["股票代码"] + ")\n" +
      "- 当前价格: " + result["当前价格"] + "  " + result.changePercent + "%\n" +
      "- 最高价: " + result["今日最高价"] + "  " + result.highRate + "\n" +
      "- 最低价: " + result["今日最低价"] + "  " + result.lowRate + "\n" +
      "- 昨收价: " + result["昨日收盘价"] + "\n" +
      "- 今开价: " + result["今日开盘价"] + "\n" +
      "- 成本价: " + result.costPrice + "  " + result.profit + "%  " + result.profitAmount + " ¥\n" +
      "- 成本数量: " + result.costVolume + "股\n" +
      "- 日期: " + result["日期"] + "  " + result["时间"] + "\n\n" +
      "![image](" + img + ")\n"
  let title = result["股票名称"] + "(" + result["股票代码"] + ") " + result["当前价格"] + " " + result.changePercent

  let msg = '{' +
      '     "msgtype": "markdown",' +
      '     "markdown": {' +
      '         "title":"[' + typeName + "]" + title + '",' +
      '         "text": "' + markdown + '"' +
      '     },' +
      '      "at": {' +
      '          "isAtAll": true' +
      '      }' +
      ' }'
  // SendDingDingMessage(msg,result["股票代码"])
  SendDingDingMessageByType(msg, result["股票代码"], type, title)
}

async function aiReCheckStock(stock, stockCode) {
  data.modelName = ""
  data.airesult = ""
  data.time = ""
  data.name = stock
  data.code = stockCode
  data.loading = true
  modalShow4.value = true
  message.loading("ai检测中...", {
    duration: 0,
  })

  try {
    const params = new URLSearchParams({
      stock: stock,
      stockCode: stockCode,
      question: data.question,
      aiConfigId: data.aiConfigId,
      sysPromptId: data.sysPromptId || '',
      enableTools: enableTools.value
    });

    const response = await fetch(`/api/chat?${params.toString()}`);

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    data.airesult = ""; // Clear previous results

    let buffer = '';
    while (true) {
      const { done, value } = await reader.read();
      if (done) {
        break;
      }

      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop(); // Keep the last, possibly incomplete line

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const jsonStr = line.substring(6).trim();
          if (jsonStr === '[DONE]') {
            data.loading = false;
            SaveAIResponseResult(data.code, data.name, data.airesult, data.chatId, data.question, data.aiConfigId);
            message.info("AI分析完成！");
            message.destroyAll();
            return; // Exit loop
          }
          if (!jsonStr) continue;
          try {
            const msg = JSON.parse(jsonStr);
            if (msg.chatId) {
              data.chatId = msg.chatId;
            }
            if (msg.question) {
              data.question = msg.question;
            }
            if (msg.content) {
              data.airesult += msg.content;
            }
            if (msg.extraContent) {
              data.airesult += msg.extraContent;
            }
          } catch (e) {
            console.error('Failed to parse SSE data:', jsonStr, e);
          }
        }
      }
    }
  } catch (err) {
    data.loading = false;
    message.destroyAll();
    message.error("AI分析请求失败: " + (err.message || err));
  }
}

async function openStockAiChat(stock, stockCode) {
  aiChatModalVisible.value = true
  aiChatContextLoading.value = true
  aiChatStockName.value = stock
  aiChatStockCode.value = stockCode
  aiChatContext.systemPrompt = ""
  aiChatContext.weeklyK = ""
  aiChatContext.minuteSummary = ""
  aiChatAnnouncements.value = []
  aiChatMessages.value = []
  aiChatActiveAssistant.value = null
  aiChatInput.value = ''
  try {
    const ctx = await GetStockAiContextData(stock, stockCode)
    aiChatContext.systemPrompt = ctx.systemPrompt || ""
    aiChatContext.weeklyK = ctx.weeklyK || ""
    aiChatContext.minuteSummary = ctx.minuteSummary || ""
    const announcements = Array.isArray(ctx.announcements) ? ctx.announcements : []
    aiChatAnnouncements.value = announcements
      .map(normalizeAnnouncementEntry)
      .filter(Boolean)
  } catch (err) {
    message.error("获取AI对话上下文失败: " + (err?.message || err))
    aiChatModalVisible.value = false
  } finally {
    aiChatContextLoading.value = false
  }
}

function toggleAiContext() {
  aiContextExpanded.value = !aiContextExpanded.value
}

function normalizeAnnouncementEntry(entry) {
  if (!entry || typeof entry !== 'object') {
    return null
  }
  const title = entry.Title || entry.title || entry.announcementtitle || entry.name || ''
  const publishTime =
    entry.PublishTime || entry.publishTime || entry.publish_time || entry.notice_date || entry.date || ''
  const content = entry.Content || entry.content || entry.summary || entry.desc || entry.description || ''
  const source =
    entry.SourceURL || entry.sourceUrl || entry.source_url || entry.url || entry.announcement_url || ''
  return {
    Title: title,
    PublishTime: publishTime,
    Content: content,
    SourceURL: source
  }
}

async function aiChatSend(submitText) {
  if (aiChatIsStreamLoad.value) {
    message.info("AI正在思考，请稍候")
    return
  }
  const question = (submitText ?? aiChatInput.value)?.trim()
  if (!question) {
    return
  }
  const userMessage = reactive({
    avatar: aiChatUserAvatar,
    name: '您',
    datetime: new Date().toLocaleString(),
    content: question,
    role: 'user',
  })
  const assistantMessage = reactive({
    avatar: aiChatAssistantAvatar(),
    name: 'Go-Stock AI',
    datetime: new Date().toLocaleString(),
    reasoning: '',
    content: '',
    role: 'assistant',
  })
  aiChatMessages.value.unshift(userMessage)
  aiChatMessages.value.unshift(assistantMessage)
  aiChatActiveAssistant.value = aiChatMessages.value[0]
  aiChatInput.value = ''
  aiChatLoading.value = true
  aiChatIsStreamLoad.value = true
  aiChatStreamStarted.value = false
  
  let configId = data.aiConfigId
  if (!configId && aiConfigs.value.length > 0) {
    configId = aiConfigs.value[0].ID
  }
  if (!configId) {
    message.error("请先配置AI模型")
    aiChatIsStreamLoad.value = false
    aiChatLoading.value = false
    aiChatActiveAssistant.value = null
    return
  }

  // History is unshifted (prepended), so it's in reverse chronological order.
  // We need to reverse it back to chronological order and map to the required format.
  // We also slice it to exclude the two items we just added (the new assistant placeholder and the user's new question).
  const history = [...aiChatMessages.value]
      .slice(2)
      .reverse()
      .map(m => ({ role: m.role, content: m.content }));

  try {
    const response = await fetch('/api/conversation', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        question: question,
        history: history,
        aiConfigId: configId,
        systemPrompt: aiChatContext.systemPrompt
      }),
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';

    while (true) {
      const { done, value } = await reader.read();
      if (done) {
        break;
      }

      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop(); // Keep the last, possibly incomplete line

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const jsonStr = line.substring(6).trim();
          if (jsonStr === '[DONE]') {
            aiChatIsStreamLoad.value = false;
            aiChatLoading.value = false;
            aiChatActiveAssistant.value = null;
            aiChatStreamStarted.value = false;
            return; 
          }
          if (!jsonStr) continue;
          try {
            const msg = JSON.parse(jsonStr);
            aiChatStreamStarted.value = true;
            if (msg.content && aiChatActiveAssistant.value) {
              aiChatActiveAssistant.value.content += msg.content;
            }
             if (msg.extraContent && aiChatActiveAssistant.value) {
              aiChatActiveAssistant.value.content += msg.extraContent;
            }
          } catch (e) {
            console.error('Failed to parse SSE data:', jsonStr, e);
          }
        }
      }
    }
  } catch (err) {
    aiChatIsStreamLoad.value = false;
    aiChatLoading.value = false;
    aiChatActiveAssistant.value = null;
    aiChatStreamStarted.value = false;
    message.error("AI对话请求失败: " + (err.message || err));
  }
}

function handleAiChatSubmit(messageText) {
  const submitText = messageText?.trim()
  if (!submitText) {
    return
  }
  aiChatInput.value = ''
  aiChatSenderKey.value += 1
  aiChatSend(submitText)
}

function clearAiChatHistory() {
  aiChatMessages.value = []
  aiChatActiveAssistant.value = null
}

function handleAiChatOperation(type, options) {
  console.log('ai chat operation', type, options)
}

function handleStockAiMessage(msg) {
  if (!aiChatModalVisible.value) {
    return
  }
  if (!msg) {
    return
  }
  if (msg.code === 0) {
    message.error(msg.content || "AI对话发生错误")
    aiChatIsStreamLoad.value = false
    aiChatLoading.value = false
    aiChatActiveAssistant.value = null
    return
  }
  const assistant = aiChatActiveAssistant.value
  if (!assistant) {
    return
  }
  if (msg.role === "assistant" || !msg.role) {
    if (msg.reasoning_content) {
      assistant.reasoning += msg.reasoning_content
    }
    if (msg.content) {
      assistant.content += msg.content
    }
  } else if (msg.role === "tool") {
    if (msg.content) {
      assistant.reasoning += msg.content
    }
  }
  if (msg.extraContent) {
    assistant.content += msg.extraContent
  }
  if (msg.tool_calls) {
    for (const tool of msg.tool_calls) {
      const toolName = tool.function?.name || "工具"
      const toolArgs = tool.function?.arguments || "无"
      assistant.reasoning += `\n\`\`\`${toolName}\n参数：${toolArgs}\n\`\`\`\n`
    }
  }
  const finishReason = msg.response_meta?.finish_reason || msg.finish_reason
  if (finishReason) {
    aiChatIsStreamLoad.value = false
    aiChatLoading.value = false
    aiChatActiveAssistant.value = null
  }
}

function aiCheckStock(stock, stockCode) {
  GetAIResponseResult(stockCode).then(result => {
    if (result.content) {
      data.modelName = result.modelName
      data.chatId = result.chatId
      data.question = result.question
      data.name = stock
      data.code = stockCode
      data.loading = false
      modalShow4.value = true
      data.airesult = result.content
      const date = new Date(result.CreatedAt);
      const year = date.getFullYear();
      const month = String(date.getMonth() + 1).padStart(2, '0');
      const day = String(date.getDate()).padStart(2, '0');
      const hours = String(date.getHours()).padStart(2, '0');
      const minutes = String(date.getMinutes()).padStart(2, '0');
      const seconds = String(date.getSeconds()).padStart(2, '0');
      data.time = `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
    } else {
      data.modelName = ""
      data.question = ""
      data.airesult = ""
      data.time = ""
      data.name = stock
      data.code = stockCode
      data.loading = false
      modalShow4.value = true
      // message.loading("ai检测中...", {
      //   duration: 0,
      // })
      // NewChatStream(stock, stockCode, "", data.sysPromptId)
    }
  })
}

function getTypeName(type) {
  switch (type) {
    case 1:
      return "涨跌报警"
    case 2:
      return "股价报警"
    case 3:
      return "成本价报警"
    default:
      return ""
  }
}

//获取高度
function getHeight() {
  return document.documentElement.clientHeight
}

window.onerror = function (msg, source, lineno, colno, error) {
  // 将错误信息发送给后端
  EventsEmit("frontendError", {
    page: "stock.vue",
    message: msg,
    source: source,
    lineno: lineno,
    colno: colno,
    error: error ? error.stack : null,
    data: data,
    results: results,
    followList: followList,
    stockList: stockList,
    stocks: stocks,
    formModel: formModel,
  });
  message.error("发生错误:" + msg)
  return true;
};

async function sendAiResultToDingding(name, code) {
  const stockName = name || data.name || '股票'
  const stockCode = code || data.code || 'ai-analysis'
  const analysisResult = data.airesult?.trim()
  if (!analysisResult) {
    message.error('AI分析内容为空，无法发送到钉钉')
    return
  }

  const timestamp = data.time || new Date().toLocaleString()
  const title = `[${stockCode}] ${stockName} AI分析`
  const textLines = analysisResult
    .split(/\r?\n/)
    .map(line => (line ? `> ${line}` : '>'))
  const markdownText = [
    `### ${stockName} (${stockCode}) AI分析结果`,
    '',
    `> 分析时间：${timestamp}`,
    '',
    ...textLines,
  ].join('\n')

  const payload = {
    msgtype: 'markdown',
    markdown: {
      title,
      text: markdownText,
    },
    at: {
      isAtAll: false,
    },
  }

  try {
    const result = await SendDingDingMessage(JSON.stringify(payload), stockCode)
    message.info(result || '钉钉消息已发送')
  } catch (err) {
    message.error('发送钉钉消息失败: ' + (err?.message ?? err))
  }
}

async function copyToClipboard() {
  try {
    await navigator.clipboard.writeText(data.airesult);
    message.success('分析结果已复制到剪切板');
  } catch (err) {
    message.error('复制失败: ' + err);
  }
}

function saveAsMarkdown() {
  SaveAsMarkdown(data.code, data.name).then(result => {
    message.success(result)
  })
}

function saveAsMarkdown_old() {
  const blob = new Blob([data.airesult], {type: 'text/markdown;charset=utf-8'});
  const link = document.createElement('a');
  link.href = URL.createObjectURL(blob);
  link.download = `${data.name}[${data.code}]-${data.time}ai-analysis-result.md`;
  link.click();
  URL.revokeObjectURL(link.href);
  link.remove()
}

function getHtml(ref) {
  if (ref.value) {
    // 获取 MdPreview 组件的根元素
    const rootElement = ref.value.$el;
    // 获取 HTML 内容
    return rootElement.innerHTML;
  } else {
    console.error('mdPreviewRef is not yet available');
    return "";
  }
}

// 导出文档
async function saveAsWord() {
  // 将富文本内容拼接为一个完整的html
  const html = getHtml(mdPreviewRef)
  const tipsHtml = getHtml(tipsRef)
  const value = `
         ${html}
         <hr>
         <div style="font-size: 12px;color: red">
         ${tipsHtml}
          </div>
<br>
本报告由go-stock项目生成：
<p>
<a href="https://github.com/ArvinLovegood/go-stock">
AI赋能股票分析：自选股行情获取，成本盈亏展示，涨跌报警推送，市场整体/个股情绪分析，K线技术指标分析等。数据全部保留在本地。支持DeepSeek，OpenAI， Ollama，LMStudio，AnythingLLM，硅基流动，火山方舟，阿里云百炼等平台或模型。
</a></p>
`
  // landscape就是横着的，portrait是竖着的，默认是竖屏portrait。
  const blob = await asBlob(value, {orientation: 'portrait'})
  const {platform} = await Environment()
  switch (platform) {
    case 'windows':
      const a = document.createElement('a')
      a.href = URL.createObjectURL(blob)
      a.download = `${data.name}[${data.code}]-ai-analysis-result.docx`;
      a.click()
      // 下载后将标签移除
      URL.revokeObjectURL(a.href);
      a.remove()
      break
    default:
      const arrayBuffer = await blob.arrayBuffer()
      const uint8Array = new Uint8Array(arrayBuffer)
      const binary = uint8Array.reduce((data, byte) => data + String.fromCharCode(byte), '')
      const base64 = btoa(binary)
      await SaveWordFile(`${data.name}[${data.code}]-ai-analysis-result.docx`, base64).then(result => {
        message.success(result)
      })
  }
}

function share(code, name) {
  ShareAnalysis(code, name).then(msg => {
    //message.info(msg)
    notify.info({
      avatar: () =>
          h(NAvatar, {
            size: 'small',
            round: false,
            src: icon.value
          }),
      title: '分享到社区',
      duration: 1000 * 30,
      content: () => {
        return h('div', {
          style: {
            'text-align': 'left',
            'font-size': '14px',
          }
        }, {default: () => msg})
      },
    })
  })
}

const addTabModel = ref({
  name: '',
  sort: 1,
})
const addTabPane = ref(false)

function addTab() {
  addTabPane.value = true
}

function handleTabEdit(targetKey, action) {
  if (action === 'remove') {
    delTab(targetKey)
  } else if (action === 'add') {
    addTab()
  }
}

function saveTabPane() {
  AddGroup(addTabModel.value).then(result => {
    message.info(result)
    addTabPane.value = false
    GetGroupList().then(result => {
      groupList.value = result
    })
  })
}

function checkGroups() {
  if (groupList.value.length === 0) {
    message.warning("请先点击上方 '+' 号添加分组")
  }
}

function AddStockGroupInfo(groupId, code, name) {
  if (code.startsWith("gb_")) {
    code = "us" + code.replace("gb_", "").toLowerCase()
  }
  const gId = Number(groupId)
  AddStockGroup(gId, code).then(result => {
    message.info(result)
    GetGroupList().then(result => {
      groupList.value = result
      if (currentGroupId.value === gId) {
        updateTab(String(gId))
      }
    })
  })

}

function updateTab(name) {
  stocks.value = []
  const tabId= Number(name)
  currentGroupId.value = tabId;
  GetFollowList(tabId).then(result => {
    followList.value = result

    for (const followedStock of result) {
      if (followedStock.StockCode.startsWith("us")) {
        followedStock.StockCode = "gb_" + followedStock.StockCode.replace("us", "").toLowerCase()
      }
      stocks.value.push(followedStock.StockCode)
      Greet(followedStock.StockCode).then(result => {
        updateData(result)
      })
    }
    //monitor()
    message.destroyAll()
  })
}

function delTab(groupId) {
  let infos = groupList.value.filter(item => item.ID === Number(groupId))
  if (infos.length === 0) {
    return
  }
  Modal.confirm({
    title: '删除分组',
    content: `确定要删除[${infos[0].name}]分组吗？分组数据将不能恢复哟！`,
    okText: '确定',
    cancelText: '取消',
    onOk: () => {
      RemoveGroup(Number(groupId)).then(result => {
        message.info(result)
        GetGroupList().then(result => {
          groupList.value = result
        })
      })
    }
  })
}

function delStockGroup(code, name, groupId) {
  RemoveStockGroup(code, name, groupId).then(result => {
    updateTab(groupId)
    message.info(result)
  })
}

function searchNotice(stockCode) {
  router.push({
    name: 'market',
    query: {
      name: '公司公告',
      stockCode: stockCode,
    },
  })
}

function searchStockReport(stockCode) {
  router.push({
    name: 'market',
    query: {
      name: '个股研报',
      stockCode: stockCode,
    },
  })
}
</script>

<template>
  <div :class="{ 'stock-dark-mode-wrapper': isDarkMode }">
  <vue-danmaku v-model:danmus="danmus" useSlot
               style="height:100px; width:100%;z-index: 9;position:absolute; top: 400px; pointer-events: none;">
    <template v-slot:dm="{ index, danmu }">
      <n-gradient-text type="info">
        <n-icon :component="ChatboxOutline"/>
        {{ danmu }}
      </n-gradient-text>
    </template>
  </vue-danmaku>
  <a-tabs type="editable-card" style="--wails-draggable:no-drag" :activeKey="String(currentGroupId)" @edit="handleTabEdit" @change="updateTab">

    <a-tab-pane :closable="false" key="0" tab="全部">
      <n-grid :x-gap="8" :cols="watchlistColumns" :y-gap="8">
        <n-gi :id="result['股票代码']+'_gi'" v-for="result in sortedResults" style="margin-left: 2px;">
          <stock-card :data-sort="result.sort" :id="result['股票代码']" :data-code="result['股票代码']" :bordered="true"
                      :title="result['股票名称']">
            <n-grid :cols="1" :y-gap="6">
              <n-gi>
                <n-text :type="result.type">
                  <n-number-animation :duration="1000" :precision="2" :from="result['上次当前价格']"
                                      :to="Number(result['当前价格'])"/>
                  <n-tag size="small" :type="result.type" :bordered="false" v-if="result['盘前盘后']>0">
                    ({{ result['盘前盘后'] }} {{ result['盘前盘后涨跌幅'] }}%)
                  </n-tag>
                </n-text>
                <n-text style="padding-left: 10px;" :type="result.type">
                  <n-number-animation :duration="1000" :precision="3" :from="0" :to="result.changePercent"/>
                  %
                </n-text>&nbsp;
                <n-text size="small" v-if="result.costVolume>0" :type="result.type">
                  <n-number-animation :duration="1000" :precision="2" :from="0" :to="result.profitAmountToday"/>
                </n-text>
              </n-gi>
            </n-grid>
            <n-grid :cols="2" :y-gap="4" :x-gap="4">
              <n-gi>
                <n-text :type="'info'">{{ "最高 " + result["今日最高价"] + " " + result.highRate }}%</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "最低 " + result["今日最低价"] + " " + result.lowRate }}%</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "昨收 " + result["昨日收盘价"] }}</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "今开 " + result["今日开盘价"] }}</n-text>
              </n-gi>
            </n-grid>
            <n-collapse accordion v-if="result['买一报价']>0">
              <n-collapse-item title="盘口" name="1" v-if="result['买一报价']>0">
                <template #header-extra>
                  <n-flex justify="space-between">
                    <n-text :type="'info'">{{ "买一 " + result["买一报价"] + '(' + result["买一申报"] + ")" }}</n-text>
                    <n-text :type="'info'">{{ "卖一 " + result["卖一报价"] + '(' + result["卖一申报"] + ")" }}</n-text>
                  </n-flex>
                </template>
                <n-grid :cols="2" :y-gap="4" :x-gap="4">
                  <n-gi v-if="result['买一报价']>0">
                    <n-text :type="'info'">{{ "买一 " + result["买一报价"] + '(' + result["买一申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖一报价']>0">
                    <n-text :type="'info'">{{ "卖一 " + result["卖一报价"] + '(' + result["卖一申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买二报价']>0">
                    <n-text :type="'info'">{{ "买二 " + result["买二报价"] + '(' + result["买二申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖二报价']>0">
                    <n-text :type="'info'">{{ "卖二 " + result["卖二报价"] + '(' + result["卖二申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买三报价']>0">
                    <n-text :type="'info'">{{ "买三 " + result["买三报价"] + '(' + result["买三申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖三报价']>0">
                    <n-text :type="'info'">{{ "买三 " + result["卖三报价"] + '(' + result["卖三申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买四报价']>0">
                    <n-text :type="'info'">{{ "买四 " + result["买四报价"] + '(' + result["买四申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖四报价']>0">
                    <n-text :type="'info'">{{ "卖四 " + result["卖四报价"] + '(' + result["卖四申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买五报价']>0">
                    <n-text :type="'info'">{{ "买五 " + result["买五报价"] + '(' + result["买五申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖五报价']>0">
                    <n-text :type="'info'">{{ "卖五 " + result["卖五报价"] + '(' + result["卖五申报"] + ")" }}</n-text>
                  </n-gi>
                </n-grid>
              </n-collapse-item>
            </n-collapse>
            <template #header-extra>

              <n-tag size="small" :bordered="false">{{ result['股票代码'] }}</n-tag>&nbsp;
              <stock-button size="tiny" secondary type="primary"
                        @click="removeMonitor(result['股票代码'],result['股票名称'],result.key)">
                取消关注
              </stock-button>&nbsp;

              <span class="ai-btn-wrapper" v-if="data.openAiEnable">
                 <n-tooltip trigger="hover">
                  <template #trigger>
                    <n-button text style="font-size: 18px" type="warning" @click="aiCheckStock(result['股票名称'],result['股票代码'])">
                      <n-icon :component="Analytics" />
                    </n-button>
                  </template>
                  AI分析
                </n-tooltip>
              </span>
              <span class="ai-btn-wrapper" v-if="data.openAiEnable">
                 <n-tooltip trigger="hover">
                  <template #trigger>
                    <n-button text style="font-size: 18px" type="info" @click="openStockAiChat(result['股票名称'],result['股票代码'])">
                      <n-icon :component="ChatboxEllipses" />
                    </n-button>
                  </template>
                  AI对话
                </n-tooltip>
              </span>&nbsp;
            </template>
            <template #footer>
              <n-flex justify="center">
                <n-text :type="'info'">{{ result["日期"] + " " + result["时间"] }}</n-text>
                <n-tag size="small" v-if="result.volume>0" :type="result.profitType">{{ result.volume + "股" }}</n-tag>
                <n-tag size="small" v-if="result.costPrice>0" :type="result.profitType">
                  {{
                    "成本:" + result.costPrice + "*" + result.costVolume + " " + result.profit + "%" + " ( " + result.profitAmount + " ¥ )"
                  }}
                </n-tag>
              </n-flex>
            </template>
            <template #action>
              <n-flex justify="left">
                <stock-button size="tiny" type="warning" @click="setStock(result['股票代码'],result['股票名称'])"> 成本
                </stock-button>
                <stock-button size="tiny" type="error"
                          @click="showFenshi(result['股票代码'],result['股票名称'],result.changePercent)"> 分时
                </stock-button>
                <stock-button size="tiny" type="error" @click="showK(result['股票代码'],result['股票名称'])"> 日K</stock-button>
                <stock-button size="tiny" type="error" @click="showWeeklyK(result['股票代码'],result['股票名称'])"> 周K</stock-button>
                <stock-button size="tiny" type="error" v-if="result['买一报价']>0"
                          @click="showMoney(result['股票代码'],result['股票名称'])"> 资金
                </stock-button>
                <stock-button size="tiny" type="success" @click="search(result['股票代码'],result['股票名称'])"> 详情
                </stock-button>
                <stock-button v-if="result['买一报价']>0" size="tiny" type="success"
                          @click="searchNotice(result['股票代码'])"> 公告
                </stock-button>
                <stock-button v-if="result['买一报价']>0" size="tiny" type="success"
                          @click="searchStockReport(result['股票代码'])"> 研报
                </stock-button>
                <n-flex justify="right">
                  <n-dropdown trigger="click" :options="groupList" key-field="ID" label-field="name"
                              @select="(groupId) => AddStockGroupInfo(groupId,result['股票代码'],result['股票名称'])">
                    <stock-button type="warning" size="tiny" @click="checkGroups">设置分组</stock-button>
                  </n-dropdown>
                </n-flex>
              </n-flex>
            </template>
          </stock-card>
        </n-gi>
      </n-grid>
    </a-tab-pane>
    <a-tab-pane v-for="group in groupList" :key="String(group.ID)" :tab="group.name">
      <n-grid :x-gap="8" :cols="watchlistColumns" :y-gap="8">
        <n-gi :id="result['股票代码']+'_gi'" v-for="result in groupResults" style="margin-left: 2px;">
          <stock-card :data-sort="result.sort" :id="result['股票代码']" :data-code="result['股票代码']" :bordered="true"
                      :title="result['股票名称']">
            <n-grid :cols="12" :y-gap="6">
              <n-gi :span="6">
                <n-text :type="result.type">
                  <n-number-animation :duration="1000" :precision="2" :from="result['上次当前价格']"
                                      :to="Number(result['当前价格'])"/>
                  <n-tag size="small" :type="result.type" :bordered="false" v-if="result['盘前盘后']>0">
                    ({{ result['盘前盘后'] }} {{ result['盘前盘后涨跌幅'] }}%)
                  </n-tag>
                </n-text>
                <n-text style="padding-left: 10px;" :type="result.type">
                  <n-number-animation :duration="1000" :precision="3" :from="0" :to="result.changePercent"/>
                  %
                </n-text>&nbsp;
                <n-text size="small" v-if="result.costVolume>0" :type="result.type">
                  <n-number-animation :duration="1000" :precision="2" :from="0" :to="result.profitAmountToday"/>
                </n-text>
              </n-gi>
              <n-gi :span="6">
                <stock-spark-line :last-price="Number(result['当前价格'])" :open-price="Number(result['昨日收盘价'])"
                                  :stock-code="result['股票代码']" :stock-name="result['股票名称']"></stock-spark-line>
              </n-gi>
            </n-grid>
            <n-grid :cols="2" :y-gap="4" :x-gap="4">
              <n-gi>
                <n-text :type="'info'">{{ "最高 " + result["今日最高价"] + " " + result.highRate }}%</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "最低 " + result["今日最低价"] + " " + result.lowRate }}%</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "昨收 " + result["昨日收盘价"] }}</n-text>
              </n-gi>
              <n-gi>
                <n-text :type="'info'">{{ "今开 " + result["今日开盘价"] }}</n-text>
              </n-gi>
            </n-grid>
            <n-collapse accordion v-if="result['买一报价']>0">
              <n-collapse-item title="盘口" name="1" v-if="result['买一报价']>0">
                <template #header-extra>
                  <n-flex justify="space-between">
                    <n-text :type="'info'">{{ "买一 " + result["买一报价"] + '(' + result["买一申报"] + ")" }}</n-text>
                    <n-text :type="'info'">{{ "卖一 " + result["卖一报价"] + '(' + result["卖一申报"] + ")" }}</n-text>
                  </n-flex>
                </template>
                <n-grid :cols="2" :y-gap="4" :x-gap="4">
                  <n-gi v-if="result['买一报价']>0">
                    <n-text :type="'info'">{{ "买一 " + result["买一报价"] + '(' + result["买一申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖一报价']>0">
                    <n-text :type="'info'">{{ "卖一 " + result["卖一报价"] + '(' + result["卖一申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买二报价']>0">
                    <n-text :type="'info'">{{ "买二 " + result["买二报价"] + '(' + result["买二申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖二报价']>0">
                    <n-text :type="'info'">{{ "卖二 " + result["卖二报价"] + '(' + result["卖二申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买三报价']>0">
                    <n-text :type="'info'">{{ "买三 " + result["买三报价"] + '(' + result["买三申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖三报价']>0">
                    <n-text :type="'info'">{{ "买三 " + result["卖三报价"] + '(' + result["卖三申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买四报价']>0">
                    <n-text :type="'info'">{{ "买四 " + result["买四报价"] + '(' + result["买四申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖四报价']>0">
                    <n-text :type="'info'">{{ "卖四 " + result["卖四报价"] + '(' + result["卖四申报"] + ")" }}</n-text>
                  </n-gi>

                  <n-gi v-if="result['买五报价']>0">
                    <n-text :type="'info'">{{ "买五 " + result["买五报价"] + '(' + result["买五申报"] + ")" }}</n-text>
                  </n-gi>
                  <n-gi v-if="result['卖五报价']>0">
                    <n-text :type="'info'">{{ "卖五 " + result["卖五报价"] + '(' + result["卖五申报"] + ")" }}</n-text>
                  </n-gi>
                </n-grid>
              </n-collapse-item>
            </n-collapse>
            <template #header-extra>

              <n-tag size="small" :bordered="false">{{ result['股票代码'] }}</n-tag>&nbsp;
              <stock-button size="tiny" secondary type="primary"
                        @click="removeMonitor(result['股票代码'],result['股票名称'],result.key)">
                取消关注
              </stock-button>&nbsp;

              <span class="ai-btn-wrapper" v-if="data.openAiEnable">
                <n-tooltip trigger="hover">
                  <template #trigger>
                    <n-button text style="font-size: 18px" type="warning" @click="aiCheckStock(result['股票名称'],result['股票代码'])">
                      <n-icon :component="Analytics" />
                    </n-button>
                  </template>
                  AI分析
                </n-tooltip>
              </span>
              <stock-button secondary type="error" size="tiny"
                        @click="delStockGroup(result['股票代码'],result['股票名称'],group.ID)">移出分组
              </stock-button>
            </template>
            <template #footer>
              <n-flex justify="center">
                <n-text :type="'info'">{{ result["日期"] + " " + result["时间"] }}</n-text>
                <n-tag size="small" v-if="result.volume>0" :type="result.profitType">{{ result.volume + "股" }}</n-tag>
                <n-tag size="small" v-if="result.costPrice>0" :type="result.profitType">
                  {{
                    "成本:" + result.costPrice + "*" + result.costVolume + " " + result.profit + "%" + " ( " + result.profitAmount + " ¥ )"
                  }}
                </n-tag>
              </n-flex>
            </template>
            <template #action>
              <n-flex justify="left">
                <stock-button size="tiny" type="warning" @click="setStock(result['股票代码'],result['股票名称'])"> 成本
                </stock-button>
                <stock-button size="tiny" type="error"
                          @click="showFenshi(result['股票代码'],result['股票名称'],result.changePercent)"> 分时
                </stock-button>
                <stock-button size="tiny" type="error" @click="showK(result['股票代码'],result['股票名称'])"> 日K</stock-button>
                <stock-button size="tiny" type="error" @click="showWeeklyK(result['股票代码'],result['股票名称'])"> 周K</stock-button>
                <stock-button size="tiny" type="error" v-if="result['买一报价']>0"
                          @click="showMoney(result['股票代码'],result['股票名称'])"> 资金
                </stock-button>
                <stock-button size="tiny" type="success" @click="search(result['股票代码'],result['股票名称'])"> 详情
                </stock-button>
                <stock-button v-if="result['买一报价']>0" size="tiny" type="success"
                          @click="searchNotice(result['股票代码'])"> 公告
                </stock-button>
                <stock-button v-if="result['买一报价']>0" size="tiny" type="success"
                          @click="searchStockReport(result['股票代码'])"> 研报
                </stock-button>
                <n-flex justify="right">
                  <n-dropdown trigger="click" :options="groupList" key-field="ID" label-field="name"
                              @select="(groupId) => AddStockGroupInfo(groupId,result['股票代码'],result['股票名称'])">
                    <stock-button type="warning" size="tiny" @click="checkGroups">设置分组</stock-button>
                  </n-dropdown>
                </n-flex>
              </n-flex>
            </template>
          </stock-card>
        </n-gi>
      </n-grid>
    </a-tab-pane>
  </a-tabs>

  <teleport to="#app-menu-card-toolbar">
    <div class="bottom-toolbar">
      <!--    <n-card :bordered="false">-->
      <n-input-group>
        <!--        <stock-button  type="error" @click="addBTN=!addBTN" > <n-icon :component="Search"/>&nbsp;<n-text  v-if="addBTN">隐藏</n-text></stock-button>-->

        <AutoComplete v-model:value="data.name" v-if="addBTN"
                         class="search-autocomplete"
                         :options="options"
                         placeholder="股票指数名称/代码/弹幕"
                         allow-clear @search="getStockList" @select="onSelect"/>

        <n-popover trigger="manual" :show="showPopover">
          <template #trigger>
            <stock-button type="primary" @click="AddStock" v-if="addBTN">
              <n-icon :component="Add"/> &nbsp;关注
            </stock-button>
          </template>
          <span>输入股票名称/代码关键词开始吧~~~</span>
        </n-popover>

        <stock-button type="info" @click="SendDanmu" v-if="data.enableDanmu">
          <n-icon :component="ChatboxOutline"/> &nbsp;发送弹幕
        </stock-button>
      </n-input-group>
      <!--    </n-card>-->
    </div>
  </teleport>
  <n-modal transform-origin="center" size="small" v-model:show="modalShow" :title="formModel.name" style="width: min(90vw, 400px)"
           :preset="'card'">
    <n-form :model="formModel" :rules="{
              costPrice: { required: true, message: '请输入成本'},
              volume: { required: true, message: '请输入数量'},
              alarm:{required: true, message: '涨跌报警值'} ,
              alarmPrice: { required: true, message: '请输入报警价格'},
              sort: { required: true, message: '请输入排序值'},
            }" label-placement="left" label-width="80px">
      <n-form-item label="股票成本" path="costPrice">
        <n-input-number v-model:value="formModel.costPrice" min="0" placeholder="请输入股票成本">
          <template #suffix>
            {{ formModel.code.indexOf("hk") >= 0 ? "HK$" : "¥" }}
          </template>
        </n-input-number>
      </n-form-item>
      <n-form-item label="股票数量" path="volume">
        <n-input-number v-model:value="formModel.volume" min="0" step="100" placeholder="请输入股票数量">
          <template #suffix>
            股
          </template>
        </n-input-number>
      </n-form-item>
      <n-form-item label="开启提醒" path="enableAlarm">
        <n-switch v-model:value="formModel.enableAlarm"/>
      </n-form-item>
      <n-form-item label="涨跌提醒" path="alarm">
        <n-input-number v-model:value="formModel.alarm" min="0" placeholder="请输入涨跌报警值(%)">
          <template #suffix>
            %
          </template>
        </n-input-number>
      </n-form-item>
      <n-form-item label="股价提醒" path="alarmPrice">
        <n-input-number v-model:value="formModel.alarmPrice" min="0" placeholder="请输入股价报警值(¥)">
          <template #suffix>
            {{ formModel.code.indexOf("hk") >= 0 ? "HK$" : "¥" }}
          </template>
        </n-input-number>
      </n-form-item>
      <n-form-item label="股票排序" path="sort">
        <n-input-number v-model:value="formModel.sort" min="0" placeholder="请输入股价排序值">
        </n-input-number>
      </n-form-item>
      <n-form-item label="AI cron" path="cron">
        <n-space align="center" style="width: 100%; gap: 8px;">
          <n-input
            v-model:value="formModel.cron"
            placeholder="请输入cron表达式, 可输入@every 1m/@every 1h"
            style="flex: 1"
            clearable
          />
          <n-dropdown
            trigger="click"
            placement="bottom-end"
            :options="cronDropdownOptions"
            @select="applyCronPreset"
          >
            <n-button size="tiny" type="info">常用频率</n-button>
          </n-dropdown>
          <n-button size="tiny" type="default" @click="formModel.cron = ''">清除</n-button>
        </n-space>
      </n-form-item>
    </n-form>
    <template #footer>
      <stock-button type="primary"
                @click="updateCostPriceAndVolumeNew(formModel.code,formModel.costPrice,formModel.volume,formModel.alarm,formModel)">
        保存
      </stock-button>
    </template>
  </n-modal>

  <n-modal v-model:show="addTabPane" title="添加分组" style="width: min(90vw, 400px); text-align: left" :preset="'card'">
    <n-form
        :model="addTabModel"
        size="medium"
        label-placement="left"
    >
      <n-grid :cols="2">
        <n-form-item-gi label="分组名称:" path="name" :span="5">
          <n-input v-model:value="addTabModel.name" style="width: 100%" placeholder="请输入分组名称"/>
        </n-form-item-gi>
        <n-form-item-gi label="分组排序:" path="sort" :span="5">
          <n-input-number v-model:value="addTabModel.sort" style="width: 100%" min="0"
                          placeholder="请输入分组排序值"></n-input-number>
        </n-form-item-gi>
      </n-grid>
    </n-form>
    <template #footer>
      <n-flex justify="end">
        <stock-button type="primary" @click="saveTabPane">
          保存
        </stock-button>
        <stock-button type="warning" @click="addTabPane=false">
          取消
        </stock-button>
      </n-flex>
    </template>
  </n-modal>
  <n-modal v-model:show="modalShow2" :title="data.name+' '+ data.changePercent+'%'" style="width: min(90vw, 1000px)"
           :preset="'card'" @after-enter="handleFeishi" @after-leave="clearFeishi">
    <!--    <n-image :src="data.fenshiURL" />-->
    <div ref="kLineChartRef2" style="width: 100%; max-width: 1000px; height: min(60vh, 500px);"></div>
  </n-modal>
  <n-modal v-model:show="modalShow3" :title="data.name + (data.kType === 'week' ? ' [周K]' : ' [日K]')" style="width: min(90vw, 1000px)" :preset="'card'"
           @after-enter="handleKLine">
    <!--    <n-image :src="data.kURL" />-->
    <div ref="kLineChartRef" style="width: 100%; max-width: 1000px; height: min(60vh, 500px);"></div>
  </n-modal>

  <n-modal transform-origin="center" v-model:show="modalShow4" preset="card" style="width: min(90vw, 800px);"
           :title="'['+data.name+']AI分析'">
    <n-spin size="small" :show="data.loading">
      <MdEditor v-if="enableEditor" :toolbars="toolbars" ref="mdEditorRef" style="height: 440px;text-align: left"
                :modelValue="data.airesult" :theme="theme">
        <template #defToolbars>
          <ExportPDF :file-name="data.name+'['+data.code+']AI分析报告'" style="text-align: left"
                     :modelValue="data.airesult" @onProgress="handleProgress"/>
        </template>
      </MdEditor>
      <MdPreview v-if="!enableEditor" ref="mdPreviewRef" style="height: 440px;text-align: left"
                 :modelValue="data.airesult" :theme="theme"/>
    </n-spin>
    <template #footer>
      <n-flex justify="space-between" ref="tipsRef">
        <n-text type="info" v-if="data.time">
          <n-tag v-if="data.modelName" type="warning" round :title="data.chatId" :bordered="false">
            {{ data.modelName }}
          </n-tag>
          {{ data.time }}
        </n-text>
        <n-text type="error">*AI分析结果仅供参考，请以实际行情为准。投资需谨慎，风险自担。</n-text>
      </n-flex>
    </template>
    <template #action>
      <n-flex justify="left" style="margin-bottom: 10px">
        <n-switch v-model:value="enableTools" :round="false">
          <template #checked>
            启用AI函数工具调用
          </template>
          <template #unchecked>
            不启用AI函数工具调用
          </template>
        </n-switch>
        <n-gradient-text type="error" style="margin-left: 10px">
          *AI函数工具调用可以增强AI获取数据的能力,但会消耗更多tokens。
        </n-gradient-text>
      </n-flex>
      <n-flex justify="space-between" style="margin-bottom: 10px">
        <n-select style="width: 31%" v-model:value="data.aiConfigId" label-field="name" value-field="ID"
                  :options="aiConfigs" placeholder="请选择AI模型服务配置"/>
        <n-select style="width: 31%" v-model:value="data.sysPromptId" label-field="name" value-field="ID"
                  :options="sysPromptOptions" placeholder="请选择系统提示词"/>
        <n-select style="width: 31%" v-model:value="data.question" label-field="name" value-field="content"
                  :options="userPromptOptions" placeholder="请选择用户提示词"/>
      </n-flex>
      <n-flex justify="right">
        <n-mention v-model:value="data.question" style="text-align: left" clearable
                   type="textarea"
                   prefix="{"
                   :options="mentionOptions"
                   :show-count="true"
                   placeholder="请输入您的问题:例如{{stockName}}[{{stockCode}}]分析和总结"
                   :autosize="{
              minRows: 2,
              maxRows: 5
            }"
        />
        <!--        <stock-button size="tiny" type="error" @click="enableEditor=!enableEditor">编辑/预览</stock-button>-->
        <stock-button size="tiny" type="warning" @click="aiReCheckStock(data.name,data.code)">开始AI分析</stock-button>
        <stock-button size="tiny" type="info" @click="sendAiResultToDingding(data.name,data.code)">发送到钉钉</stock-button>
        <stock-button size="tiny" type="success" @click="copyToClipboard">复制到剪切板</stock-button>
        <stock-button size="tiny" type="primary" @click="saveAsMarkdown">保存为Markdown文件</stock-button>
        <stock-button size="tiny" type="primary" @click="saveAsWord">保存为Word文件</stock-button>
        <stock-button size="tiny" type="error" @click="share(data.code,data.name)">分享到项目社区</stock-button>
      </n-flex>
    </template>
  </n-modal>
  <n-modal v-model:show="modalShow5" :title="data.name+'资金趋势'" style="width: min(90vw, 1000px)" :preset="'card'">
    <money-trend :code="data.code" :name="data.name" :days="360" :dark-theme="data.darkTheme"
                 :chart-height="500"></money-trend>
  </n-modal>
  <n-modal transform-origin="center" v-model:show="aiChatModalVisible" preset="card"
           style="width: min(90vw, 960px); max-height: 90vh;" :title="'[' + (aiChatStockName || '股票') + '] AI对话'">
    <n-spin size="medium" :show="aiChatContextLoading">
      <div class="ai-chat-panel">
        <div class="ai-chat-context">
          <div class="ai-chat-context-collapse">
            <div
              class="ai-chat-context-header"
              role="button"
              tabindex="0"
              :aria-expanded="aiContextExpanded"
              @click="toggleAiContext"
              @keyup.enter.prevent="toggleAiContext"
              @keyup.space.prevent="toggleAiContext"
            >
              <n-flex justify="space-between" align="center">
                <div>
                  <n-text strong>AI上下文</n-text>
                  <n-text type="info" size="small">已将周K/分时/公告整合为系统提示词</n-text>
                </div>
                <n-icon :component="aiContextExpanded ? CaretUp : CaretDown" />
              </n-flex>
            </div>
            <div class="ai-chat-context-body" v-show="aiContextExpanded">
              <div class="ai-chat-context-item">
                <n-text strong>系统提示词</n-text>
                <pre v-if="aiChatContext.systemPrompt">{{ aiChatContext.systemPrompt }}</pre>
                <n-text v-else type="info">未获取到系统提示词</n-text>
              </div>
              <div class="ai-chat-context-item" v-if="aiChatContext.minuteSummary">
                <n-text strong>分时摘要</n-text>
                <n-text>{{ aiChatContext.minuteSummary }}</n-text>
              </div>
              <div class="ai-chat-context-item" v-if="aiChatContext.weeklyK">
                <n-text strong>周K数据（最近 8 周）</n-text>
                <pre>{{ aiChatContext.weeklyK }}</pre>
              </div>
              <div class="ai-chat-context-item" v-if="aiChatAnnouncements.length">
                <n-text strong>近两个月公告</n-text>
                <div v-for="ann in aiChatAnnouncements" :key="ann.Title + ann.PublishTime" class="ai-chat-announcement">
                  <div class="ai-chat-announcement-title">
                    <n-text>{{ ann.Title }}</n-text>
                    <n-tag size="tiny" type="info" v-if="ann.PublishTime">{{ ann.PublishTime }}</n-tag>
                  </div>
                  <n-text size="small" :class="{ 'ai-chat-no-margin': !ann.Content }">{{ ann.Content }}</n-text>
                  <a v-if="ann.SourceURL" :href="ann.SourceURL" target="_blank" rel="noreferrer">来源</a>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="ai-chat-divider">对话记录</div>
        <div class="ai-chat-wrapper">
          <div class="ai-chat-list">
            <BubbleList
                ref="aiChatRef"
                :items="aiChatBubbleItems"
                :roles="aiChatBubbleRoles"
                :auto-scroll="true"
                style="height: 100%;"
            >
              <template #message="{ item }">
                <div v-if="item.role === 'assistant'" class="ai-chat-message">
                  <div v-if="item.content?.reasoning" class="ai-chat-reasoning">{{ item.content.reasoning }}</div>
                  <div v-if="item.content?.text" class="ai-chat-content" v-html="renderAiChatMarkdown(item.content.text)"></div>
                </div>
                <div v-else class="ai-chat-message" v-html="renderAiChatMarkdown(item.content)"></div>
              </template>
            </BubbleList>
          </div>
          <div class="ai-chat-input">
            <Sender
                :key="aiChatSenderKey"
                v-model:value="aiChatInput"
                class="ai-chat-sender"
                :auto-size="{ minRows: 2, maxRows: 6 }"
                :disabled="aiChatContextLoading || aiChatIsStreamLoad"
                :loading="aiChatLoading"
                :onChange="(value) => { aiChatInput = value }"
                :onSubmit="handleAiChatSubmit"
            />
          </div>
        </div>
      </div>
    </n-spin>
    <template #action>
      <n-flex align="center" style="gap: 12px; flex-wrap: wrap;">
        <n-select
            v-model:value="data.aiConfigId"
            style="width: min(50vw, 280px)"
            label-field="name"
            value-field="ID"
            :options="aiConfigs"
            placeholder="AI模型服务配置"
        />
        <n-switch v-model:value="enableTools" :round="false">
          <template #checked>
            启用AI工具
          </template>
          <template #unchecked>
            不启用AI工具
          </template>
        </n-switch>
      </n-flex>
    </template>
    <template #footer>
      <n-text type="info" size="small">* AI观点仅供参考，不构成投资建议，最终决策请自行确认。</n-text>
    </template>
  </n-modal>
  </div>
</template>

<style scoped>
.md-editor-preview h3 {
  text-align: center !important;
}

.md-editor-preview p {
  text-align: left !important;
}

/* 添加闪烁效果的CSS类 */
.blink-border {
  animation: blink-border 1s linear infinite;
  border: 4px solid transparent;
}

@keyframes blink-border {
  0% {
    border-color: red;
  }
  50% {
    border-color: transparent;
  }
  100% {
    border-color: red;
  }
}

/* 所有标签的通用样式 */
:deep(.ant-tabs-nav .ant-tabs-tab) {
  position: relative;
  cursor: pointer;
}

/* 可拖拽标签的样式 */
:deep(.ant-tabs-nav .ant-tabs-tab[draggable="true"]) {
  user-select: none;
  cursor: move;
}

.tab-drag-over {
  background-color: #e6f7ff !important;
  border: 2px dashed #1890ff !important;
  transform: scale(1.02);
  transition: all 0.2s ease;
  z-index: 10;
}

.tab-drag-over::after {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: -1;
}

.tab-dragging {
  opacity: 0.5;
}

.stock-dark-mode-wrapper {
  background-color: var(--n-color-fill-3) !important;
}

.stock-dark-mode-wrapper :deep(.ant-card) {
  background-color: var(--n-color-surface) !important;
  color: var(--n-text-color-1);
}

.stock-dark-mode-wrapper :deep(.ant-card-body) {
  background-color: transparent !important;
}

.stock-dark-mode-wrapper :deep(.n-tabs-card) {
  background-color: var(--n-color-surface) !important;
}

/* AI Button Styles */
:deep(.ai-btn-wrapper) {
  display: inline-block;
  margin-right: 8px;
  vertical-align: middle;
}


.stock-card-action-wrapper {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
  justify-content: flex-start;
  margin-top: 0.75rem;
}

.stock-card-footer-wrapper {
  margin-top: 0.75rem;
}

.stock-card-header-extra {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.bottom-toolbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
  width: min(360px, 100%);
  margin-left: auto;
  justify-content: flex-end;
}

.search-autocomplete {
  width: 200px;
}

@media (max-width: 768px) {
  .search-autocomplete {
    flex: 1;
    min-width: 150px;
  }
  .bottom-toolbar {
    width: 100%;
    justify-content: flex-end;
  }
}

@media (max-width: 480px) {
.bottom-toolbar {
  justify-content: center;
}
}
.ai-chat-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 80vh;
}
.ai-chat-context {
  max-height: 280px;
  overflow: auto;
  padding: 0;
  border: none;
  background: transparent;
}
.ai-chat-context-collapse {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.ai-chat-context-header {
  cursor: pointer;
  border: none;
  border-radius: 12px;
  padding: 12px 16px;
  background: var(--n-color-surface, #fff);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  transition: all 0.3s ease;
}
.ai-chat-context-header:hover {
  background: var(--n-color-surface, #fff);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}
.ai-chat-context-body {
  border: none;
  border-radius: 12px;
  padding: 16px;
  background: var(--n-color-surface, #fff);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  display: flex;
  flex-direction: column;
}
.ai-chat-context-item {
  margin-top: 8px;
}
.ai-chat-context-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.ai-chat-context pre {
  max-height: 120px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  background: transparent;
  padding: 8px 0;
  margin: 0;
}
.ai-chat-announcement {
  border-top: 1px dashed var(--n-color-border, rgba(0, 0, 0, 0.12));
  padding-top: 8px;
  margin-top: 8px;
}
.ai-chat-announcement-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}
.ai-chat-divider {
  font-size: 12px;
  color: var(--n-text-color-3, #8c8c8c);
  padding: 4px 0;
}
.ai-chat-wrapper {
  display: flex;
  flex-direction: column;
  flex: 1;
  border: none;
  border-radius: 16px;
  overflow: hidden;
  background: var(--n-color-surface, #fff);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.05);
}
.ai-chat-list {
  flex: 1;
  overflow: auto;
  padding: 12px;
}
.ai-chat-input {
  border-top: 1px solid rgba(0, 0, 0, 0.03);
  padding: 16px;
  background: linear-gradient(to bottom, rgba(255,255,255,0.5), rgba(255,255,255,0.8));
}
.ai-chat-sender {
  width: 100%;
}
.ai-chat-no-margin {
  margin-bottom: 0;
}
.ai-chat-message {
  display: flex;
  flex-direction: column;
  gap: 6px;
  white-space: pre-wrap;
  word-break: break-word;
}
.ai-chat-reasoning {
  font-size: 12px;
  color: rgba(0, 0, 0, 0.65);
  background: rgba(0, 0, 0, 0.04);
  padding: 6px 8px;
  border-radius: 6px;
}
.ai-chat-wrapper :deep(.ant-bubble) {
  justify-content: flex-start;
}
.ai-chat-wrapper :deep(.ant-bubble-end) {
  justify-content: flex-end;
}
.ai-chat-wrapper :deep(.ant-bubble-content) {
  text-align: left;
  white-space: pre-wrap;
}
.ai-chat-wrapper :deep(.ai-chat-content table) {
  width: 100%;
  border-collapse: collapse;
  margin: 8px 0;
}
.ai-chat-wrapper :deep(.ai-chat-content th),
.ai-chat-wrapper :deep(.ai-chat-content td) {
  border: 1px solid rgba(0, 0, 0, 0.12);
  padding: 6px 8px;
  text-align: left;
}
.ai-chat-wrapper :deep(.ai-chat-content h1),
.ai-chat-wrapper :deep(.ai-chat-content h2),
.ai-chat-wrapper :deep(.ai-chat-content h3) {
  margin: 8px 0 6px;
}
.ai-chat-wrapper :deep(.ai-chat-content p) {
  margin: 6px 0;
}
.ai-chat-wrapper :deep(.ai-chat-content ul),
.ai-chat-wrapper :deep(.ai-chat-content ol) {
  margin: 6px 0 6px 18px;
}
</style>
