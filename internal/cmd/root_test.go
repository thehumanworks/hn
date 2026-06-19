package cmd

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/mish/tools/hn/internal/models"
	"github.com/mish/tools/hn/internal/search"
	"github.com/spf13/cobra"
)

type fakeAPI struct {
	topIDs      []int
	itemsByID   map[int]*models.Item
	fetchedItem []int
}

func (f *fakeAPI) GetAskStories() ([]int, error)  { return nil, nil }
func (f *fakeAPI) GetBestStories() ([]int, error) { return nil, nil }
func (f *fakeAPI) GetJobStories() ([]int, error)  { return nil, nil }
func (f *fakeAPI) GetMaxItem() (int, error)       { return 123, nil }
func (f *fakeAPI) GetNewStories() ([]int, error)  { return nil, nil }
func (f *fakeAPI) GetShowStories() ([]int, error) { return nil, nil }
func (f *fakeAPI) GetTopStories() ([]int, error)  { return append([]int(nil), f.topIDs...), nil }
func (f *fakeAPI) GetUpdates() (*models.Updates, error) {
	return &models.Updates{}, nil
}
func (f *fakeAPI) GetUser(id string) (*models.User, error) {
	return &models.User{ID: id}, nil
}

func (f *fakeAPI) GetItem(id int) (*models.Item, error) {
	f.fetchedItem = append(f.fetchedItem, id)
	if item, ok := f.itemsByID[id]; ok {
		return item, nil
	}
	return &models.Item{ID: id}, nil
}

func (f *fakeAPI) GetItems(ids []int) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(ids))
	for _, id := range ids {
		item, err := f.GetItem(id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

type fakeSearch struct {
	got    search.SearchOptions
	result *search.Result
}

func (f *fakeSearch) Search(opts search.SearchOptions) (*search.Result, error) {
	f.got = opts
	if f.result != nil {
		return f.result, nil
	}
	return &search.Result{Query: opts.Query, Tag: opts.Tag, Days: opts.Days}, nil
}

func executeCommand(t *testing.T, cmd *cobra.Command, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestTopIDsOnlyUsesCommandInstanceLimit(t *testing.T) {
	api := &fakeAPI{topIDs: []int{101, 102, 103}}

	stdout, stderr, err := executeCommand(t, NewRootCommand(api, &fakeSearch{}), "top", "--ids-only", "--limit", "2")
	if err != nil {
		t.Fatalf("top --ids-only: %v\nstderr: %s", err, stderr)
	}

	var got struct {
		Feed  string `json:"feed"`
		Count int    `json:"count"`
		IDs   []int  `json:"ids"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout: %v\n%s", err, stdout)
	}
	if got.Feed != "top" || got.Count != 2 || !reflect.DeepEqual(got.IDs, []int{101, 102}) {
		t.Fatalf("unexpected payload: %+v", got)
	}
	if len(api.fetchedItem) != 0 {
		t.Fatalf("ids-only fetched hydrated items: %v", api.fetchedItem)
	}
}

func TestSearchJoinsQueryArgsAndUsesFlags(t *testing.T) {
	searcher := &fakeSearch{}

	stdout, stderr, err := executeCommand(t, NewRootCommand(&fakeAPI{}, searcher),
		"search", "open", "source", "--tag", "show_hn", "--days", "14", "--limit", "5", "--min-points", "20",
	)
	if err != nil {
		t.Fatalf("search: %v\nstdout: %s\nstderr: %s", err, stdout, stderr)
	}

	want := search.SearchOptions{
		Query:     "open source",
		Tag:       "show_hn",
		Days:      14,
		Limit:     5,
		MinPoints: 20,
	}
	if !reflect.DeepEqual(searcher.got, want) {
		t.Fatalf("Search options = %+v, want %+v", searcher.got, want)
	}
}
