// Package wookieepedia reads Starships' articles from Wookieepedia (starwars.fandom.com) through
// its MediaWiki API: each article's wikitext, for Factions, and the picture it leads with. Text is
// CC BY-SA; pictures are fetched at ingest for a non-commercial fan catalog and credited to their
// article, never stored in the repository.
package wookieepedia

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/aallbrig/developer_town_interview/api/internal/fetch"
)

// DefaultBaseURL is Wookieepedia's origin.
const DefaultBaseURL = "https://starwars.fandom.com"

const (
	pagesPerQuery   = 20
	thumbWidth      = "800"
	maxQueryBytes   = 16 << 20
	maxPictureBytes = 8 << 20
)

// rasterTypes are the picture formats kept. The API serves pictures from its own origin, so a
// format that can carry script (SVG) is refused.
var rasterTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// ErrResponse is an answer that is not what was asked for: a failed request, a missing article
// or picture, or a picture that is not an image.
var ErrResponse = fetch.ErrResponse

// Page is one Starship's article: its title after redirects, its wikitext and its lead image.
type Page struct {
	StarshipID string
	Title      string
	Wikitext   string
	// ImageURL is the lead image's thumbnail; "" when the article has none.
	ImageURL string
}

// Picture is a Starship's picture, credited to the article it leads.
type Picture struct {
	StarshipID  string
	CreditTitle string
	CreditURL   string
	SourceURL   string
	ContentType string
	Data        []byte
}

// Client reads Wookieepedia.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a Client for the wiki at baseURL.
func NewClient(baseURL string, httpClient *http.Client) Client {
	return Client{baseURL: strings.TrimSuffix(baseURL, "/"), http: httpClient}
}

type redirect struct {
	From string `json:"from"`
	To   string `json:"to"`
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

// resolve follows a requested title through the wiki's normalisation and redirects.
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

// FetchPages reads the article for each Starship id in pages (id to title), a few per request.
// It returns every article it got; one it could not get makes the error non-nil too.
func (c Client) FetchPages(ctx context.Context, pages map[string]string) ([]Page, error) {
	ids := make([]string, 0, len(pages))
	for id := range pages {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var got []Page
	var missing []string
	for batch := range slices.Chunk(ids, pagesPerQuery) {
		byID, err := c.fetchBatch(ctx, pages, batch)
		if err != nil {
			return got, err
		}
		for _, id := range batch {
			if p, ok := byID[id]; ok {
				got = append(got, p)
			} else {
				missing = append(missing, pages[id])
			}
		}
	}
	if len(missing) > 0 {
		return got, fmt.Errorf("%w: no article for %s", ErrResponse, strings.Join(missing, ", "))
	}

	return got, nil
}

// FetchPicture downloads the picture a page leads with.
func (c Client) FetchPicture(ctx context.Context, page Page) (Picture, error) {
	if page.ImageURL == "" {
		return Picture{}, fmt.Errorf("%w: %q has no lead image", ErrResponse, page.Title)
	}
	data, contentType, err := fetch.Get(ctx, c.http, page.ImageURL, maxPictureBytes)
	if err != nil {
		return Picture{}, err
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !slices.Contains(rasterTypes, mediaType) {
		return Picture{}, fmt.Errorf("%w: %s is %q, not a raster image", ErrResponse, page.ImageURL, contentType)
	}

	return Picture{
		StarshipID: page.StarshipID, CreditTitle: page.Title,
		CreditURL: c.baseURL + "/wiki/" + url.PathEscape(strings.ReplaceAll(page.Title, " ", "_")),
		SourceURL: page.ImageURL, ContentType: mediaType, Data: data,
	}, nil
}

func (c Client) fetchBatch(ctx context.Context, pages map[string]string, ids []string) (map[string]Page, error) {
	titles := make([]string, 0, len(ids))
	for _, id := range ids {
		titles = append(titles, pages[id])
	}
	q := url.Values{
		"action": {"query"}, "format": {"json"}, "redirects": {"1"}, "titles": {strings.Join(titles, "|")},
		"prop": {"revisions|pageimages"}, "rvprop": {"content"}, "rvslots": {"main"},
		"piprop": {"thumbnail"}, "pithumbsize": {thumbWidth},
	}
	body, _, err := fetch.Get(ctx, c.http, c.baseURL+"/api.php?"+q.Encode(), maxQueryBytes)
	if err != nil {
		return nil, err
	}
	var resp queryResponse
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrResponse, err)
	}
	byTitle := map[string]Page{}
	for _, p := range resp.Query.Pages {
		if len(p.Revisions) == 0 {
			continue
		}
		page := Page{Title: p.Title, Wikitext: p.Revisions[0].Slots.Main.Content}
		if p.Thumbnail != nil {
			page.ImageURL = p.Thumbnail.Source
		}
		byTitle[p.Title] = page
	}
	byID := map[string]Page{}
	for _, id := range ids {
		if p, ok := byTitle[resolve(pages[id], resp.Query.Normalized, resp.Query.Redirects)]; ok {
			p.StarshipID = id
			byID[id] = p
		}
	}

	return byID, nil
}
