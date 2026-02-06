# go-stock : 基于大语言模型的AI赋能股票分析工具
## 原项目

https://github.com/ArvinLovegood/go-stock


###  ✨ 简介
- 本项目基于Wails和NaiveUI开发，结合AI大模型构建的股票分析工具。
- 目前已支持A股，港股，美股，未来计划加入基金，ETF等支持。
- 支持市场整体/个股情绪分析，K线技术指标分析等功能。
- 本项目仅供娱乐，不喜勿喷，AI分析股票结果仅供学习研究，投资有风险，请谨慎使用。
- 开发环境主要基于Mac，在windows上运行过相关服务，改造成web端项目，可以在内网或处理过穿透的外网使用。同时指定相关浏览器可以进行下载并处理PDF后加入对话提示词，对股票进行对话分析，成为专属投资顾问。

### 🛠️ 编译与运行

#### 开发模式 (go run)
```bash
# 1. 编译前端
cd frontend && npm install && npm run build && cd ..

# 2. 下载Go依赖
go mod tidy

# 3. 直接运行
go run . --web --addr="0.0.0.0:8080"
```

#### 生产编译

**Windows:**
```bash
# 1. 编译前端
cd frontend && npm install && npm run build && cd ..

# 2. 下载Go依赖并编译后端
go mod tidy
go build -o app.exe .

# 3. 运行
.\app.exe --web --addr="0.0.0.0:9090" --chrome "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
```

**macOS:**
```bash
# 1. 编译前端
cd frontend && npm install && npm run build && cd ..

# 2. 下载Go依赖并编译后端
go mod tidy
go build -o app .

# 3. 运行
./app --web --addr="0.0.0.0:9090" --chrome "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
```

**Linux:**
```bash
# 1. 编译前端
cd frontend && npm install && npm run build && cd ..

# 2. 下载Go依赖并编译后端
go mod tidy
go build -o app .

# 3. 运行
./app --web --addr="0.0.0.0:9090" --chrome "/usr/bin/google-chrome"
```

#### 启动参数说明
| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--web` | 启用Web模式 | 必选 |
| `--addr` | 监听地址 | `0.0.0.0:8080` |
| `--chrome` | 浏览器路径(用于PDF下载) | 系统默认Edge/Chrome |


### 💬 支持大模型/平台
| 模型 | 状态 | 备注                                                                                                                                                                                                                                                                |
| --- | --- |-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [OpenAI](https://platform.openai.com/) | ✅ | 可接入任何 OpenAI 接口格式模型                                                                                                                                                                                                                                               |
| [Ollama](https://ollama.com/) | ✅ | 本地大模型运行平台                                                                                                                                                                                                                                                         |
| [LMStudio](https://lmstudio.ai/) | ✅ | 本地大模型运行平台                                                                                                                                                                                                                                                         |
| [AnythingLLM](https://anythingllm.com/) | ✅ | 本地知识库                                                                                                                                                                                                                                                             |
| [DeepSeek](https://www.deepseek.com/) | ✅ | deepseek-reasoner,deepseek-chat                                                                                                                                                                            