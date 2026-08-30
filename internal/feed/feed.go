package feed

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Item adalah satu entri feed yang sudah dinormalisasi.
type Item struct {
	Title string
	Link  string
	Date  time.Time
}

var client = &http.Client{Timeout: 15 * time.Second}

// FetchAll mengambil semua feed secara paralel dan menggabungkan hasilnya,
// diurutkan dari yang terbaru. Error per-feed dikembalikan tapi tidak menghentikan yang lain.
func FetchAll(urls []string) ([]Item, []error) {
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		items []Item
		errs  []error
	)
	for _, u := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			is, err := Fetch(u)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", u, err))
				return
			}
			items = append(items, is...)
		}(u)
	}
	wg.Wait()
	sort.Slice(items, func(i, j int) bool { return items[i].Date.After(items[j].Date) })
	return items, errs
}

// Fetch mengambil satu URL feed (RSS 2.0 atau Atom) dan menormalisasi entri-entrinya.
func Fetch(url string) ([]Item, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) airdrop-farmer/0.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20)) // cap 2MB
	if err != nil {
		return nil, err
	}
	if items := parseRSS(data); len(items) > 0 {
		return items, nil
	}
	if items := parseAtom(data); len(items) > 0 {
		return items, nil
	}
	return nil, fmt.Errorf("format feed tidak dikenali / 0 entri")
}

// --- RSS 2.0 ---

type rssDoc struct {
	Channel struct {
		Items []struct {
			Title   string `xml:"title"`
			Link    string `xml:"link"`
			PubDate string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func parseRSS(data []byte) []Item {
	var doc rssDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil
	}
	var out []Item
	for _, it := range doc.Channel.Items {
		if it.Link == "" {
			continue
		}
		out = append(out, Item{Title: it.Title, Link: it.Link, Date: parseDate(it.PubDate)})
	}
	return out
}

// --- Atom ---

type atomDoc struct {
	Entries []struct {
		Title   string `xml:"title"`
		Links   []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
		Updated string `xml:"updated"`
	} `xml:"entry"`
}

func parseAtom(data []byte) []Item {
	var doc atomDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil
	}
	var out []Item
	for _, e := range doc.Entries {
		link := ""
		for _, l := range e.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				link = l.Href
				break
			}
		}
		if link == "" && len(e.Links) > 0 {
			link = e.Links[0].Href
		}
		if link == "" {
			continue
		}
		out = append(out, Item{Title: e.Title, Link: link, Date: parseDate(e.Updated)})
	}
	return out
}

var dateFormats = []string{
	time.RFC1123Z, time.RFC1123,
	time.RFC822Z, time.RFC822,
	time.RFC3339,
	"2006-01-02 15:04:05",
}

func parseDate(s string) time.Time {
	for _, f := range dateFormats {
		if t, err := time.Parse(f, s); err == nil {
			return t
		}
	}
	return time.Time{} // zero = tak diketahui, tetap ikut di-sort paling bawah
}
