package techinfo

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Seed struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Channel struct {
	Category  string `json:"category"`
	Side      string `json:"side"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	FetchKind string `json:"fetch_kind"`
	Seeds     []Seed `json:"seeds"`
}

type channelFile struct {
	Channels []Channel `json:"channels"`
}

type Entry struct {
	Title      string
	URL        string
	SourceName string
	Side       string
	Category   string
}

type Client struct {
	HTTP         *http.Client
	ChannelsPath string
}

func NewClient(channelsPath string) *Client {
	return &Client{
		HTTP:         &http.Client{Timeout: 20 * time.Second},
		ChannelsPath: channelsPath,
	}
}

func (c *Client) LoadChannels() ([]Channel, error) {
	b, err := os.ReadFile(c.ChannelsPath)
	if err != nil {
		return nil, err
	}
	var f channelFile
	if err = json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return f.Channels, nil
}

func (c *Client) FetchCategory(category string, limit int, existing map[string]struct{}) ([]Entry, string, error) {
	chs, err := c.LoadChannels()
	if err != nil {
		return nil, "", err
	}
	var notes []string
	var out []Entry
	for _, ch := range chs {
		if ch.Category != category {
			continue
		}
		if len(out) >= limit {
			break
		}
		need := limit - len(out)
		rows, nerr := c.fetchChannel(ch, need*3)
		if nerr != nil {
			notes = append(notes, ch.Name+": "+nerr.Error())
			continue
		}
		for _, row := range rows {
			key := sourceKey(row.URL)
			if _, ok := existing[key]; ok {
				continue
			}
			dup := false
			for _, e := range out {
				if sourceKey(e.URL) == key {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			row.Category = category
			row.Side = ch.Side
			row.SourceName = ch.Name
			out = append(out, row)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, strings.Join(notes, "; "), nil
}

func sourceKey(url string) string {
	return strings.TrimSpace(strings.ToLower(url))
}

func (c *Client) fetchChannel(ch Channel, max int) ([]Entry, error) {
	switch strings.ToLower(ch.FetchKind) {
	case "seed":
		var out []Entry
		for i, s := range ch.Seeds {
			if i >= max {
				break
			}
			title := strings.TrimSpace(s.Title)
			u := strings.TrimSpace(s.URL)
			if title == "" || u == "" {
				continue
			}
			out = append(out, Entry{Title: title, URL: u})
		}
		return out, nil
	default:
		return c.fetchFeed(ch.URL, max)
	}
}

type rssRoot struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
	Entries []atomEntry `xml:"entry"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
}

type atomEntry struct {
	Title string     `xml:"title"`
	Link  []atomLink `xml:"link"`
	ID    string     `xml:"id"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

func (c *Client) fetchFeed(url string, max int) ([]Entry, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "futty-techinfo/1.0")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	var root rssRoot
	if err = xml.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	var out []Entry
	for _, it := range root.Channel.Items {
		if len(out) >= max {
			break
		}
		title := strings.TrimSpace(it.Title)
		link := strings.TrimSpace(it.Link)
		if link == "" {
			link = strings.TrimSpace(it.GUID)
		}
		if title == "" || link == "" {
			continue
		}
		out = append(out, Entry{Title: title, URL: link})
	}
	for _, it := range root.Entries {
		if len(out) >= max {
			break
		}
		title := strings.TrimSpace(it.Title)
		link := ""
		for _, l := range it.Link {
			if l.Href == "" {
				continue
			}
			if l.Rel == "" || l.Rel == "alternate" {
				link = l.Href
				break
			}
			if link == "" {
				link = l.Href
			}
		}
		if link == "" {
			link = strings.TrimSpace(it.ID)
		}
		if title == "" || link == "" {
			continue
		}
		out = append(out, Entry{Title: title, URL: link})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no entries in feed")
	}
	return out, nil
}
