package main

import (
	"fmt"
	"sync"
)

type CrawlURL struct {
	URL   string
	depth int
}

type Config struct {
	maxWorkers int
	maxDepth   int
	maxPages   int
}

type Crawler struct {
	visited   map[string]bool
	visitedMu sync.Mutex
	config    Config
	frontier  chan CrawlURL
	wg        sync.WaitGroup
	pageCount int
}

func NewCrawler(config Config) *Crawler {
	return &Crawler{
		visited:  make(map[string]bool),
		config:   config,
		frontier: make(chan CrawlURL, 300),
	}
}

func (c *Crawler) Crawl(seedURL string) {
	// Add seed URL to frontier
	c.visited[seedURL] = true
	c.wg.Add(1)
	c.frontier <- CrawlURL{URL: seedURL, depth: 0}

	// Spawn workers
	var workerWg sync.WaitGroup
	for i := 0; i < c.config.maxWorkers; i++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			c.worker()
		}()
	}

	// Monitor goroutine - closes frontier when all work is done
	go func() {
		c.wg.Wait()
		close(c.frontier)
	}()

	// Wait for all workers to finish
	workerWg.Wait()
}

func (c *Crawler) worker() {
	for crawlURL := range c.frontier {
		// Fetch the page
		fmt.Printf("[depth=%d] %s\n", crawlURL.depth, crawlURL.URL)
		content, err := Fetch(crawlURL.URL)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
			c.wg.Done()
			continue
		}

		// Extract URLs from the page
		urls, err := ExtractURLs(crawlURL.URL, content)
		if err != nil {
			c.wg.Done()
			continue
		}
		// Add new URLs to frontier if within depth limit
		if crawlURL.depth < c.config.maxDepth {
			for _, url := range urls {
				c.visitedMu.Lock()
				alreadyVisited := c.visited[url]
				limitReached := c.pageCount >= c.config.maxPages
				if !alreadyVisited && !limitReached {
					c.visited[url] = true
					c.pageCount++
					c.wg.Add(1)
				}
				c.visitedMu.Unlock()

				if !alreadyVisited && !limitReached {
					c.frontier <- CrawlURL{URL: url, depth: crawlURL.depth + 1}
				}
			}
		}

		c.wg.Done()
	}
}
