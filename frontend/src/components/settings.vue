<script setup>
import {onBeforeUnmount, onMounted, ref} from "vue";
import {
  AddPrompt, DelPrompt,
  ExportConfig,
  GetConfig,
  GetPromptTemplates,
  SendDingDingMessageByType,
  UpdateConfig
} from "../../wailsjs/go/main/App";
import {useMessage} from "naive-ui";
import {data} from "../../wailsjs/go/models";
import {EventsEmit} from "../../wailsjs/runtime";
import {prefersDark} from "../composables/colorScheme";
import {
  Form,
  Input,
  Switch,
  InputNumber,
  Divider,
  Space,
  Button,
  Tag,
  Row,
  Col,
  Card,
  Modal,
  Select,
  Radio
} from "ant-design-vue";

const message = useMessage()
const FormItem = Form.Item
const TextArea = Input.TextArea

const formRef = ref(null)
const formValue = ref({
  ID: 1,
  tushareToken: '',
  dingPush: {
    enable: false,
    dingRobot: ''
  },
  wechatPush: {
    enable: false,
    appId: '',
    appSecret: '',
    token: '',
    encodingAESKey: ''
  },
  localPush: {
    enable: true,
  },
  updateBasicInfoOnStart: false,
  refreshInterval: 1,
  openAI: {
    enable: false,
    aiConfigs: [], // AI配置列表
    prompt: "",
    questionTemplate: "{{stockName}}分析和总结",
    crawlTimeOut: 30,
    kDays: 30,
  },
  enableDanmu: false,
  enableNews: false,
  themeMode: 'auto',
  enableFund: false,
  enablePushNews: false,
  enableOnlyPushRedNews: false,
  httpProxy:"",
  httpProxyEnabled:false,
  enableAgent: false,
  qgqpBId: '',
  dailySummaryEnable: false,
  dailySummaryTime: '10:00',
  dingSignatureEnable: false,
  dingRobotSecret: '',
})

// 添加一个新的AI配置到列表
function addAiConfig() {
  formValue.value.openAI.aiConfigs.push(new data.AIConfig({
    name: '',
    baseUrl: 'https://api.deepseek.com',
    apiKey: '',
    modelName: 'deepseek-chat',
    temperature: 0.1,
    maxTokens: 1024,
    timeOut: 60,
  }));
}

// 从列表中移除一个AI配置
function removeAiConfig(index) {
  const originalCount = formValue.value.openAI.aiConfigs.length;
  // 使用filter创建新数组确保响应式更新
  formValue.value.openAI.aiConfigs = formValue.value.openAI.aiConfigs.filter((_, i) => i !== index);
}


const promptTemplates = ref([])
onMounted(() => {
  GetConfig().then(res => {
    formValue.value.ID = res.ID
    formValue.value.tushareToken = res.tushareToken
    formValue.value.dingPush = {
      enable: res.dingPushEnable,
      dingRobot: res.dingRobot
    }
    formValue.value.wechatPush = {
      enable: res.weChatPushEnable,
      appId: res.weChatAppID,
      appSecret: res.weChatAppSecret,
      token: res.weChatToken,
      encodingAESKey: res.weChatEncodingAESKey
    }
    formValue.value.localPush = {
      enable: res.localPushEnable,
    }
    formValue.value.updateBasicInfoOnStart = res.updateBasicInfoOnStart
    formValue.value.refreshInterval = res.refreshInterval
    // 加载AI配置
    formValue.value.openAI = {
      enable: res.openAiEnable,
      aiConfigs: res.aiConfigs || [],
      prompt: res.prompt,
      questionTemplate: res.questionTemplate ? res.questionTemplate : '{{stockName}}分析和总结',
      crawlTimeOut: res.crawlTimeOut,
      kDays: res.kDays,
    }


    formValue.value.enableDanmu = res.enableDanmu
    formValue.value.enableNews = res.enableNews
    formValue.value.themeMode = res.themeMode || 'auto'
    formValue.value.enableFund = res.enableFund
    formValue.value.enablePushNews = res.enablePushNews
    formValue.value.enableOnlyPushRedNews = res.enableOnlyPushRedNews
    formValue.value.httpProxy=res.httpProxy;
    formValue.value.httpProxyEnabled=res.httpProxyEnabled;
    formValue.value.enableAgent = res.enableAgent;
    formValue.value.dailySummaryEnable = res.dailySummaryEnable;
    formValue.value.dailySummaryTime = res.dailySummaryTime || '10:00';
    formValue.value.qgqpBId = res.qgqpBId;
    formValue.value.dingSignatureEnable = res.dingRobotSignature || false;
    formValue.value.dingRobotSecret = res.dingRobotSecret || '';

  })

  GetPromptTemplates("", "").then(res => {
    promptTemplates.value = res
  })
})
onBeforeUnmount(() => {
  message.destroyAll()
})

