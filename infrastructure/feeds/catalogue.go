package feeds

import "remarkablepro-common/domain/news"

// Catalogue is the built-in list of feeds by category. Every feed
// here was measured on 2026-12-21 with this package's parser and the article
// reader: its headlines came with links and the text of its first story was
// found. Feeds that failed either check were left out, not listed here.
var Catalogue = []news.Category{
	{Name: "Top stories", Feeds: []news.Feed{
		{Name: "BBC News", URL: BBCTopStoriesURL, Publisher: "BBC"},
		{Name: "The Guardian", URL: "https://www.theguardian.com/uk/rss", Publisher: "The Guardian"},
		{Name: "The Independent", URL: "https://www.independent.co.uk/rss", Publisher: "The Independent"},
		{Name: "NPR News", URL: "https://feeds.npr.org/1001/rss.xml", Publisher: "NPR"},
	}},
	{Name: "UK", Feeds: []news.Feed{
		{Name: "BBC News UK", URL: "https://feeds.bbci.co.uk/news/uk/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian UK", URL: "https://www.theguardian.com/uk-news/rss", Publisher: "The Guardian"},
		{Name: "The Independent UK", URL: "https://www.independent.co.uk/news/uk/rss", Publisher: "The Independent"},
		{Name: "The i Paper", URL: "https://inews.co.uk/news/feed", Publisher: "The i Paper"},
		{Name: "Metro UK", URL: "https://metro.co.uk/news/uk/feed/", Publisher: "Metro"},
		{Name: "The Mirror UK", URL: "https://www.mirror.co.uk/news/uk-news/?service=rss", Publisher: "The Mirror"},
		{Name: "The Standard UK", URL: "https://www.standard.co.uk/news/uk/rss", Publisher: "The Standard"},
	}},
	{Name: "World", Feeds: []news.Feed{
		{Name: "BBC News World", URL: "https://feeds.bbci.co.uk/news/world/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian World", URL: "https://www.theguardian.com/world/rss", Publisher: "The Guardian"},
		{Name: "NPR World", URL: "https://feeds.npr.org/1004/rss.xml", Publisher: "NPR"},
		{Name: "The Independent World", URL: "https://www.independent.co.uk/news/world/rss", Publisher: "The Independent"},
	}},
	{Name: "Technology", Feeds: []news.Feed{
		{Name: "BBC Technology", URL: "https://feeds.bbci.co.uk/news/technology/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian Technology", URL: "https://www.theguardian.com/uk/technology/rss", Publisher: "The Guardian"},
		{Name: "The Independent Technology", URL: "https://www.independent.co.uk/tech/rss", Publisher: "The Independent"},
		{Name: "NPR Technology", URL: "https://feeds.npr.org/1019/rss.xml", Publisher: "NPR"},
		{Name: "Wired", URL: "https://www.wired.com/feed/rss", Publisher: "Wired"},
	}},
	{Name: "Science", Feeds: []news.Feed{
		{Name: "The Guardian Science", URL: "https://www.theguardian.com/science/rss", Publisher: "The Guardian"},
		{Name: "New Scientist", URL: "https://www.newscientist.com/feed/home/", Publisher: "New Scientist"},
		{Name: "NASA", URL: "https://www.nasa.gov/news-release/feed/", Publisher: "NASA"},
	}},
	// The BBC's feed mixes science with environment, weather and disaster
	// news (measured 2026-12-21), so it sits here rather than in Science.
	{Name: "Environment", Feeds: []news.Feed{
		{Name: "BBC Science and Environment", URL: "https://feeds.bbci.co.uk/news/science_and_environment/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian Environment", URL: "https://www.theguardian.com/environment/rss", Publisher: "The Guardian"},
		{Name: "NPR Climate", URL: "https://feeds.npr.org/1167/rss.xml", Publisher: "NPR"},
	}},
	{Name: "Sport", Feeds: []news.Feed{
		{Name: "BBC Sport", URL: "https://feeds.bbci.co.uk/sport/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian Sport", URL: "https://www.theguardian.com/uk/sport/rss", Publisher: "The Guardian"},
		{Name: "The Independent Sport", URL: "https://www.independent.co.uk/sport/rss", Publisher: "The Independent"},
	}},
	{Name: "Business", Feeds: []news.Feed{
		{Name: "BBC Business", URL: "https://feeds.bbci.co.uk/news/business/rss.xml", Publisher: "BBC"},
		{Name: "The Guardian Business", URL: "https://www.theguardian.com/uk/business/rss", Publisher: "The Guardian"},
		{Name: "NPR Business", URL: "https://feeds.npr.org/1006/rss.xml", Publisher: "NPR"},
		{Name: "The Independent Business", URL: "https://www.independent.co.uk/news/business/rss", Publisher: "The Independent"},
	}},
}

// DefaultFeed is the feed in use when the settings file names none and lists
// none of the owner's own: the catalogue's first.
var DefaultFeed = Catalogue[0].Feeds[0]
