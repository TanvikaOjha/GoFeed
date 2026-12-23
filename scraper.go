package main
import ("time"
	"github.com/TanvikaOjha/GoFeed/internal/database"

)
func startScraping(
	db *database.Queries, 
	concurrency int, 
	timeBetweenRequest time.Duration) {

		log.Printf("Scraping on %v goroutines every %s duration", concurrency, timeBetweenRequest)
		ticker := time.NewTicker(timeBetweenRequest)
		for  ; ; <-ticker.C {
			db.GetNextFeedsToFetch(
				context.Background(),
				int32(concurrency),
			)
			if err != nil {
				log.Println("Error fetching feeds to scrape: %v", err)
				continue
			}
			wg := &sync.WaitGroup{}
			for _, feed := range feeds {
				wg.Add(1)

				go scrapeFeed(db, wg, feed)
			}
			wg.Wait()
		}
	}

	func scrapeFeed(db *database.Queries, wg *sync.WaitGroup, feed database.Feed) {
		defer wg.Done()
		_, err := db.MarkFeedAsFetched(context.Background(), feed.ID)
		if err != nil {
			log.Println("Error marking feed as fetched: %v", err)
			return
		}
		rssFeed, err := urlToFeed(feed.URL)
		if err != nil {
			log.Println("Error fetching feed: %v", err)
			return
		}
		for _, item := range rssFeed.Channel.Item {
			description := sql.NullString{
				if item.Description != "" {
					description.String: item.Description,
					description.Valid: true
				}
				pubAt, err := time.Parse(time.RFC1123Z, item.PubDate)
				if err != nil {
					log.Println("Error parsing pubDate: %v", err)
					continue
				}
	_,err := db.CreatePost(context.Background(), 
			database.CreatePostParams{
				ID: uuid.New(),
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
				Title: item.Title,
				Description: description,
				PublishedAt: pubAt,
				URL: item.Link,
				FeedID: feed.ID,
			})
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					log.Printf("Post already exists: %s", item.Link)
					continue
				}
				log.Println("Error creating post: %v", err)
			}
		}
				
	}
		log.Printf("Scraped feed %s with %d items", feed.URL, len(rssFeed.Channel.Item))
	}