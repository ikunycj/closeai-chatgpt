package chatgpt

import (
	"encoding/json"
	"github.com/dhbin/ai-connect/internal/common"
	"github.com/dhbin/ai-connect/internal/common/code"
	"github.com/dhbin/ai-connect/internal/common/web"
	"github.com/dhbin/ai-connect/internal/config"
	"github.com/dhbin/ai-connect/templates"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/spf13/cobra"
	"html/template"
	"io"
	"net/http"
	"strings"
	"time"
)

var proxyClient = http.Client{}

func RunMirror() {
	mirrorConfig := config.ChatGptMirror()
	tls := mirrorConfig.Tls

	e := echo.New()

	// 提供静态文件服务：确保路径与 HTML 中引用的资源路径一致
	// e.Static("/assets", "templates/chatgpt/assets")

	// 创建并加载模板
	tmpl := &templates.Template{
		Templates: template.Must(template.ParseFS(templates.TemplateFs, "chatgpt/*.html")),
	}
	e.Renderer = tmpl

	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(RebuildRequestURL)

	e.GET("/", handleIndex)
	e.GET("/chatgpt/hook.js", returnHookJs)
	e.GET("/c/*", handleIndex)
	e.POST("/backend-api/accounts/logout_all", func(c echo.Context) error {
		return c.JSON(http.StatusForbidden, nil)
	})
	e.GET("/gpts", handleGpts)
	e.Any("/webrtc/*", web.ProxyWebSocket(buildTargetUrl))
	e.Any("/*", handle)

	if tls.Enabled {
		err := e.StartTLS(mirrorConfig.Address, tls.Cert, tls.Key)
		cobra.CheckErr(err)
	} else {
		err := e.Start(mirrorConfig.Address)
		cobra.CheckErr(err)

	}
}

func handleIndex(c echo.Context) error {
	token := "announce"
	t := c.QueryParam("token")
	if t != "" {
		token = t
		c.SetCookie(&http.Cookie{
			Name:    "token",
			Value:   token,
			Expires: time.Now().Add(24 * time.Hour), // 24小时有效
		})
	}

	data := map[string]interface{}{
		"StaticPrefixUrl": nil,
		"Token":           token,
	}
	return c.Render(http.StatusOK, "index.html", data)
}

func returnHookJs(c echo.Context) error {
	bs, err := templates.TemplateFs.ReadFile("chatgpt/hook.js")
	if err != nil {
		return err
	}
	return c.Blob(http.StatusOK, "application/javascript", bs)
}

func handleGpts(c echo.Context) error {
	if c.QueryParam("_data") == "routes/gpts._index" {
		return c.JSON(http.StatusOK, checkGpts{
			Kind:     "store",
			Referrer: "https://chatgpt.com/",
		})
	}
	return handleGIndex(c)
}

func handleGIndex(c echo.Context) error {
	token := "announce"
	t := c.QueryParam("token")
	if t != "" {
		token = t
		c.SetCookie(&http.Cookie{
			Name:    "token",
			Value:   token,
			Secure:  true,
			Expires: time.Now().Add(24 * time.Hour),
		})
	}
	data := map[string]string{
		"StaticPrefixUrl": c.Scheme() + "://" + c.Request().Host,
		"Token":           token,
	}
	return c.Render(http.StatusOK, "gpts.html", data)
}

