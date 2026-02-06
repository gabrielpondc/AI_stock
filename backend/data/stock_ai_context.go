package data

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"go-stock/backend/db"
	"go-stock/backend/logger"
	"go-stock/backend/models"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/duke-git/lancet/v2/convertor"
	"github.com/duke-git/lancet/v2/strutil"
	"github.com/go-resty/resty/v2"
	"github.com/ledongthuc/pdf"
)

// ChromeExecPath is the path to Chrome/Chromium executable for PDF downloading
// Set this before using PDF download functionality
var ChromeExecPath string

type StockAiContext struct {
	SystemPrompt  string                `json:"systemPrompt"`
	WeeklyK       string                `json:"weeklyK"`
	MinuteSummary string                `json:"minuteSummary"`
	Announcements []AnnouncementSummary `json:"announcements"`
}

type AnnouncementSummary struct {
	Title       string `json:"title"`
	PublishTime string `json:"publishTime"`
	SourceURL   string `json:"sourceUrl,omitempty"`
	Content     string `json:"content"`
}

// BuildStockAiContext assembles the system prompt pieces for an AI chat.
func BuildStockAiContext(stockName, stockCode string) StockAiContext {
	ctx := StockAiContext{}

	weeklyLines := NewStockDataApi().GetHK_KLineData(stockCode, "week", 52)
	ctx.WeeklyK = kLineToMarkdown(weeklyLines)

	minuteData, date := NewStockDataApi().GetStockMinutePriceData(stockCode)
	ctx.MinuteSummary = minuteSummaryFromData(minuteData, date)

	ctx.Announcements = buildAnnouncements(stockCode)

	ctx.SystemPrompt = buildSystemPrompt(stockName, stockCode, ctx)
	return ctx
}

func kLineToMarkdown(lines *[]KLineData) string {
	if lines == nil || len(*lines) == 0 {
		return ""
	}
	limit := 8
	start := len(*lines) - limit
	if start < 0 {
		start = 0
	}
	rows := make([]map[string]any, 0, len(*lines)-start)
	for i := start; i < len(*lines); i++ {
		line := (*lines)[i]
		volume, _ := convertor.ToFloat(line.Volume)
		rows = append(rows, map[string]any{
			"日期":      line.Day,
			"开盘价":     line.Open,
			"最高价":     line.High,
			"最低价":     line.Low,
			"收盘价":     line.Close,
			"成交量(万手)": fmt.Sprintf("%.2f", volume/10000/100),
		})
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		logger.SugaredLogger.Errorf("marshal weekly kline data failed: %v", err)
		return ""
	}
	table, err := JSONToMarkdownTable(payload)
	if err != nil {
		logger.SugaredLogger.Errorf("weekly kline markdown failed: %v", err)
		return ""
	}
	return table
}

func minuteSummaryFromData(data *[]MinuteData, date string) string {
	if data == nil || len(*data) == 0 {
		return "分时数据不可用"
	}
	first := (*data)[0]
	last := (*data)[len(*data)-1]
	change := last.Price - first.Price
	changePercent := 0.0
	if first.Price != 0 {
		changePercent = change / first.Price * 100
	}
	return fmt.Sprintf("日期：%s，开盘 %.2f，当前 %.2f，涨跌 %.2f (%.2f%%)，最新成交量 %.2f（手）",
		date, first.Price, last.Price, change, changePercent, last.Volume)
}

