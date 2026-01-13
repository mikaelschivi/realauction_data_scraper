package main

import (
	"app/scraper"
	"fmt"
	"sync"
	"time"
)

func main() {
	months_ahead := 5

	max_concurrency := 7
	sem := make(chan struct{}, max_concurrency)
	var wg sync.WaitGroup

	start := time.Now()

	c := 0
	for _, site := range scraper.AuctionList {
		wg.Add(1)

		sem <- struct{}{}
		go func(s struct{ County, Type string }) {
			defer wg.Done()
			defer func() { <-sem }()

			base := fmt.Sprintf("https://%v.real%v.com/", s.County, s.Type)

			auction_calendar := scraper.GetCalendar(base, months_ahead)
			c += len(*auction_calendar)
			ctx := scraper.SetupScrapeClient()
			for _, dates := range *auction_calendar {
				properties := scraper.LoadAuctionWebsite(base, ctx, dates)
				if properties == nil {
					return
				}

				for _, p := range *properties {
					fmt.Println(p)
				}
			}
		}(site)
	}

	wg.Wait()
	fmt.Println("full scrape time -> ", time.Since(start))
	fmt.Println("amount of auctions ->", c)
}
