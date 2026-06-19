package client

import (
	"fmt"
	"net/url"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/mish/tools/hn/internal/models"
)

const baseURL = "https://hacker-news.firebaseio.com/v0"

// Client wraps the Hacker News Firebase API.
type Client struct {
	http *resty.Client
}

// New creates an API client with sensible defaults for CLI use.
func New() *Client {
	c := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(30*time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(500*time.Millisecond).
		SetRetryMaxWaitTime(5*time.Second).
		SetHeader("Accept", "application/json").
		SetHeader("User-Agent", "hn-cli/1.0 (https://github.com/mish/tools/hn)")

	return &Client{http: c}
}

func (c *Client) GetItem(id int) (*models.Item, error) {
	item, err := getJSON[models.Item](c, fmt.Sprintf("/item/%d.json", id), fmt.Sprintf("item %d", id))
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (c *Client) GetItems(ids []int) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(ids))
	for _, id := range ids {
		item, err := c.GetItem(id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (c *Client) GetUser(id string) (*models.User, error) {
	user, err := getJSON[models.User](c, fmt.Sprintf("/user/%s.json", url.PathEscape(id)), fmt.Sprintf("user %q", id))
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) GetMaxItem() (int, error) {
	return getJSON[int](c, "/maxitem.json", "maxitem")
}

func (c *Client) GetStoryIDs(path string) ([]int, error) {
	return getJSON[[]int](c, path, path)
}

func (c *Client) GetTopStories() ([]int, error)  { return c.GetStoryIDs("/topstories.json") }
func (c *Client) GetNewStories() ([]int, error)  { return c.GetStoryIDs("/newstories.json") }
func (c *Client) GetBestStories() ([]int, error) { return c.GetStoryIDs("/beststories.json") }
func (c *Client) GetAskStories() ([]int, error)  { return c.GetStoryIDs("/askstories.json") }
func (c *Client) GetShowStories() ([]int, error) { return c.GetStoryIDs("/showstories.json") }
func (c *Client) GetJobStories() ([]int, error)  { return c.GetStoryIDs("/jobstories.json") }

func (c *Client) GetUpdates() (*models.Updates, error) {
	updates, err := getJSON[models.Updates](c, "/updates.json", "updates")
	if err != nil {
		return nil, err
	}
	return &updates, nil
}

// LimitIDs returns at most n IDs from the front of the slice.
func LimitIDs(ids []int, n int) []int {
	if n <= 0 || len(ids) == 0 {
		return nil
	}
	if n >= len(ids) {
		return ids
	}
	return ids[:n]
}

func getJSON[T any](c *Client, path string, label string) (T, error) {
	var out T
	resp, err := c.http.R().SetResult(&out).Get(path)
	if err != nil {
		return out, fmt.Errorf("fetch %s: %w", label, err)
	}
	if resp.IsError() {
		return out, fmt.Errorf("fetch %s: HTTP %d", label, resp.StatusCode())
	}
	return out, nil
}