func buildAnnouncements(stockCode string) []AnnouncementSummary {
	raw := NewMarketNewsApi().StockNotice(stockCode)
	limit := 3
	result := make([]AnnouncementSummary, 0, limit)
	cutoff := time.Now().AddDate(0, -2, 0)
	logger.SugaredLogger.Infof("buildAnnouncements: stockCode=%s, raw count=%d", stockCode, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		norm := normalizeMap(m)
		publish := extractAnnouncementTimestamp(norm)
		if !publish.IsZero() && publish.Before(cutoff) {
			continue
		}
		title := extractAnnouncementField(norm, "announcementtitle", "title", "notice_title", "announcement_title")
		if title == "" {
			title = extractAnnouncementField(norm, "name", "secname", "notice_title")
		}
		if title == "" {
			title = "未命名公告"
		}
		logger.SugaredLogger.Infof("Processing announcement: %s", title)
		publishDate := publish.Format("2006-01-02")
		if publish.IsZero() {
			publishDate = ""
		}
		content := ""
		sourceURL := ""
		cached := getAnnouncementCache(stockCode, title, publishDate)
		if cached != nil && cached.Content != "" {
			content = cached.Content
			sourceURL = cached.SourceURL
		} else {
			content = extractAnnouncementField(norm, "summary", "content", "announcement_summary", "announcementcontent", "context")
			if content == "" {
				logger.SugaredLogger.Infof("Content empty, trying PDF parsing for: %s", title)
				pdfResult := parseAnnouncementPdf(norm)
				// Only use PDF result if it's not a debug/error message
				if !strings.HasPrefix(pdfResult, "[Debug:") {
					content = pdfResult
					logger.SugaredLogger.Infof("PDF parsing result length: %d", len(content))
				} else {
					logger.SugaredLogger.Warnf("PDF parsing failed: %s", pdfResult)
				}
			}
			if content == "" {
				content = extractAnnouncementField(norm, "description", "ann_desc")
			}
			sourceURL = extractAnnouncementField(norm, "announcement_url", "url", "content_url", "notice_url", "pdf_url")
			saveAnnouncementCache(stockCode, title, publishDate, sourceURL, content)
		}
		if len(content) > 1200 {
			content = content[:1200]
		}
		result = append(result, AnnouncementSummary{
			Title:       title,
			PublishTime: publishDate,
			SourceURL:   sourceURL,
			Content:     content,
		})
		if len(result) >= limit {
			break
		}
	}
	return result
}

func getAnnouncementCache(stockCode, title, publishDate string) *models.AnnouncementCache {
	var cached models.AnnouncementCache
	err := db.Dao.Where("stock_code = ? AND title = ? AND publish_date = ?", stockCode, title, publishDate).First(&cached).Error
	if err != nil || cached.ID == 0 {
		return nil
	}
	return &cached
}

func saveAnnouncementCache(stockCode, title, publishDate, sourceURL, content string) {
	if content == "" || strings.HasPrefix(content, "[Debug:") {
		return
	}
	var cached models.AnnouncementCache
	err := db.Dao.Where("stock_code = ? AND title = ? AND publish_date = ?", stockCode, title, publishDate).First(&cached).Error
	if err == nil && cached.ID > 0 {
		updates := map[string]any{}
		if cached.Content != content {
			updates["content"] = content
		}
		if sourceURL != "" && cached.SourceURL != sourceURL {
			updates["source_url"] = sourceURL
		}
		if len(updates) > 0 {
			db.Dao.Model(&cached).Updates(updates)
		}
		return
	}
	entry := models.AnnouncementCache{
		StockCode:   stockCode,
		Title:       title,
		PublishDate: publishDate,
		SourceURL:   sourceURL,
		Content:     content,
	}
	db.Dao.Create(&entry)
}

func buildSystemPrompt(stockName, stockCode string, ctx StockAiContext) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("请基于以下信息分析%s[%s]：\n\n", stockName, stockCode))
	if ctx.WeeklyK != "" {
		builder.WriteString("### 1. 周K走势\n")
		builder.WriteString(ctx.WeeklyK)
		builder.WriteString("\n")
	}
	if ctx.MinuteSummary != "" {
		builder.WriteString("### 2. 实时分时概况\n")
		builder.WriteString(ctx.MinuteSummary)
		builder.WriteString("\n")
	}
	if len(ctx.Announcements) > 0 {
		builder.WriteString("### 3. 近两个月公司公告\n")
		for _, ann := range ctx.Announcements {
			builder.WriteString(fmt.Sprintf("- %s (%s)\n", ann.Title, ann.PublishTime))
			if ann.Content != "" {
				builder.WriteString(ann.Content)
				builder.WriteString("\n")
			}
			if ann.SourceURL != "" {
				builder.WriteString("来源链接：" + ann.SourceURL + "\n")
			}
		}
	}
	if ctx.WeeklyK == "" && ctx.MinuteSummary == "" && len(ctx.Announcements) == 0 {
		builder.WriteString("当前未获取到可用的K线/分时/公告数据。\n")
	}
	builder.WriteString("请以该数据为背景，给出专业的技术分析和投资建议，重点强调风险控制。")
	return builder.String()
}

