package storyjokes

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
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

type Channel struct {
	Category  string `json:"category"`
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
	Content    string
	SourceName string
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
			if key == "" {
				continue
			}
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
		return c.fetchSeed(ch, max)
	case "joke_api":
		return c.fetchJokeAPI(ch, max)
	case "dad_joke":
		return c.fetchDadJoke(ch, max)
	default:
		return c.fetchFeed(ch.URL, max)
	}
}

func (c *Client) fetchSeed(ch Channel, max int) ([]Entry, error) {
	var out []Entry
	for i, s := range ch.Seeds {
		if i >= max {
			break
		}
		title := strings.TrimSpace(s.Title)
		u := strings.TrimSpace(s.URL)
		content := strings.TrimSpace(s.Content)
		if title == "" || u == "" {
			continue
		}
		if content == "" {
			content = title
		}
		out = append(out, Entry{Title: title, URL: u, Content: content})
	}
	return out, nil
}

func (c *Client) fetchJokeAPI(ch Channel, max int) ([]Entry, error) {
	base := strings.TrimRight(strings.TrimSpace(ch.URL), "/")
	if base == "" {
		base = "https://official-joke-api.appspot.com"
	}
	if max > 10 {
		max = 10
	}
	var out []Entry
	for i := 0; i < max; i++ {
		req, err := http.NewRequest(http.MethodGet, base+"/random_joke", nil)
		if err != nil {
			return out, err
		}
		req.Header.Set("User-Agent", "futty-storyjokes/1.0")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return out, err
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if rerr != nil {
			return out, rerr
		}
		if resp.StatusCode >= 300 {
			return out, fmt.Errorf("http %d", resp.StatusCode)
		}
		var joke struct {
			ID        int    `json:"id"`
			Type      string `json:"type"`
			Setup     string `json:"setup"`
			Punchline string `json:"punchline"`
		}
		if err = json.Unmarshal(body, &joke); err != nil {
			return out, err
		}
		setup := strings.TrimSpace(joke.Setup)
		punch := strings.TrimSpace(joke.Punchline)
		if setup == "" {
			continue
		}
		id := joke.ID
		if id == 0 {
			id = i + 1
		}
		u := fmt.Sprintf("%s/jokes/%d", base, id)
		out = append(out, Entry{
			Title:   setup,
			URL:     u,
			Content: setup + "\n" + punch,
		})
		time.Sleep(80 * time.Millisecond)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no jokes from api")
	}
	return out, nil
}

func (c *Client) fetchDadJoke(ch Channel, max int) ([]Entry, error) {
	base := strings.TrimRight(strings.TrimSpace(ch.URL), "/")
	if base == "" {
		base = "https://icanhazdadjoke.com"
	}
	if max > 10 {
		max = 10
	}
	var out []Entry
	for i := 0; i < max; i++ {
		req, err := http.NewRequest(http.MethodGet, base+"/", nil)
		if err != nil {
			return out, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "futty-storyjokes/1.0")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return out, err
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if rerr != nil {
			return out, rerr
		}
		if resp.StatusCode >= 300 {
			return out, fmt.Errorf("http %d", resp.StatusCode)
		}
		var joke struct {
			ID     string `json:"id"`
			Joke   string `json:"joke"`
			Status int    `json:"status"`
		}
		if err = json.Unmarshal(body, &joke); err != nil {
			return out, err
		}
		text := strings.TrimSpace(joke.Joke)
		id := strings.TrimSpace(joke.ID)
		if text == "" || id == "" {
			continue
		}
		title := text
		if len([]rune(title)) > 48 {
			title = string([]rune(title)[:48]) + "…"
		}
		out = append(out, Entry{
			Title:   title,
			URL:     base + "/j/" + id,
			Content: text,
		})
		time.Sleep(80 * time.Millisecond)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no dad jokes")
	}
	return out, nil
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
	Title   string     `xml:"title"`
	Link    []atomLink `xml:"link"`
	ID      string     `xml:"id"`
	Summary string     `xml:"summary"`
	Content string     `xml:"content"`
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
	req.Header.Set("User-Agent", "futty-storyjokes/1.0")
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
		content := stripTags(it.Description)
		if title == "" || link == "" {
			continue
		}
		if content == "" {
			content = title
		}
		out = append(out, Entry{Title: title, URL: link, Content: content})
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
		content := stripTags(it.Content)
		if content == "" {
			content = stripTags(it.Summary)
		}
		if title == "" || link == "" {
			continue
		}
		if content == "" {
			content = title
		}
		out = append(out, Entry{Title: title, URL: link, Content: content})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no entries in feed")
	}
	return out, nil
}

func stripTags(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
