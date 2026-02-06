package main

import (
	"go-stock/backend/agent"
	"go-stock/backend/data"
	"go-stock/backend/models"
	"strings"
)

// @Author spark
// @Date 2025/6/8 20:45
// @Desc
//-----------------------------------------------------------------------------------

func (a *App) LongTigerRank(date string) *[]models.LongTigerRankData {
	return data.NewMarketNewsApi().LongTiger(date)
}

func (a *App) StockResearchReport(stockCode string) []any {
	return data.NewMarketNewsApi().StockResearchReport(stockCode, 7)
}
func (a *App) StockNotice(stockCode string) []any {
	return data.NewMarketNewsApi().StockNotice(stockCode)
}

func (a *App) IndustryResearchReport(industryCode string) []any {
	return data.NewMarketNewsApi().IndustryResearchReport(industryCode, 7)
}
func (a *App) EMDictCode(code string) []any {
	return data.NewMarketNewsApi().EMDictCode(code, a.cache)
}

func (a *App) AnalyzeSentiment(text string) data.SentimentResult {
	return data.AnalyzeSentiment(text)
}

func (a *App) HotStock(marketType string) *[]models.HotItem {
	return data.NewMarketNewsApi().XUEQIUHotStock(100, marketType)
}

func (a *App) HotEvent(size int) *[]models.HotEvent {
	if size <= 0 {
		size = 10
	}
	return data.NewMarketNewsApi().HotEvent(size)
}
func (a *App) HotTopic(size int) []any {
	if size <= 0 {
		size = 10
	}
	return data.NewMarketNewsApi().HotTopic(size)
}

func (a *App) InvestCalendarTimeLine(yearMonth string) []any {
	return data.NewMarketNewsApi().InvestCalendar(yearMonth)
}
func (a *App) ClsCalendar() []any {
	return data.NewMarketNewsApi().ClsCalendar()
}

func (a *App) SearchStock(words string) map[string]any {
	return data.NewSearchStockApi(words).SearchStock(5000)
}
func (a *App) GetHotStrategy() map[string]any {
	return data.NewSearchStockApi("").HotStrategy()
}

func (a *App) ChatWithAgent(question string, aiConfigId int, sysPromptId *int) {
	ch := agent.NewStockAiAgentApi().Chat(question, aiConfigId, sysPromptId)
	for msg := range ch {
		a.Emit("agent-message", msg)
	}
}

func (a *App) GetStockAiContextData(stockName, stockCode string) map[string]any {
	ctx := data.BuildStockAiContext(stockName, stockCode)
	return map[string]any{
		"systemPrompt":  ctx.SystemPrompt,
		"weeklyK":       ctx.WeeklyK,
		"minuteSummary": ctx.MinuteSummary,
		"announcements": ctx.Announcements,
	}
}

func (a *App) StockChatWithPrompt(stock, stockCode, question string, aiConfigId int, systemPrompt string, enableTools bool) {
	prompt := strings.TrimSpace(systemPrompt)
	var promptPtr *string
	if prompt != "" {
		promptPtr = &prompt
	}
	var msgs <-chan map[string]any
	if enableTools {
		msgs = data.NewDeepSeekOpenAi(a.ctx, aiConfigId).NewChatStream(stock, stockCode, question, nil, promptPtr, a.AiTools)
	} else {
		msgs = data.NewDeepSeekOpenAi(a.ctx, aiConfigId).NewChatStream(stock, stockCode, question, nil, promptPtr, []data.Tool{})
	}
	for msg := range msgs {
		a.Emit("stock-ai-message", msg)
	}
}

func (a *App) AnalyzeSentimentWithFreqWeight(text string) map[string]any {
	if text == "" {
		telegraphs := data.NewMarketNewsApi().GetNews24HoursList("", 1000*10)
		messageText := strings.Builder{}
		for _, telegraph := range *telegraphs {
			messageText.WriteString(telegraph.Content + "\n")
		}
		text = messageText.String()
	}
	result, frequencies := data.AnalyzeSentimentWithFreqWeight(text)
	// 过滤标点符号和分隔符
	cleanFrequencies := data.FilterAndSortWords(frequencies)
	return map[string]any{
		"result":      result,
		"frequencies": cleanFrequencies,
	}
}
