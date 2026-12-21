package feeds

import "remarkablepro-common/domain/news"

// Catalogue is the built-in list of feeds by category. Every feed
// here was measured on 2026-12-21 with this package's parser and the article
// reader: its headlines came with links and the text of its first story was
// found. Feeds that failed either check were left out, not listed here.
var Catalogue = []news.Category{
	{Name: "Top stories", Feeds: []news.Feed{
		{Name: "BBC News", URL: BBCTopStoriesURL},
	}},
	{Name: "UK", Feeds: []news.Feed{
		{Name: "BBC News UK", URL: "https://feeds.bbci.co.uk/news/uk/rss.xml"},
		{Name: "The Guardian UK", URL: "https://www.theguardian.com/uk-news/rss"},
		{Name: "The Independent UK", URL: "https://www.independent.co.uk/news/uk/rss"},
	}},
	{Name: "World", Feeds: []news.Feed{
		{Name: "BBC News World", URL: "https://feeds.bbci.co.uk/news/world/rss.xml"},
		{Name: "The Guardian World", URL: "https://www.theguardian.com/world/rss"},
		{Name: "NPR World", URL: "https://feeds.npr.org/1004/rss.xml"},
	}},
	{Name: "Technology", Feeds: []news.Feed{
		{Name: "BBC Technology", URL: "https://feeds.bbci.co.uk/news/technology/rss.xml"},
		{Name: "The Guardian Technology", URL: "https://www.theguardian.com/uk/technology/rss"},
	}},
	{Name: "Science", Feeds: []news.Feed{
		{Name: "BBC Science", URL: "https://feeds.bbci.co.uk/news/science_and_environment/rss.xml"},
		{Name: "The Guardian Science", URL: "https://www.theguardian.com/science/rss"},
		{Name: "New Scientist", URL: "https://www.newscientist.com/feed/home/"},
		{Name: "NASA", URL: "https://www.nasa.gov/news-release/feed/"},
	}},
	{Name: "Sport", Feeds: []news.Feed{
		{Name: "BBC Sport", URL: "https://feeds.bbci.co.uk/sport/rss.xml"},
		{Name: "The Guardian Sport", URL: "https://www.theguardian.com/uk/sport/rss"},
	}},
	{Name: "Business", Feeds: []news.Feed{
		{Name: "BBC Business", URL: "https://feeds.bbci.co.uk/news/business/rss.xml"},
		{Name: "The Guardian Business", URL: "https://www.theguardian.com/uk/business/rss"},
		{Name: "NPR Business", URL: "https://feeds.npr.org/1006/rss.xml"},
	}},
}

// DefaultFeed is the feed in use when the settings file names none and lists
// none of the owner's own: the catalogue's first.
var DefaultFeed = Catalogue[0].Feeds[0]