function saveConfig() {
  console.log('开始保存设置', formValue.value);
  const actualDarkTheme = formValue.value.themeMode === 'night'
    ? true
    : formValue.value.themeMode === 'day'
      ? false
      : prefersDark.value;
  // 构建配置时，包含aiConfigs列表
  let config = new data.SettingConfig({
    ID: formValue.value.ID,
    dingPushEnable: formValue.value.dingPush.enable,
    dingRobot: formValue.value.dingPush.dingRobot,
    dingRobotSignature: formValue.value.dingSignatureEnable,
    dingRobotSecret: formValue.value.dingRobotSecret,
    weChatPushEnable: formValue.value.wechatPush.enable,
    weChatAppID: formValue.value.wechatPush.appId,
    weChatAppSecret: formValue.value.wechatPush.appSecret,
    weChatToken: formValue.value.wechatPush.token,
    weChatEncodingAESKey: formValue.value.wechatPush.encodingAESKey,
    localPushEnable: formValue.value.localPush.enable,
    updateBasicInfoOnStart: formValue.value.updateBasicInfoOnStart,
    refreshInterval: formValue.value.refreshInterval,
    openAiEnable: formValue.value.openAI.enable,
    aiConfigs: formValue.value.openAI.aiConfigs,
    // 序列化aiConfigs列表以传递给后端
    tushareToken: formValue.value.tushareToken,
    prompt: formValue.value.openAI.prompt,
    questionTemplate: formValue.value.openAI.questionTemplate,
    crawlTimeOut: formValue.value.openAI.crawlTimeOut,
    kDays: formValue.value.openAI.kDays,
    enableDanmu: formValue.value.enableDanmu,
    enableNews: formValue.value.enableNews,
    darkTheme: actualDarkTheme,
    themeMode: formValue.value.themeMode,
    enableFund: formValue.value.enableFund,
    enablePushNews: formValue.value.enablePushNews,
    enableOnlyPushRedNews: formValue.value.enableOnlyPushRedNews,
    httpProxy:formValue.value.httpProxy,
    httpProxyEnabled:formValue.value.httpProxyEnabled,
    enableAgent: formValue.value.enableAgent,
    dailySummaryEnable: formValue.value.dailySummaryEnable,
    dailySummaryTime: formValue.value.dailySummaryTime,
    qgqpBId: formValue.value.qgqpBId
  })

  UpdateConfig(config).then(res => {
    message.success(res)
    EventsEmit("updateSettings", config);
  })
}


function getHeight() {
  return document.documentElement.clientHeight
}

function sendTestNotice() {
  let markdown = "### go-stock test\n" + new Date()
  let msg = '{' +
      '     "msgtype": "markdown",' +
      '     "markdown": {' +
      '         "title":"go-stock' + new Date() + '",' +
      '         "text": "' + markdown + '"' +
      '     },' +
      '      "at": {' +
      '          "isAtAll": true' +
      '      }' +
      ' }'

  SendDingDingMessageByType(msg, "test-" + new Date().getTime(), 1, "测试通知").then(res => {
    message.info(res)
  })
}

function sendWeChatTestNotice() {
  SendDingDingMessageByType("微信测试通知", "wechat-test-" + new Date().getTime(), 1, "微信测试").then(res => {
    message.info(res)
  })
}


function exportConfig() {
  ExportConfig().then(res => {
    message.info(res)
  })
}

