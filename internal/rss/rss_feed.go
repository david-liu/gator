package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func (f RSSFeed) String() string {
	r := "<channel>\n"
	r += fmt.Sprintf(" <title>%v</title>\n", f.Channel.Title)
	r += fmt.Sprintf(" <link>%v</link>\n", f.Channel.Link)
	r += fmt.Sprintf(" <description>%v</description>\n", f.Channel.Description)

	for _, i := range f.Channel.Item {
		r += fmt.Sprintf("%v", i)
	}

	r += "</channel>\n"
	return r
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (i RSSItem) String() string {
	r := "<item>\n"
	r += fmt.Sprintf(" <title>%v</title>\n", i.Title)
	r += fmt.Sprintf(" <link>%v</link>\n", i.Link)
	r += fmt.Sprintf(" <pubDate>%v</pubDate>\n", i.PubDate)
	r += fmt.Sprintf(" <description>%v</description>\n", i.Description)

	r += "</item>\n"
	return r
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var client = &http.Client{}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)

	if err != nil {
		return &RSSFeed{}, err
	}

	req.Header.Set("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return &RSSFeed{}, err
	}
	defer resp.Body.Close()

	// Check for a successful status code
	if resp.StatusCode != http.StatusOK {
		return &RSSFeed{}, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)

	if err != nil {
		return &RSSFeed{}, fmt.Errorf("fail to read the response %w", err)
	}

	var rssFeed RSSFeed

	err = xml.Unmarshal(b, &rssFeed)

	if err != nil {
		return &RSSFeed{}, fmt.Errorf("fail to unmarshal the response %w", err)
	}

	return &rssFeed, nil
}
