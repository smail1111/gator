package internal

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"strings"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Items       []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(context context.Context, feedURL string) (RSSFeed, error) {
	request, er := http.NewRequestWithContext(context, "GET", feedURL, strings.NewReader(""))
	if er != nil {
		return RSSFeed{}, er
	}

	request.Header.Set("User-Agent", "gator")

	client := http.Client{}
	result, er := client.Do(request)
	if er != nil {
		return RSSFeed{}, er
	}

	body, er := io.ReadAll(result.Body)
	if er != nil {
		return RSSFeed{}, er
	}

	feed := RSSFeed{}

	er = xml.Unmarshal(body, &feed)
	if er != nil {
		return RSSFeed{}, er
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i, channel := range feed.Channel.Items {
		feed.Channel.Items[i].Title = html.UnescapeString(channel.Title)
		feed.Channel.Items[i].Description = html.UnescapeString(channel.Description)
	}

	return feed, nil
}
