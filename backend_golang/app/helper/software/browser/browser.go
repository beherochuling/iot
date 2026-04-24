package browser

import (
	"beesoft.ink/application/charge/app/helper/protocol/http"
	"context"
	"fmt"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"log"
	"time"
)

func NewBrowser(ctx context.Context) *Browser {
	return &Browser{
		ctx: ctx,

		Endpoint: "http://localhost:9222",
	}
}

type Browser struct {
	ctx context.Context

	Endpoint string
}

func (r *Browser) GetInformation() (*Information, error) {
	var information Information

	err := http.NewClient(&http.Config{
		Endpoint: r.Endpoint,
	}).GetJSON(r.ctx, "/json/version", &information)
	if err != nil {
		return nil, fmt.Errorf("获取浏览器版本信息失败: %w", err)
	}

	return &information, nil
}
func (r *Browser) GetWebsocketUrl() (string, error) {
	information, err := r.GetInformation()
	if err != nil {
		return "", fmt.Errorf("获取浏览器信息失败: %w", err)
	}

	return information.WebSocketDebuggerURL, nil
}

func (r *Browser) GetDefaultOpts() []chromedp.ExecAllocatorOption {
	return append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoDefaultBrowserCheck,                       // 禁用默认浏览器检查
		chromedp.DisableGPU,                                  // 禁用GPU加速
		chromedp.Flag("no-sandbox", true),                    // 禁用沙箱
		chromedp.Flag("disable-setuid-sandbox", true),        // Linux专用
		chromedp.Flag("remote-debugging-address", "0.0.0.0"), // 允许所有IP连接
		chromedp.Flag("disable-web-security", true),          // 禁用同源策略
		chromedp.Flag("disable-site-isolation-trials", true), // 禁用站点隔离
		chromedp.Flag("headless", false),                     // 显示浏览器界面
		chromedp.Flag("disable-dev-shm-usage", true),         // 解决容器内存问题
		chromedp.Flag("ignore-certificate-errors", true),     // 忽略证书错误
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
		chromedp.ProxyServer("http://proxy.example.com:8080"),
		chromedp.WindowSize(1920, 1080),
	)
}

func (r *Browser) Exec(uri string) {
	// #### chromedp context
	ctx, cancel := chromedp.NewExecAllocator(r.ctx, r.GetDefaultOpts()...)
	defer cancel()
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	var html string
	err := chromedp.Run(ctx, chromedp.Navigate(uri),
		chromedp.WaitVisible(`body`, chromedp.ByQuery),
		chromedp.OuterHTML(`html`, &html),
	)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(html)
}

func (r *Browser) Remote(uri string) error {
	// #### remoteUrl
	remoteURL, err := r.GetWebsocketUrl()
	if err != nil {
		log.Fatal(err)
		return err
	}

	// #### context
	ctx, cancelBase := context.WithCancel(r.ctx)
	defer cancelBase()
	ctx, cancelTimeout := context.WithTimeout(ctx, 30*time.Second)
	defer cancelTimeout()

	// #### chromedp context
	ctx, cancelAlloc := chromedp.NewRemoteAllocator(ctx, remoteURL)
	defer cancelAlloc()
	ctx, cancelBrowser := chromedp.NewContext(ctx)
	defer cancelBrowser()

	// ####
	var nodes []*cdp.Node
	err = chromedp.Run(ctx, chromedp.Navigate(uri),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Nodes("h1", &nodes, chromedp.ByQuery),
	)
	if err != nil {
		log.Fatal(err)
		return err
	}

	if len(nodes) > 0 {
		log.Printf("Found H1: %s", nodes[0].Children[0].NodeValue)
	}

	return nil
}

// ws://localhost:9222/devtools/browser/862d3747-cb23-4ae0-8e14-0c0a65cdd84d
