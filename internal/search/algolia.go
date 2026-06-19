package search

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

const algoliaURL = "https://hn.algolia.com/api/v1/search"

// Hit is a story result from the HN Algolia search API.
type Hit struct {
	ObjectID    string `json:"objectID"`
	Title       string `json:"title"`
	URL         string `json:"url,omitempty"`
	Points      int    `json:"points"`
	NumComments int    `json:"num_comments"`
	Author      string `json:"author"`
	CreatedAt   int64  `json:"created_at_i"`
	StoryID     int    `json:"story_id"`
}

func (h Hit) ID() int {
	if h.StoryID != 0 {
		return h.StoryID
	}
	id, _ := strconv.Atoi(h.ObjectID)
	return id
}

// Result wraps Algolia search response hits.
type Result struct {
	Query   string `json:"query"`
	Tag     string `json:"tag,omitempty"`
	Days    int    `json:"days"`
	Count   int    `json:"count"`
	Stories []Hit  `json:"stories"`
}

// Client searches HN via Algolia (supports date ranges beyond Firebase feeds).
type Client struct {
	http *resty.Client
}

func New() *Client {
	return &Client{
		http: resty.New().
			SetTimeout(30*time.Second).
			SetHeader("Accept", "application/json").
			SetHeader("User-Agent", "hn-cli/1.0 (https://github.com/mish/tools/hn)"),
	}
}

// SearchOptions configures an Algolia query.
type SearchOptions struct {
	Query     string
	Tag       string // e.g. story, show_hn, ask_hn, comment
	Days      int    // lookback window; 0 = no date filter
	Limit     int
	Page      int
	MinPoints int
}

type algoliaResponse struct {
	Hits []Hit `json:"hits"`
}

func (c *Client) Search(opts SearchOptions) (*Result, error) {
	if opts.Limit <= 0 {
		opts.Limit = 50
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}

	params := url.Values{}
	params.Set("query", opts.Query)
	if opts.Tag != "" {
		params.Set("tags", opts.Tag)
	}
	if opts.Days > 0 {
		cutoff := time.Now().Add(-time.Duration(opts.Days) * 24 * time.Hour).Unix()
		params.Set("numericFilters", fmt.Sprintf("created_at_i>%d", cutoff))
	}
	params.Set("hitsPerPage", fmt.Sprintf("%d", opts.Limit))
	if opts.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", opts.Page))
	}

	resp, err := c.http.R().
		SetQueryParamsFromValues(params).
		Get(algoliaURL)
	if err != nil {
		return nil, fmt.Errorf("algolia search: %w", err)
	}
	if resp.StatusCode() == http.StatusBadRequest {
		return nil, fmt.Errorf("algolia search: bad request (check query/tag parameters)")
	}
	if resp.IsError() {
		return nil, fmt.Errorf("algolia search: HTTP %d", resp.StatusCode())
	}

	var body algoliaResponse
	if err := json.Unmarshal(resp.Body(), &body); err != nil {
		return nil, fmt.Errorf("decode algolia response: %w", err)
	}

	hits := body.Hits
	if opts.MinPoints > 0 {
		filtered := hits[:0]
		for _, h := range hits {
			if h.Points >= opts.MinPoints {
				filtered = append(filtered, h)
			}
		}
		hits = filtered
	}

	for i := range hits {
		hits[i].StoryID = hits[i].ID()
	}

	return &Result{
		Query:   opts.Query,
		Tag:     opts.Tag,
		Days:    opts.Days,
		Count:   len(hits),
		Stories: hits,
	}, nil
}

// ValidTags returns supported Algolia tag filters.
func ValidTags() []string {
	return []string{"story", "show_hn", "ask_hn", "comment", "poll", "job"}
}