func normalizeMap(m map[string]any) map[string]any {
	nm := make(map[string]any, len(m))
	for k, v := range m {
		nm[strings.ToLower(k)] = v
	}
	return nm
}

func extractAnnouncementField(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[strings.ToLower(key)]; ok && v != nil {
			return fmt.Sprintf("%v", v)
		}
	}
	return ""
}

func extractAnnouncementTimestamp(m map[string]any) time.Time {
	candidates := []string{
		"announcementtime", "publish_time", "notice_time", "ann_time", "date",
		"publishdate", "release_date", "releasedate", "issue_date", "notice_date",
		"announcement_date", "annoupdate_time", "pub_time", "time"}
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		time.RFC3339,
	}
	for _, key := range candidates {
		value := extractAnnouncementField(m, key)
		if value == "" {
			continue
		}
		for _, layout := range layouts {
			if tm, err := time.ParseInLocation(layout, value, time.Local); err == nil {
				return tm
			}
		}
	}
	return time.Time{}
}

func parseAnnouncementPdf(m map[string]any) string {
	link := extractAnnouncementField(m, "pdf_url", "pdfurl", "url", "announcement_url", "notice_url",
		"attach_url", "attachment_url", "content_url", "file_url", "fileurl", "pdf_link", "pdfpath")

	debugMsg := ""
	if link == "" {
		// Try to construct from art_code
		artCode := extractAnnouncementField(m, "art_code", "artcode")
		if artCode != "" {
			link = fmt.Sprintf("https://pdf.dfcfw.com/pdf/H2_%s_1.pdf", artCode)
			debugMsg += fmt.Sprintf("[Debug: Constructed link %s]", link)
		} else {
			return "[Debug: No link and no art_code found]"
		}
	}

	if !strings.HasPrefix(link, "http") {
		link = "https:" + link
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return fmt.Sprintf("[Debug: URL parse failed: %v]", err)
	}
	if !strings.HasSuffix(strings.ToLower(parsed.Path), ".pdf") {
		return fmt.Sprintf("[Debug: Not a PDF link: %s]", link)
	}

	text := downloadPdfText(link)
	if text == "" {
		return fmt.Sprintf("%s [Debug: Download/Extract failed for %s]", debugMsg, link)
	}
	return text
}

