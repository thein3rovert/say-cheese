package handler

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	Items         []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string        `xml:"title"`
	Link        string        `xml:"link"`
	GUID        string        `xml:"guid"`
	Description string        `xml:"description,omitempty"`
	PubDate     string        `xml:"pubDate"`
	Enclosure   *rssEnclosure `xml:"enclosure,omitempty"`
}

type rssEnclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost:7070"
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

func escapePathSegments(p string) string {
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return "/" + strings.Join(parts, "/")
}

func (h *PhotoHandler) RSSFeed(w http.ResponseWriter, r *http.Request) {
	photos, err := h.svc.ListPhotos()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate RSS feed")
		return
	}

	baseURL := requestBaseURL(r)
	const maxItems = 50
	if len(photos) > maxItems {
		photos = photos[:maxItems]
	}

	items := make([]rssItem, 0, len(photos))
	for _, p := range photos {
		title := p.Caption
		if title == "" {
			title = p.Filename
		}
		imgURL := baseURL + escapePathSegments(p.Path)
		metaParts := []string{}
		if p.Description != "" {
			metaParts = append(metaParts, p.Description)
		}
		var gear []string
		if p.Camera != "" {
			gear = append(gear, p.Camera)
		}
		if p.Lens != "" {
			gear = append(gear, p.Lens)
		}
		if p.Aperture != "" {
			gear = append(gear, p.Aperture)
		}
		if p.ShutterSpeed != "" {
			gear = append(gear, p.ShutterSpeed)
		}
		if p.ISO != "" {
			gear = append(gear, "ISO "+p.ISO)
		}
		if p.Location != "" {
			gear = append(gear, p.Location)
		}
		if len(gear) > 0 {
			metaParts = append(metaParts, strings.Join(gear, " · "))
		}

		items = append(items, rssItem{
			Title:       title,
			Link:        imgURL,
			GUID:        p.ID,
			Description: strings.Join(metaParts, "\n"),
			PubDate:     p.CreatedAt.UTC().Format(time.RFC1123Z),
			Enclosure: &rssEnclosure{
				URL:  imgURL,
				Type: "image/jpeg",
			},
		})
	}

	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "say_cheese",
			Link:        baseURL + "/",
			Description: "Personal photo gallery",
			Items:       items,
		},
	}
	if len(photos) > 0 {
		feed.Channel.LastBuildDate = photos[0].CreatedAt.UTC().Format(time.RFC1123Z)
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to encode RSS feed")
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(out)
}