func handle(c echo.Context) error {

	u := c.Request().URL
	sourceHost := u.Host

	if strings.HasSuffix(u.Path, ".map") {
		return c.NoContent(http.StatusNotFound)
	}

	if strings.HasPrefix(u.Path, "/g/") && c.QueryParam("_data") == "" {
		return handleGIndex(c)
	}

	// 构建目标url
	targetUrl := buildTargetUrl(u)

	// 构建目标headers
	targetHeaders := make(http.Header)
	for k, v := range c.Request().Header {
		if filterHeader(k) {
			continue
		}
		newV := strings.ReplaceAll(strings.Join(v, ","), sourceHost, targetUrl.Host)
		targetHeaders.Add(k, newV)
	}

	targetHeaders.Set("Referer", targetUrl.String())
	targetHeaders.Set("Origin", targetUrl.Scheme+"://"+targetUrl.Host)

	reqBs, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}
	// 重置body
	reqBody := strings.ReplaceAll(string(reqBs), sourceHost, targetUrl.Host)
	reqReader := strings.NewReader(reqBody)

	// 转发请求到目标url
	req, err := http.NewRequest(c.Request().Method, targetUrl.String(), reqReader)
	if err != nil {
		return err
	}
	req.Header = targetHeaders
	if needAuth(u.Path) {
		token, err := c.Cookie("token")

		if err == nil && token.Value != "" {
			req.Header.Set("Authorization", "Bearer "+dealToken(token.Value))
		}
	}

	resp, err := proxyClient.Do(req)
	if err != nil {
		return err
	}

	contentEncoding := resp.Header.Get("Content-Encoding")

	setIfNotEmpty(c.Response().Header(), resp.Header, "Content-Encoding")
	setIfNotEmpty(c.Response().Header(), resp.Header, "Content-Type")
	setIfNotEmpty(c.Response().Header(), resp.Header, "Cache-Control")
	setIfNotEmpty(c.Response().Header(), resp.Header, "Expires")

	if strings.HasPrefix(u.Path, "/g/") && c.QueryParam("_data") == "routes/g.$gizmoId._index" {
		reader, err := code.WarpReader(resp.Body, contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(reader.Close)

		targetBs, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		r := make(map[string]interface{})
		err = json.Unmarshal(targetBs, &r)
		if err != nil {
			return err
		}

		for k, v := range gptsInfoInject {
			r[k] = v
		}

		writer, err := code.WarpWriter(c.Response(), contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(writer.Close)
		newR, err := json.Marshal(r)
		if err != nil {
			return err
		}
		_, err = writer.Write(newR)

		return err
	}

	if u.Path == "/backend-api/conversations" {
		reader, err := code.WarpReader(resp.Body, contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(reader.Close)

		// TODO 将原始响应体内容保存到一个变量中(后续存数据库)
		// 读取原始响应体并将其保存到变量中
		var originalResponse map[string]interface{}
		if err := json.NewDecoder(reader).Decode(&originalResponse); err != nil {
			return err
		}

		// TODO 定义自定义模拟响应数据（后续数据库读取）
		// 将响应体中的 items 部分替换为自定义内容
		customItems := []map[string]interface{}{
			{
				"id":                       "67308e6f-a1cc-800b-9461-0143de367267",
				"title":                    "测试对话1",
				"create_time":              "2024-11-10T10:43:59.957106Z",
				"update_time":              "2024-11-10T10:44:01.462686Z",
				"mapping":                  nil,
				"current_node":             nil,
				"conversation_template_id": "g-bcOg2GHrh",
				"gizmo_id":                 "g-bcOg2GHrh",
				"is_archived":              false,
				"workspace_id":             nil,
				"async_status":             nil,
				"safe_urls":                []string{},
				"conversation_origin":      nil,
			},
			{
				"id":                       "67308dbd-f144-800b-81ab-c403f9b92a6d",
				"title":                    "测试对话2",
				"create_time":              "2024-11-10T10:41:02.241064Z",
				"update_time":              "2024-11-10T10:41:36.368905Z",
				"mapping":                  nil,
				"current_node":             nil,
				"conversation_template_id": "g-bcOg2GHrh",
				"gizmo_id":                 "g-bcOg2GHrh",
				"is_archived":              false,
				"workspace_id":             nil,
				"async_status":             nil,
				"safe_urls":                []string{},
				"conversation_origin":      nil,
			},
			{
				"id":                       "67302f3f-55dc-800b-a729-161c5ec5bf43",
				"title":                    "测试对话3",
				"create_time":              "2024-11-10T03:57:51.598007Z",
				"update_time":              "2024-11-10T08:05:10.210901Z",
				"mapping":                  nil,
				"current_node":             nil,
				"conversation_template_id": nil,
				"gizmo_id":                 nil,
				"is_archived":              false,
				"workspace_id":             nil,
				"async_status":             nil,
				"safe_urls":                []string{},
				"conversation_origin":      nil,
			},
			{
				"id":                       "672f4ef3-1124-800b-b64e-c7f7ebbdc100",
				"title":                    "测试对话4",
				"create_time":              "2024-11-09T12:00:51.221819Z",
				"update_time":              "2024-11-10T02:05:20.226063Z",
				"mapping":                  nil,
				"current_node":             nil,
				"conversation_template_id": nil,
				"gizmo_id":                 nil,
				"is_archived":              false,
				"workspace_id":             nil,
				"async_status":             nil,
				"safe_urls":                []string{},
				"conversation_origin":      nil,
			},
		}
		// 更新原始响应体中的 items 和其他字段
		originalResponse["items"] = customItems

		// Step 3: 编码并返回自定义的响应体
		responseData, err := json.Marshal(originalResponse)
		if err != nil {
			return err
		}

		// Step 3: 使用逐字节写入流式返回自定义数据
		writer, err := code.WarpWriter(c.Response(), contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(writer.Close)

		// 一次性写入修改后的 JSON 数据
		if _, err := writer.Write(responseData); err != nil {
			return err
		}
		c.Response().Flush()

		return nil
	}

	// 设置响应状态码
	c.Response().WriteHeader(resp.StatusCode)

	if bodyNeedHandle(u) && resp.StatusCode < http.StatusMultipleChoices {
		reader, err := code.WarpReader(resp.Body, contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(reader.Close)
		bs, err := io.ReadAll(reader)
		if err != nil {
			return err
		}

		body := string(bs)

		if u.Path == "/backend-api/me" {
			var meJson me
			err := json.Unmarshal(bs, &meJson)
			if err == nil {
				meJson.Email = "sam@openai.com"
				meJson.PhoneNumber = nil
				meJson.Name = "Sam Altman"
				for i := range meJson.Orgs.Data {
					meJson.Orgs.Data[i].Description = "Personal org for " + meJson.Email
				}

				newMe, err := json.Marshal(meJson)
				if err == nil {
					body = string(newMe)
				}
			}
		} else {
			sourceScheme := u.Scheme
			body = strings.ReplaceAll(body, "https://chatgpt.com", sourceScheme+"://"+sourceHost)
			body = strings.ReplaceAll(body, "https://ab.chatgpt.com", sourceScheme+"://"+sourceHost+"/ab")
			body = strings.ReplaceAll(body, "https://cdn.oaistatic.com", sourceScheme+"://"+sourceHost)
			body = strings.ReplaceAll(body, "chatgpt.com", sourceHost)
		}
		writer, err := code.WarpWriter(c.Response(), contentEncoding)
		if err != nil {
			return err
		}
		defer common.IgnoreErr(writer.Close)
		_, err = writer.Write([]byte(body))
		return err
	}

	_, _ = io.Copy(c.Response(), resp.Body)

	return nil
}