func downloadPdfText(pdfURL string) string {
	ensureChromeExecPath()
	// Prefer project tmp folder, but fall back to OS temp if it's not writable.
	tmpDir := filepath.Join(".", "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		logger.SugaredLogger.Warnf("Create tmp dir failed: %v, falling back to OS temp", err)
	}
	tmpHandle, err := os.CreateTemp(tmpDir, "stock-announce-*.pdf")
	if err != nil {
		logger.SugaredLogger.Warnf("Create temp file in %s failed: %v, falling back to OS temp", tmpDir, err)
		tmpHandle, err = os.CreateTemp("", "stock-announce-*.pdf")
		if err != nil {
			return fmt.Sprintf("[Debug: Create temp file failed: %v]", err)
		}
	}
	tmpFile := tmpHandle.Name()
	if err := tmpHandle.Close(); err != nil {
		return fmt.Sprintf("[Debug: Close temp file failed: %v]", err)
	}

	// Ensure cleanup after processing
	defer os.Remove(tmpFile)

	// Try chromedp first if ChromeExecPath is set
	if ChromeExecPath != "" {
		logger.SugaredLogger.Infof("Using chromedp to download PDF from %s", pdfURL)
		if err := downloadPdfWithChromedp(pdfURL, tmpFile); err != nil {
			logger.SugaredLogger.Warnf("Chromedp download failed: %v, falling back to HTTP", err)
		} else {
			// Verify the downloaded file
			fileData, err := os.ReadFile(tmpFile)
			if err == nil && len(fileData) >= 4 && strings.HasPrefix(string(fileData[:4]), "%PDF") {
				logger.SugaredLogger.Infof("PDF downloaded successfully via chromedp to %s, size: %d bytes", tmpFile, len(fileData))
				return extractPdfText(tmpFile)
			}
			logger.SugaredLogger.Warnf("Chromedp downloaded invalid PDF, falling back to HTTP")
		}
	}

	// Fallback to HTTP download
	client := resty.New()
	client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	client.SetRedirectPolicy(resty.FlexibleRedirectPolicy(10))

	resp, err := client.SetTimeout(30*time.Second).R().
		SetHeader("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7").
		SetHeader("Accept-Language", "zh,zh-CN;q=0.9,zh-TW;q=0.8,en;q=0.7,en-GB;q=0.6,en-US;q=0.5").
		SetHeader("Cache-Control", "max-age=0").
		SetHeader("Priority", "u=0, i").
		SetHeader("Sec-Ch-Ua", `"Microsoft Edge";v="143", "Chromium";v="143", "Not A(Brand";v="24"`).
		SetHeader("Sec-Ch-Ua-Mobile", "?0").
		SetHeader("Sec-Ch-Ua-Platform", `"macOS"`).
		SetHeader("Sec-Fetch-Dest", "document").
		SetHeader("Sec-Fetch-Mode", "navigate").
		SetHeader("Sec-Fetch-Site", "none").
		SetHeader("Sec-Fetch-User", "?1").
		SetHeader("Upgrade-Insecure-Requests", "1").
		SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0").
		SetOutput(tmpFile).
		Get(pdfURL)

	if err != nil {
		return fmt.Sprintf("[Debug: Download request failed: %v]", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return fmt.Sprintf("[Debug: Download status error: %d]", resp.StatusCode())
	}

	fileData, err := os.ReadFile(tmpFile)
	if err != nil {
		return fmt.Sprintf("[Debug: Read downloaded file failed: %v]", err)
	}

	if len(fileData) < 20 {
		return fmt.Sprintf("[Debug: File too small: %d bytes]", len(fileData))
	}

	header := string(fileData[:20])
	if !strings.HasPrefix(header, "%PDF") {
		preview := string(fileData)
		if len(preview) > 100 {
			preview = preview[:100]
		}
		logger.SugaredLogger.Warnf("Downloaded non-PDF content from %s: %s", pdfURL, preview)
		return fmt.Sprintf("[Debug: Invalid PDF header: %q, Length: %d]", header, len(fileData))
	}

	logger.SugaredLogger.Infof("PDF downloaded successfully to %s, size: %d bytes", tmpFile, len(fileData))
	return extractPdfText(tmpFile)
}

func ensureChromeExecPath() {
	if ChromeExecPath != "" {
		return
	}
	settingConfig := GetSettingConfig()
	if settingConfig == nil || settingConfig.Settings == nil {
		return
	}
	if settingConfig.Settings.BrowserPath == "" {
		return
	}
	ChromeExecPath = settingConfig.Settings.BrowserPath
	logger.SugaredLogger.Infof("Chrome executable path set from settings: %s", ChromeExecPath)
}

// downloadPdfWithChromedp uses headless Chrome to download PDF with JavaScript execution
func downloadPdfWithChromedp(pdfURL, destPath string) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(ChromeExecPath),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("ignore-certificate-errors", true),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer allocCancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Set timeout
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Navigate and wait for redirect/JS execution to complete
	var pdfData string
	err := chromedp.Run(ctx,
		chromedp.Navigate(pdfURL),
		chromedp.Sleep(5*time.Second), // Wait longer for JS to execute and redirect

		chromedp.ActionFunc(func(ctx context.Context) error {
			// Get the current URL after redirects
			var currentURL string
			if err := chromedp.Location(&currentURL).Do(ctx); err != nil {
				return err
			}
			logger.SugaredLogger.Infof("After JS execution, current URL: %s", currentURL)

			// Check page content - if it's a PDF viewer or embed
			var html string
			if err := chromedp.OuterHTML("html", &html).Do(ctx); err != nil {
				logger.SugaredLogger.Warnf("Failed to get HTML: %v", err)
			}

			// Try to find embedded PDF or iframe with PDF
			var embedSrc string
			chromedp.Evaluate(`
				(function() {
					// Check for embed tag
					var embed = document.querySelector('embed[type="application/pdf"]');
					if (embed && embed.src) return embed.src;
					
					// Check for object tag
					var obj = document.querySelector('object[type="application/pdf"]');
					if (obj && obj.data) return obj.data;
					
					// Check for iframe
					var iframe = document.querySelector('iframe');
					if (iframe && iframe.src && iframe.src.includes('.pdf')) return iframe.src;
					
					// Return current location if it's a PDF
					if (window.location.href.endsWith('.pdf')) return window.location.href;
					
					return '';
				})()
			`, &embedSrc).Do(ctx)

			if embedSrc != "" && embedSrc != "about:blank" {
				logger.SugaredLogger.Infof("Found embedded PDF at: %s", embedSrc)
				currentURL = embedSrc
			}

			// Try to fetch PDF directly using JavaScript with XMLHttpRequest
			// This preserves cookies and session from the browser context
			err := chromedp.Evaluate(`
				new Promise((resolve, reject) => {
					var xhr = new XMLHttpRequest();
					xhr.open('GET', '`+currentURL+`', true);
					xhr.responseType = 'arraybuffer';
					xhr.onload = function() {
						if (xhr.status === 200) {
							var bytes = new Uint8Array(xhr.response);
							var binary = '';
							for (var i = 0; i < bytes.byteLength; i++) {
								binary += String.fromCharCode(bytes[i]);
							}
							resolve(btoa(binary));
						} else {
							reject('HTTP ' + xhr.status);
						}
					};
					xhr.onerror = function() { reject('Network error'); };
					xhr.send();
				})
			`, &pdfData, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
				return p.WithAwaitPromise(true)
			}).Do(ctx)
			if err != nil {
				return fmt.Errorf("fetch PDF via XHR failed: %w", err)
			}
			return nil
		}),
	)

	if err != nil {
		return fmt.Errorf("chromedp run failed: %w", err)
	}

	if pdfData == "" {
		return fmt.Errorf("no PDF data received")
	}

	// Decode base64 and write to file
	decoded, err := base64.StdEncoding.DecodeString(pdfData)
	if err != nil {
		return fmt.Errorf("base64 decode failed: %w", err)
	}

	// Verify it's actually a PDF
	if len(decoded) < 4 || string(decoded[:4]) != "%PDF" {
		if len(decoded) > 100 {
			logger.SugaredLogger.Warnf("Downloaded content is not PDF: %s...", string(decoded[:100]))
		}
		return fmt.Errorf("downloaded content is not a valid PDF")
	}

	if err := os.WriteFile(destPath, decoded, 0644); err != nil {
		return fmt.Errorf("write file failed: %w", err)
	}

	logger.SugaredLogger.Infof("Successfully downloaded PDF via chromedp, size: %d bytes", len(decoded))
	return nil
}