function importConfig() {
  let input = document.createElement('input');
  input.type = 'file';
  input.accept = '.json';
  input.onchange = (e) => {
    let file = e.target.files[0];
    let reader = new FileReader();
    reader.onload = (e) => {
      let config = JSON.parse(e.target.result);
      formValue.value.ID = config.ID
      formValue.value.tushareToken = config.tushareToken
      formValue.value.dingPush = {
        enable: config.dingPushEnable,
        dingRobot: config.dingRobot
      }
      formValue.value.wechatPush = {
        enable: config.weChatPushEnable,
        appId: config.weChatAppID,
        appSecret: config.weChatAppSecret,
        token: config.weChatToken,
        encodingAESKey: config.weChatEncodingAESKey
      }
      formValue.value.localPush = {
        enable: config.localPushEnable,
      }
      formValue.value.updateBasicInfoOnStart = config.updateBasicInfoOnStart
      formValue.value.refreshInterval = config.refreshInterval
      // 导入AI配置
      formValue.value.openAI = {
        enable: config.openAiEnable,
        aiConfigs: config.aiConfigs || [],
        prompt: config.prompt,
        questionTemplate: config.questionTemplate,
        crawlTimeOut: config.crawlTimeOut,
        kDays: config.kDays
      }
      formValue.value.enableDanmu = config.enableDanmu
      formValue.value.enableNews = config.enableNews
      formValue.value.themeMode = config.themeMode || 'auto'
      formValue.value.enableFund = config.enableFund
      formValue.value.enablePushNews = config.enablePushNews
      formValue.value.enableOnlyPushRedNews = config.enableOnlyPushRedNews
      formValue.value.httpProxy=config.httpProxy
      formValue.value.httpProxyEnabled=config.httpProxyEnabled
      formValue.value.enableAgent = config.enableAgent
      formValue.value.qgqpBId = config.qgqpBId
      formValue.value.dailySummaryEnable = config.dailySummaryEnable
      formValue.value.dailySummaryTime = config.dailySummaryTime || '10:00'
    };
    reader.readAsText(file);
  };
  input.click();
}


window.onerror = function (event, source, lineno, colno, error) {
  EventsEmit("frontendError", {
    page: "settings.vue",
    message: event,
    source: source,
    lineno: lineno,
    colno: colno,
    error: error ? error.stack : null
  });
  return true;
};

const showManagePromptsModal = ref(false)
const promptTypeOptions = [
  {label: "模型系统Prompt", value: '模型系统Prompt'},
  {label: "模型用户Prompt", value: '模型用户Prompt'},]
const formPromptRef = ref(null)
const formPrompt = ref({
  ID: 0,
  Name: '',
  Content: '',
  Type: '',
})

function managePrompts() {
  formPrompt.value.ID = 0
  showManagePromptsModal.value = true
}

function savePrompt() {
  AddPrompt(formPrompt.value).then(res => {
    message.success(res)
    GetPromptTemplates("", "").then(res => {
      promptTemplates.value = res
    })
    showManagePromptsModal.value = false
  })
}

function editPrompt(prompt) {
  formPrompt.value.ID = prompt.ID
  formPrompt.value.Name = prompt.name
  formPrompt.value.Content = prompt.content
  formPrompt.value.Type = prompt.type
  showManagePromptsModal.value = true
}

function deletePrompt(ID) {
  DelPrompt(ID).then(res => {
    message.success(res)
    GetPromptTemplates("", "").then(res => {
      promptTemplates.value = res
    })
  })
}
</script>

