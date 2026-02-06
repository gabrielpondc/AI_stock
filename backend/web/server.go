package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"go-stock/backend/data"
	"go-stock/backend/events"
	"go-stock/backend/util"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type WebServer struct {
	app    interface{}
	assets fs.FS
}

func NewWebServer(app interface{}, assets fs.FS) *WebServer {
	return &WebServer{
		app:    app,
		assets: assets,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *WebServer) Start(address string) error {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.CORS())
	// e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Serve static files from embedded FS
	subFS, err := fs.Sub(s.assets, "frontend/dist")
	if err != nil {
		return err
	}

	// Custom handler to serve index.html for unknown routes (SPA support)
	fileServer := http.FileServer(http.FS(subFS))
	e.GET("/*", func(c echo.Context) error {
		path := c.Request().URL.Path
		// Check if file exists in FS
		_, err := subFS.Open(path[1:])
		if err != nil && path != "/" {
			// Serve index.html for SPA routes
			c.Request().URL.Path = "/"
		}
		fileServer.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	e.POST("/api/call", s.handleCall)
	e.GET("/ws", s.handleWS)
	e.GET("/api/chat", s.streamChatHandler)
	e.POST("/api/conversation", s.conversationHandler)

	fmt.Printf("Web server started at http://%s\n", address)
	return e.Start(address)
}

func (s *WebServer) conversationHandler(c echo.Context) error {
	var req struct {
		Question     string                   `json:"question"`
		History      []map[string]interface{} `json:"history"`
		AiConfigId   int                      `json:"aiConfigId"`
		SystemPrompt string                   `json:"systemPrompt"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().Header().Set("X-Accel-Buffering", "no")

	appValue := reflect.ValueOf(s.app)
	if appValue.Kind() != reflect.Ptr {
		return c.String(http.StatusInternalServerError, "Internal server error: app is not a pointer")
	}

	// Get context
	ctxMethod := appValue.MethodByName("LifecycleContext")
	if !ctxMethod.IsValid() {
		return c.String(http.StatusInternalServerError, "Internal server error: LifecycleContext method not found")
	}
	ctxResult := ctxMethod.Call(nil)
	if len(ctxResult) == 0 {
		return c.String(http.StatusInternalServerError, "Internal server error: LifecycleContext returned no value")
	}
	ctx, ok := ctxResult[0].Interface().(context.Context)
	if !ok {
		return c.String(http.StatusInternalServerError, "Internal server error: could not cast to context.Context")
	}

	o := data.NewDeepSeekOpenAi(ctx, req.AiConfigId)

	// Combine history with the new question
	messages := req.History
	if sp := strings.TrimSpace(req.SystemPrompt); sp != "" {
		systemMsg := map[string]interface{}{"role": "system", "content": "你是一个资深职业股票代理人，能够从下述信息中为客户解答问题" + util.GetDateAndTradingDayPrompt() + sp}
		messages = append([]map[string]interface{}{systemMsg}, messages...)
	}
	messages = append(messages, map[string]interface{}{"role": "user", "content": req.Question})

	ch := make(chan map[string]any, 512)

	go func() {
		defer close(ch)
		data.AskAi(o, nil, messages, ch, req.Question)
	}()

	flusher, ok := c.Response().Writer.(http.Flusher)
	if !ok {
		return c.String(http.StatusInternalServerError, "Streaming unsupported!")
	}

	for msg := range ch {
		jsonData, err := json.Marshal(msg)
		if err != nil {
			continue
		}
		fmt.Fprintf(c.Response().Writer, "data: %s\n\n", jsonData)
		flusher.Flush()
	}

	fmt.Fprintf(c.Response().Writer, "data: [DONE]\n\n")
	flusher.Flush()

	return nil
}

func (s *WebServer) streamChatHandler(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().Header().Set("X-Accel-Buffering", "no")

	stock := c.QueryParam("stock")
	stockCode := c.QueryParam("stockCode")
	question := c.QueryParam("question")
	aiConfigId, _ := strconv.Atoi(c.QueryParam("aiConfigId"))
	sysPromptIdStr := c.QueryParam("sysPromptId")
	enableTools, _ := strconv.ParseBool(c.QueryParam("enableTools"))

	var sysPromptId *int
	if sysPromptIdStr != "" {
		id, err := strconv.Atoi(sysPromptIdStr)
		if err == nil {
			pId := id
			sysPromptId = &pId
		}
	}

	appValue := reflect.ValueOf(s.app)
	if appValue.Kind() != reflect.Ptr {
		return c.String(http.StatusInternalServerError, "Internal server error: app is not a pointer")
	}

	// Get context
	ctxMethod := appValue.MethodByName("LifecycleContext")
	if !ctxMethod.IsValid() {
		return c.String(http.StatusInternalServerError, "Internal server error: LifecycleContext method not found")
	}
	ctxResult := ctxMethod.Call(nil)
	if len(ctxResult) == 0 {
		return c.String(http.StatusInternalServerError, "Internal server error: LifecycleContext returned no value")
	}
	ctx, ok := ctxResult[0].Interface().(context.Context)
	if !ok {
		return c.String(http.StatusInternalServerError, "Internal server error: could not cast to context.Context")
	}

	// Get AiTools
	aiToolsField := appValue.Elem().FieldByName("AiTools")
	if !aiToolsField.IsValid() {
		return c.String(http.StatusInternalServerError, "Internal server error: AiTools field not found")
	}
	aiTools, ok := aiToolsField.Interface().([]data.Tool)
	if !ok {
		return c.String(http.StatusInternalServerError, "Internal server error: could not cast to []data.Tool")
	}

	var msgs <-chan map[string]any
	if enableTools {
		msgs = data.NewDeepSeekOpenAi(ctx, aiConfigId).NewChatStream(stock, stockCode, question, sysPromptId, nil, aiTools)
	} else {
		msgs = data.NewDeepSeekOpenAi(ctx, aiConfigId).NewChatStream(stock, stockCode, question, sysPromptId, nil, []data.Tool{})
	}

	flusher, ok := c.Response().Writer.(http.Flusher)
	if !ok {
		return c.String(http.StatusInternalServerError, "Streaming unsupported!")
	}

	for msg := range msgs {
		jsonData, err := json.Marshal(msg)
		if err != nil {
			// log the error but continue
			continue
		}
		fmt.Fprintf(c.Response().Writer, "data: %s\n\n", jsonData)
		flusher.Flush()
	}

	fmt.Fprintf(c.Response().Writer, "data: [DONE]\n\n")
	flusher.Flush()

	return nil
}

func (s *WebServer) handleCall(c echo.Context) error {
	var req struct {
		Method string            `json:"method"`
		Args   []json.RawMessage `json:"args"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}

	v := reflect.ValueOf(s.app)
	m := v.MethodByName(req.Method)
	if !m.IsValid() {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "method not found: " + req.Method})
	}

	mType := m.Type()

	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	usesContext := mType.NumIn() > 0 && mType.In(0) == contextType
	expectedArgs := mType.NumIn()
	if usesContext {
		expectedArgs--
	}

	if expectedArgs != len(req.Args) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid number of arguments for %s: expected %d, got %d", req.Method, mType.NumIn(), len(req.Args))})
	}

	in := make([]reflect.Value, 0, mType.NumIn())
	if usesContext {
		in = append(in, reflect.ValueOf(context.Background()))
	}

	for i := 0; i < len(req.Args); i++ {
		argIndex := i
		if usesContext {
			argIndex++
		}
		argType := mType.In(argIndex)
		argVal := reflect.New(argType).Interface()
		if err := json.Unmarshal(req.Args[i], argVal); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("failed to unmarshal argument %d for %s: %v", i, req.Method, err)})
		}
		in = append(in, reflect.ValueOf(argVal).Elem())
	}

	out := m.Call(in)

	if len(out) == 0 {
		return c.NoContent(http.StatusOK)
	}

	if len(out) == 1 {
		return c.JSON(http.StatusOK, out[0].Interface())
	}

	res := make([]interface{}, len(out))
	for i, val := range out {
		res[i] = val.Interface()
	}

	return c.JSON(http.StatusOK, res)
}

func (s *WebServer) handleWS(c echo.Context) error {
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	events.GetHub().Register(conn)
	// Send an initial loading-done signal to web clients so the UI exits the loading state
	initialMsg := map[string]interface{}{
		"event": "loadingMsg",
		"data":  "done",
	}
	if err := conn.WriteJSON(initialMsg); err != nil {
		// Ignore write errors; client might have disconnected
	}
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			events.GetHub().Unregister(conn)
			break
		}
		events.GetHub().BroadcastRaw(msg)
	}
	return nil
}