func extractPdfText(pdfPath string) string {
	text, err := extractPdfTextWithLedong(pdfPath)
	if err != nil {
		return fmt.Sprintf("[Debug: PDF text extract failed: %v]", err)
	}
	result := strutil.Trim(text)
	if result == "" {
		return "[Debug: No text extracted from PDF]"
	}
	if looksLikeGarbledText(result) {
		return "[Debug: Extracted text appears garbled (likely missing ToUnicode or scanned PDF)]"
	}
	if len(result) > 1800 {
		result = result[:1800]
	}
	return result
}

func extractPdfTextWithLedong(pdfPath string) (string, error) {
	file, reader, err := pdf.Open(pdfPath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	var builder strings.Builder
	textReader, err := reader.GetPlainText()
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(&builder, textReader); err != nil {
		return "", err
	}
	return builder.String(), nil
}

func looksLikeGarbledText(s string) bool {
	if s == "" {
		return true
	}
	total := 0
	han := 0
	printable := 0
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' || r == ' ' {
			printable++
			continue
		}
		total++
		if unicode.Is(unicode.Han, r) {
			han++
			printable++
			continue
		}
		if r >= 0x20 && r <= 0x7E {
			printable++
		}
	}
	if total < 50 {
		return false
	}
	if han == 0 && printable < total/2 {
		return true
	}
	if han > 0 && han < total/40 && printable < total*3/4 {
		return true
	}
	return false
}