<template>
  <div class="settings-page">
    <Form ref="formRef" class="settings-form">
      <Space direction="vertical" size="large" class="settings-stack">
        <Card class="settings-card">
          <template #title>
            <div class="card-header">
              <div>
                <div class="card-title">基础设置</div>
                <div class="card-subtitle">常规参数与本地化选项</div>
              </div>
              <Tag color="processing" :bordered="false">基础</Tag>
            </div>
          </template>
          <Row :gutter="[20, 16]">
            <Col :span="24">
              <FormItem label="Tushare Token：">
                <Input type="text" placeholder="Tushare api token" v-model:value="formValue.tushareToken" allowClear/>
              </FormItem>
            </Col>
            <Col :span="12">
              <FormItem label="启动自动更新：">
              <Switch v-model:checked="formValue.updateBasicInfoOnStart"/>
            </FormItem>
          </Col>
          <Col :span="12">
            <FormItem label="刷新间隔：">
              <InputNumber v-model:value="formValue.refreshInterval" min="1" style="width: 100%;">
                  <template #suffix>秒</template>
                </InputNumber>
              </FormItem>
            </Col>
            <Col :span="12">
              <FormItem label="主题模式：">
                <Radio.Group v-model:value="formValue.themeMode">
                  <Radio value="auto">自动</Radio>
                  <Radio value="night">夜间</Radio>
                  <Radio value="day">日间</Radio>
                </Radio.Group>
              </FormItem>
            </Col>
          <Col :span="12">
            <FormItem label="指数基金：">
                <Switch v-model:checked="formValue.enableFund"/>
            </FormItem>
          </Col>
          <Col :span="12">
            <FormItem label="AI智能体：">
                <Switch v-model:checked="formValue.enableAgent"/>
            </FormItem>
          </Col>
            <Col :span="12">
              <FormItem label="东财唯一标识：">
                <Input type="text" placeholder="东财唯一标识" v-model:value="formValue.qgqpBId" allowClear/>
              </FormItem>
            </Col>
          </Row>
        </Card>

        <Card class="settings-card">
          <template #title>
            <div class="card-header">
              <div>
                <div class="card-title">AI总结推送</div>
                <div class="card-subtitle">钉钉自动发送设置</div>
              </div>
              <Tag color="cyan" :bordered="false">自动</Tag>
            </div>
          </template>
          <Row :gutter="[20, 16]">
            <Col :span="6">
              <FormItem label="启用定时发送：">
                <Switch v-model:checked="formValue.dailySummaryEnable"/>
              </FormItem>
            </Col>
            <Col :span="6">
              <FormItem label="推送时间：">
                <Input placeholder="HH:mm" v-model:value="formValue.dailySummaryTime" allowClear/>
              </FormItem>
            </Col>
            <Col :span="12">
              <div class="card-note">
                开启后系统将在每日指定时间将AI市场资讯总结推送至钉钉机器人，关闭则保持默认15:05（周一至周五）发送。
              </div>
            </Col>
          </Row>
        </Card>

        <Card class="settings-card">
          <template #title>
            <div class="card-header">
              <div>
                <div class="card-title">通知设置</div>
                <div class="card-subtitle">消息开关与推送渠道</div>
              </div>
              <Tag color="warning" :bordered="false">通知</Tag>
            </div>
          </template>
          <Row :gutter="[20, 16]">
            <Col :span="6">
              <FormItem label="钉钉">
              <Switch v-model:checked="formValue.dingPush.enable"/>
            </FormItem>
          </Col>
          <Col :span="6">
            <FormItem label="微信">
                <Switch v-model:checked="formValue.wechatPush.enable"/>
            </FormItem>
          </Col>
          <Col :span="6">
            <FormItem label="本地">
                <Switch v-model:checked="formValue.localPush.enable"/>
            </FormItem>
          </Col>
          <Col :span="6">
            <FormItem label="弹幕">
                <Switch v-model:checked="formValue.enableDanmu"/>
            </FormItem>
          </Col>
          <Col :span="6">
            <FormItem label="快讯">
                <Switch v-model:checked="formValue.enableNews"/>
            </FormItem>
          </Col>
          <Col :span="6">
            <FormItem label="资讯提醒">
                <Switch v-model:checked="formValue.enablePushNews"/>
            </FormItem>
            </Col>
            <Col v-if="formValue.enablePushNews" :span="12">
              <FormItem label="仅推送红字或关注个股">
              <Switch v-model:checked="formValue.enableOnlyPushRedNews"/>
            </FormItem>
          </Col>
            <Col v-if="formValue.dingPush.enable" :span="24">
              <FormItem label="钉钉机器人接口地址：">
                <Input placeholder="请输入钉钉机器人接口地址" v-model:value="formValue.dingPush.dingRobot"/>
                <Button type="primary" class="with-margin" @click="sendTestNotice">发送测试通知</Button>
              </FormItem>
            </Col>
            <Col v-if="formValue.dingPush.enable" :span="12">
              <FormItem label="启用钉钉验签：">
                <Switch v-model:checked="formValue.dingSignatureEnable"/>
              </FormItem>
            </Col>
            <Col v-if="formValue.dingPush.enable && formValue.dingSignatureEnable" :span="24">
              <FormItem label="钉钉验签密钥：">
                <Input type="password" placeholder="请输入钉钉验签密钥" v-model:value="formValue.dingRobotSecret" allowClear/>
              </FormItem>
            </Col>
            <Col v-if="formValue.wechatPush.enable" :span="24">
              <FormItem label="微信设置">
                <Row :gutter="[24, 16]">
                  <Col :span="12">
                    <FormItem label="微信AppID：" :colon="false">
                      <Input type="text" placeholder="请输入微信公众号AppID" v-model:value="formValue.wechatPush.appId" allowClear/>
                    </FormItem>
                  </Col>
                  <Col :span="12">
                    <FormItem label="微信AppSecret：" :colon="false">
                      <Input type="password" placeholder="请输入微信公众号AppSecret" v-model:value="formValue.wechatPush.appSecret"
                             allowClear/>
                    </FormItem>
                  </Col>
                  <Col :span="12">
                    <FormItem label="微信Token：" :colon="false">
                      <Input type="text" placeholder="请输入微信Token" v-model:value="formValue.wechatPush.token" allowClear/>
                    </FormItem>
                  </Col>
                  <Col :span="12">
                    <FormItem label="微信EncodingAESKey：" :colon="false">
                      <Input type="password" placeholder="请输入微信EncodingAESKey" v-model:value="formValue.wechatPush.encodingAESKey"
                             allowClear/>
                    </FormItem>
                  </Col>
                </Row>
                <Button type="primary" class="with-margin" @click="sendWeChatTestNotice">发送微信测试通知</Button>
              </FormItem>
            </Col>
          </Row>
        </Card>

        <Card class="settings-card">
          <template #title>
            <div class="card-header">
              <div>
                <div class="card-title">AI 设置</div>
                <div class="card-subtitle">AI诊股 与 模型配置</div>
              </div>
              <Tag color="cyan" :bordered="false">AI</Tag>
            </div>
          </template>
          <Row :gutter="[20, 16]">
            <Col :span="12">
              <FormItem label="AI诊股：">
              <Switch v-model:checked="formValue.openAI.enable"/>
            </FormItem>
          </Col>
          <Col v-if="formValue.openAI.enable" :span="6">
            <FormItem label="Crawler Timeout(秒)" title="采集超时时间">
              <InputNumber min="30" step="1" v-model:value="formValue.openAI.crawlTimeOut" style="width:100%;"/>
            </FormItem>
          </Col>
          <Col v-if="formValue.openAI.enable" :span="6">
            <FormItem label="日K线数据(天)">
              <InputNumber min="30" step="1" max="365" v-model:value="formValue.openAI.kDays" style="width:100%;"/>
            </FormItem>
          </Col>
            <Col :span="4">
              <FormItem label="http代理">
                <Switch v-model:checked="formValue.httpProxyEnabled"/>
              </FormItem>
            </Col>
            <Col v-if="formValue.httpProxyEnabled" :span="8">
              <FormItem label="http代理地址">
                <Input type="text" placeholder="http代理地址" v-model:value="formValue.httpProxy" allowClear/>
              </FormItem>
            </Col>
          </Row>
          <Divider v-if="formValue.openAI.enable" orientation="left">Prompt 内容设置</Divider>
          <Row v-if="formValue.openAI.enable" :gutter="[20, 16]">
            <Col :span="12">
              <FormItem label="模型系统 Prompt">
                <TextArea v-model:value="formValue.openAI.prompt" show-count :auto-size="{ minRows: 4, maxRows: 8 }"/>
              </FormItem>
            </Col>
            <Col :span="12">
              <FormItem label="模型用户 Prompt">
                <TextArea v-model:value="formValue.openAI.questionTemplate" show-count :auto-size="{ minRows: 4, maxRows: 8 }"/>
              </FormItem>
            </Col>
          </Row>
          <Divider v-if="formValue.openAI.enable" orientation="left">AI模型服务配置</Divider>
          <Space v-if="formValue.openAI.enable" direction="vertical" size="middle" class="ai-config-space">
            <Card v-for="(aiConfig, index) in formValue.openAI.aiConfigs" :key="index" size="small" bordered class="ai-config-card">
              <template #title>
                <Row justify="space-between" align="middle">
                  <Col>
                    <span class="ai-config-label">AI 配置 #{{ index + 1 }}</span>
                  </Col>
                  <Col>
                    <Button type="primary" danger size="small" ghost @click="removeAiConfig(index)">删除</Button>
                  </Col>
                </Row>
              </template>
              <Input type="hidden" v-model:value="aiConfig.ID"/>
              <Row :gutter="[24, 16]">
                <Input type="hidden" v-model:value="aiConfig.ID"/>
                <Col :span="12">
                  <FormItem label="配置名称">
                    <Input type="text" placeholder="配置名称" v-model:value="aiConfig.name"/>
                  </FormItem>
                </Col>
                <Col :span="12">
                  <FormItem label="接口地址">
                    <Input type="text" placeholder="AI接口地址" v-model:value="aiConfig.baseUrl"/>
                  </FormItem>
                </Col>
                <Col :span="12">
                  <FormItem label="令牌(apiKey)">
                    <Input type="password" placeholder="apiKey" v-model:value="aiConfig.apiKey" allowClear/>
                  </FormItem>
                </Col>
                <Col :span="8">
                  <FormItem label="模型名称">
                    <Input type="text" placeholder="AI模型名称" v-model:value="aiConfig.modelName"/>
                  </FormItem>
                </Col>
                <Col :span="4">
                  <FormItem label="Temperature">
                    <InputNumber placeholder="temperature" v-model:value="aiConfig.temperature" :step="0.1" style="width: 100%;"/>
                  </FormItem>
                </Col>
                <Col :span="4">
                  <FormItem label="MaxTokens">
                    <InputNumber placeholder="maxTokens" v-model:value="aiConfig.maxTokens" style="width: 100%;"/>
                  </FormItem>
                </Col>
                <Col :span="4">
                  <FormItem label="Timeout(秒)">
                    <InputNumber min="60" step="1" placeholder="超时(秒)" v-model:value="aiConfig.timeOut" style="width: 100%;"/>
                  </FormItem>
                </Col>
              </Row>
            </Card>
            <Button type="dashed" block @click="addAiConfig">+ 添加AI配置</Button>
          </Space>
        </Card>

        <Card class="settings-card">
          <template #title>
            <div class="card-header">
              <div>
                <div class="card-title">操作中心</div>
                <div class="card-subtitle">配置同步与提示词管理</div>
              </div>
              <Tag color="default" :bordered="false">管理</Tag>
            </div>
          </template>
          <Space direction="vertical" size="large">
            <Space wrap class="settings-actions">
              <Button type="default" @click="managePrompts">管理提示词模板</Button>
              <Button type="primary" @click="saveConfig">保存设置</Button>
              <Button type="default" @click="exportConfig">导出配置</Button>
              <Button type="dashed" @click="importConfig">导入配置</Button>
            </Space>
            <Divider/>
            <Space wrap class="prompt-tags" v-if="promptTemplates.length > 0">
              <Tag color="warning" :bordered="false">提示词模板:</Tag>
              <Tag v-for="prompt in promptTemplates" :key="prompt.ID" :color="prompt.type === '模型系统Prompt' ? 'success' : 'processing'" closable
                   @close="deletePrompt(prompt.ID)" @click="editPrompt(prompt)">
                {{ prompt.name }}
              </Tag>
            </Space>
          </Space>
        </Card>
      </Space>
    </Form>

    <Modal v-model:open="showManagePromptsModal" :mask-closable="false" :width="800"
           :title="(formPrompt.ID > 0 ? '修改' : '添加') + '提示词'">
      <Form ref="formPromptRef" :label-col="{ span: 4 }" :wrapper-col="{ span: 20 }">
        <FormItem label="名称">
          <Input v-model:value="formPrompt.Name" placeholder="请输入提示词名称"/>
        </FormItem>
        <FormItem label="类型">
          <Select v-model:value="formPrompt.Type" :options="promptTypeOptions" placeholder="请选择提示词类型"/>
        </FormItem>
        <FormItem label="内容">
          <TextArea v-model:value="formPrompt.Content" show-count :auto-size="{ minRows: 12, maxRows: 12 }"/>
        </FormItem>
      </Form>
      <template #footer>
        <Space justify="end">
          <Button type="primary" @click="savePrompt">保存</Button>
          <Button type="default" @click="showManagePromptsModal = false">取消</Button>
        </Space>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.settings-page {
  width: 100%;
  padding: 24px clamp(12px, 2vw, 48px) 40px;
}

.settings-form {
  width: min(1100px, 100%);
  margin: 0 auto;
}

.settings-stack {
  width: 100%;
}

.settings-card {
  border-radius: 16px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.settings-card .ant-card-body {
  padding: 24px;
}

.settings-card .ant-card-head {
  padding: 20px 24px 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.card-title {
  font-size: 1.15rem;
  font-weight: 600;
}

.card-subtitle {
  color: rgba(0, 0, 0, 0.45);
  font-size: 0.85rem;
}

.card-note {
  color: #6c757d;
  font-size: 12px;
  line-height: 1.6;
}

.with-margin {
  margin-top: 10px;
}

.settings-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.prompt-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.ai-config-card {
  background-color: #f5f7fb;
  border-color: #e8edf3;
}

.ai-config-label {
  font-weight: 600;
}

.ai-config-space {
  width: 100%;
}

@media (max-width: 768px) {
  .settings-page {
    padding-inline: 8px;
  }

  .settings-actions {
    justify-content: center;
  }
}
</style>
