// Package wookieepedia fetches each Starship's lead picture from Wookieepedia (a MediaWiki wiki)
// with plain net/http: one query for every article's lead image, then one download per picture.
package wookieepedia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// DefaultBaseURL is Wookieepedia.
const DefaultBaseURL = "https://starwars.fandom.com"

const (
	thumbWidth      = "800"
	maxQueryBytes   = 2 << 20
	maxPictureBytes = 8 << 20
	userAgent       = "starship-catalog-ingest/1.0"
)

// ErrResponse is returned when the wiki answers with something unexpected.
var ErrResponse = errors.New("unexpected wookieepedia response")

// Picture is one Starship's downloaded lead picture and the article it is credited to.
type Picture struct {
	StarshipID  string
	CreditTitle string
	CreditURL   string
	SourceURL   string
	ContentType string
	Data        []byte
}

// Client talks to a MediaWiki at baseURL.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a Client for baseURL (DefaultBaseURL in production) using httpClient.
func NewClient(baseURL string, httpClient *http.Client) Client {
	return Client{baseURL: strings.TrimSuffix(baseURL, "/"), http: httpClient}
}

type queryResponse struct {
	Query struct {
		Normalized []redirect `json:"normalized"`
		Redirects  []redirect `json:"redirects"`
		Pages      map[string]struct {
			Title     string `json:"title"`
			Thumbnail *struct {
				Source string `json:"source"`
			} `json:"thumbnail"`
		} `json:"pages"`
	} `json:"query"`
}

// resolve follows title through the wiki's normalisation, then its redirect.
func resolve(title string, normalized, redirects []redirect) string {
	for _, hops := range [][]redirect{normalized, redirects} {
		for _, h := range hops {
			if h.From == title {
				title = h.To
			}
		}
	}

	return title
}

type redirect struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type lead struct {
	title  string
	source string
}

// FetchPictures downloads the lead picture of each article in pages (Starship id to article
// title). It returns every picture it could get, with an error describing any it could not.
func (c Client) FetchPictures(ctx context.Context, pages map[string]string) ([]Picture, error) {
	leads, err := c.leadImages(ctx, pages)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(pages))
	for id := range pages {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var pictures []Picture
	var errs []error
	for _, id := range ids {
		l, ok := leads[pages[id]]
		if !ok {
			errs = append(errs, fmt.Errorf("%w: no lead image for %q", ErrResponse, pages[id]))

			continue
		}
		contentType, data, err := c.download(ctx, l.source)
		if err != nil {
			errs = append(errs, fmt.Errorf("starship %s: %w", id, err))

			continue
		}
		pictures = append(pictures, Picture{
			StarshipID: id, CreditTitle: l.title, CreditURL: c.articleURL(l.title),
			SourceURL: l.source, ContentType: contentType, Data: data,
		})
	}

	return pictures, errors.Join(errs...)
}

func (c Client) articleURL(title string) string {
	return c.baseURL + "/wiki/" + url.PathEscape(strings.ReplaceAll(title, " ", "_"))
}

// leadImages maps each requested title to its article's lead image, following redirects.
func (c Client) leadImages(ctx context.Context, pages map[string]string) (map[string]lead, error) {
	titles := make([]string, 0, len(pages))
	for _, t := range pages {
		titles = append(titles, t)
	}
	slices.Sort(titles)
	q := url.Values{
		"action": {"query"}, "format": {"json"}, "redirects": {"1"}, "prop": {"pageimages"},
		"piprop": {"thumbnail"}, "pithumbsize": {thumbWidth}, "titles": {strings.Join(titles, "|")},
	}
	body, _, err := c.get(ctx, c.baseURL+"/api.php?"+q.Encode(), maxQueryBytes)
	if err != nil {
		return nil, err
	}
	var resp queryResponse
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrResponse, err)
	}
	byTitle := map[string]lead{}
	for _, p := range resp.Query.Pages {
		if p.Thumbnail != nil && p.Thumbnail.Source != "" {
			byTitle[p.Title] = lead{title: p.Title, source: p.Thumbnail.Source}
		}
	}
	leads := map[string]lead{}
	for _, t := range titles {
		if l, ok := byTitle[resolve(t, resp.Query.Normalized, resp.Query.Redirects)]; ok {
			leads[t] = l
		}
	}

	return leads, nil
}

func (c Client) download(ctx context.Context, source string) (string, []byte, error) {
	body, contentType, err := c.get(ctx, source, maxPictureBytes)
	if err != nil {
		return "", nil, err
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		return "", nil, fmt.Errorf("%w: %s is %q, not an image", ErrResponse, source, contentType)
	}

	return mediaType, body, nil
}

func (c Client) get(ctx context.Context, target string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil, "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get %s: %w", target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%w: %s answered %d", ErrResponse, target, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", fmt.Errorf("read %s: %w", target, err)
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("%w: %s is larger than %d bytes", ErrResponse, target, limit)
	}

	return body, resp.Header.Get("Content-Type"), nil
}
