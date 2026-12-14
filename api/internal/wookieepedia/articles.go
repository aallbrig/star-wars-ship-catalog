package wookieepedia

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const (
	articlesPerQuery = 20
	maxArticleBytes  = 16 << 20
)

// Article is the wikitext of one Starship's article, exactly as published.
type Article struct {
	StarshipID string
	Title      string
	Wikitext   string
}

type revisionsResponse struct {
	Query struct {
		Normalized []redirect `json:"normalized"`
		Redirects  []redirect `json:"redirects"`
		Pages      map[string]struct {
			Title     string `json:"title"`
			Revisions []struct {
				Slots struct {
					Main struct {
						Content string `json:"*"`
					} `json:"main"`
				} `json:"slots"`
			} `json:"revisions"`
		} `json:"pages"`
	} `json:"query"`
}

// FetchArticles returns the current wikitext of each article in pages (Starship id to title).
// It returns every article it could get, with an error describing any it could not.
func (c Client) FetchArticles(ctx context.Context, pages map[string]string) ([]Article, error) {
	ids := make([]string, 0, len(pages))
	for id := range pages {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var articles []Article
	var missing []string
	for start := 0; start < len(ids); start += articlesPerQuery {
		batch := ids[start:min(start+articlesPerQuery, len(ids))]
		got, err := c.fetchBatch(ctx, pages, batch)
		if err != nil {
			return articles, err
		}
		for _, id := range batch {
			a, ok := got[id]
			if !ok {
				missing = append(missing, pages[id])

				continue
			}
			articles = append(articles, a)
		}
	}
	if len(missing) > 0 {
		return articles, fmt.Errorf("%w: no article for %s", ErrResponse, strings.Join(missing, ", "))
	}

	return articles, nil
}

func (c Client) fetchBatch(ctx context.Context, pages map[string]string, ids []string) (map[string]Article, error) {
	titles := make([]string, 0, len(ids))
	for _, id := range ids {
		titles = append(titles, pages[id])
	}
	q := url.Values{
		"action": {"query"}, "format": {"json"}, "redirects": {"1"}, "prop": {"revisions"},
		"rvprop": {"content"}, "rvslots": {"main"}, "titles": {strings.Join(titles, "|")},
	}
	body, _, err := c.get(ctx, c.baseURL+"/api.php?"+q.Encode(), maxArticleBytes)
	if err != nil {
		return nil, err
	}
	var resp revisionsResponse
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrResponse, err)
	}
	byTitle := map[string]Article{}
	for _, p := range resp.Query.Pages {
		if len(p.Revisions) > 0 {
			byTitle[p.Title] = Article{Title: p.Title, Wikitext: p.Revisions[0].Slots.Main.Content}
		}
	}
	got := map[string]Article{}
	for _, id := range ids {
		if a, ok := byTitle[resolve(pages[id], resp.Query.Normalized, resp.Query.Redirects)]; ok {
			a.StarshipID = id
			got[id] = a
		}
	}

	return got, nil
}
