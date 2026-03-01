package main

func main() {
	config := Config{
		maxWorkers: 5,
		maxDepth:   2,
		maxPages:   30,
	}
	crawler := NewCrawler(config)
	crawler.Crawl("https://www.linkedin.com/jobs/")
}
