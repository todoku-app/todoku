package core

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
	"MrRSS/internal/todoku/paywall"
	"MrRSS/internal/utils/httputil"
	"MrRSS/internal/utils/textutil"
	"codeberg.org/readeck/go-readability/v2"
	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html/charset"
)

const maxArticleBytes = 10 << 20

func (h *Handler) FetchFullArticleContent(articleURL string) (string, error) {
	return h.FetchFullArticleContentWithFeed(articleURL, nil)
}

func (h *Handler) FetchFullArticleContentWithFeed(articleURL string, source *models.Feed) (string, error) {
	return h.FetchFullArticleContentContext(context.Background(), articleURL, source)
}

// FetchFullArticleContentContext fetches and extracts a page using the feed's network settings.
func (h *Handler) FetchFullArticleContentContext(ctx context.Context, articleURL string, source *models.Feed) (string, error) {
	content, _, err := h.FetchFullArticleAccess(ctx, articleURL, source)
	return content, err
}

// FetchFullArticleAccess は FetchFullArticleContentContext と同じだが、会員限定の記事かどうかも返す（todoku v0.2.5）。
// 会員限定の記事では、ページに本文が入っていても使わず、媒体が無料で出している冒頭（説明文）だけを返す。
func (h *Handler) FetchFullArticleAccess(ctx context.Context, articleURL string, source *models.Feed) (string, *PaywallInfo, error) {
	parsedURL, err := url.Parse(articleURL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return "", nil, fmt.Errorf("invalid article URL")
	}
	client, err := h.createArticleHTTPClient(source)
	if err != nil {
		return "", nil, err
	}
	options := database.FeedContentOptions{}
	if source != nil {
		options, err = h.DB.GetFeedContentOptions(ctx, source.ID)
		if err != nil {
			return "", nil, fmt.Errorf("read content options: %w", err)
		}
	}
	if err := options.Validate(); err != nil {
		return "", nil, err
	}
	if options.Cookie != nil {
		client = httputil.WithScopedCookie(client, options.CookieOrigin, *options.Cookie)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, articleURL, nil)
	if err != nil {
		return "", nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", httputil.BrowserUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("fetch page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", nil, fmt.Errorf("fetch page: HTTP %d", resp.StatusCode)
	}
	reader, err := charset.NewReader(io.LimitReader(resp.Body, maxArticleBytes+1), resp.Header.Get("Content-Type"))
	if err != nil {
		return "", nil, fmt.Errorf("decode page: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxArticleBytes+1))
	if err != nil {
		return "", nil, fmt.Errorf("read page: %w", err)
	}
	if len(body) > maxArticleBytes {
		return "", nil, fmt.Errorf("article exceeds 10 MB")
	}
	if paid, how := paywall.Detect(string(body), resp.Request.URL.String()); paid {
		lead := paywall.Lead(string(body))
		content := ""
		if lead != "" {
			content = "<p>" + html.EscapeString(lead) + "</p>"
		}
		return content, &PaywallInfo{Paid: true, How: how}, nil
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return "", nil, fmt.Errorf("parse page: %w", err)
	}
	base := resp.Request.URL
	if baseHref, exists := doc.Find("base[href]").First().Attr("href"); exists {
		if ref, err := base.Parse(baseHref); err == nil && (ref.Scheme == "http" || ref.Scheme == "https") {
			base = ref
		}
	}
	if strings.TrimSpace(options.RemoveSelector) != "" {
		matcher, _ := cascadia.Compile(options.RemoveSelector)
		doc.FindMatcher(matcher).Remove()
	}
	keepFirstStackedArticle(doc)
	normalizeArticleImages(doc, base)
	if strings.TrimSpace(options.ContentSelector) != "" {
		matcher, _ := cascadia.Compile(options.ContentSelector)
		selected := doc.FindMatcher(matcher)
		if selected.Length() == 0 {
			return "", nil, fmt.Errorf("content selector matched no elements")
		}
		var fragments strings.Builder
		selected.Each(func(_ int, selection *goquery.Selection) {
			// Nested matches are already included by their matching ancestor.
			if selection.ParentsMatcher(matcher).Length() > 0 {
				return
			}
			fragment, _ := goquery.OuterHtml(selection)
			fragments.WriteString(fragment)
		})
		content := textutil.PrepareArticleContent(removePageNoise(fragments.String()), base.String())
		if content == "" {
			return "", nil, fmt.Errorf("content selector produced empty content")
		}
		return content, nil, nil
	}

	page, err := doc.Html()
	if err != nil {
		return "", nil, fmt.Errorf("render page: %w", err)
	}
	extracted, extractErr := readability.FromReader(strings.NewReader(page), base)
	var output bytes.Buffer
	leadImageURL := ""
	if extractErr == nil {
		leadImageURL = extracted.ImageURL()
		extractErr = extracted.RenderHTML(&output)
	}
	content := output.String()
	if extractErr != nil || strings.TrimSpace(content) == "" {
		// Explicit semantic article containers are a useful fallback for short pages.
		content, _ = doc.Find("article,main,[role=main]").First().Html()
	}
	if strings.TrimSpace(leadImageURL) != "" && !strings.Contains(strings.ToLower(content), "<img") {
		if imageURL, err := base.Parse(html.UnescapeString(strings.TrimSpace(leadImageURL))); err == nil &&
			imageURL.Hostname() != "" && (imageURL.Scheme == "http" || imageURL.Scheme == "https") {
			content = `<p><img src="` + html.EscapeString(imageURL.String()) + `" alt=""></p>` + content
		}
	}
	content = removePageNoise(content)
	content = textutil.PrepareArticleContent(content, base.String())
	if strings.TrimSpace(content) == "" {
		return "", nil, fmt.Errorf("no readable article content")
	}
	return content, nil, nil
}

func normalizeArticleImages(doc *goquery.Document, base *url.URL) {
	doc.Find("img").Each(func(_ int, img *goquery.Selection) {
		attributes := make(map[string]string, len(img.Get(0).Attr))
		for _, attr := range img.Get(0).Attr {
			if attr.Namespace == "" {
				attributes[strings.ToLower(attr.Key)] = attr.Val
			}
		}
		source := textutil.ResolveArticleImageSource(attributes, base)
		if source == "" {
			srcset := img.AttrOr("data-srcset", img.AttrOr("srcset", ""))
			candidates := strings.Split(srcset, ",")
			if len(candidates) > 0 {
				parts := strings.Fields(candidates[len(candidates)-1])
				if len(parts) > 0 {
					source = parts[0]
				}
			}
		}
		if resolved, err := base.Parse(source); source != "" && err == nil && resolved.Hostname() != "" && (resolved.Scheme == "http" || resolved.Scheme == "https") {
			img.SetAttr("src", resolved.String())
			img.RemoveAttr("srcset").RemoveAttr("sizes").RemoveAttr("loading")
			// Readability must not replace the selected source with another
			// lazy attribute (for example a Discuz thumbnail on a lazy image).
			for _, attr := range []string{"data-src", "data-original", "data-lazy-src", "data-actualsrc", "data-original-src", "data-srcset", "zoomfile", "file"} {
				img.RemoveAttr(attr)
			}
		}
	})
}

// PaywallInfo は、全文を取ったときに分かった、会員限定かどうか（todoku v0.2.5）。
type PaywallInfo struct {
	Paid bool
	How  string
}
