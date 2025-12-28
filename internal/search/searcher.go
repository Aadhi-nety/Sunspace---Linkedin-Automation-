package search

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"
)

type SearchConfig struct {
	Keywords   []string `yaml:"keywords"`
	Locations  []string `yaml:"locations"`
	Companies  []string `yaml:"companies"`
	JobTitles  []string `yaml:"job_titles"`
	MaxResults int      `yaml:"max_results"`
	MaxPages   int      `yaml:"max_pages"`
}

type Searcher struct {
	config SearchConfig
	repo   storage.Repository
}

func NewSearcher(config SearchConfig, repo storage.Repository) *Searcher {
	return &Searcher{
		config: config,
		repo:   repo,
	}
}

func (s *Searcher) SearchProfiles(page *rod.Page) ([]storage.Profile, error) {
	var profiles []storage.Profile

	for _, keyword := range s.config.Keywords {
		for _, location := range s.config.Locations {
			searchURL := s.buildSearchURL(keyword, location)

			page.MustNavigate(searchURL)
			page.MustWaitLoad()

			// Human-like scrolling through results
			s.scrollResults(page)

			// Parse profiles from current page
			pageProfiles, err := s.parseProfiles(page)
			if err != nil {
				continue
			}
			profiles = append(profiles, pageProfiles...)

			// Handle pagination
			for pageNum := 2; pageNum <= s.config.MaxPages; pageNum++ {
				if len(profiles) >= s.config.MaxResults {
					break
				}

				nextPageURL := fmt.Sprintf("%s&page=%d", searchURL, pageNum)
				page.MustNavigate(nextPageURL)
				page.MustWaitLoad()

				s.scrollResults(page)
				pageProfiles, err := s.parseProfiles(page)
				if err != nil {
					break
				}
				profiles = append(profiles, pageProfiles...)

				// Human delay between pages
				stealth.RandomSleep(3, 8)
			}

			if len(profiles) >= s.config.MaxResults {
				break
			}
		}
	}

	// Filter out duplicates and already connected profiles
	return s.filterProfiles(profiles), nil
}

func (s *Searcher) buildSearchURL(keyword, location string) string {
	baseURL := "https://www.linkedin.com/search/results/people/"

	params := []string{
		"keywords=" + strings.ReplaceAll(keyword, " ", "%20"),
		"origin=FACETED_SEARCH",
	}

	// Add location if specified
	if location != "" {
		geoCode := s.getGeoCode(location)
		if geoCode != "" {
			params = append(params, "geoUrn="+geoCode)
		} else {
			// Default to US
			params = append(params, "geoUrn=%5B%22103644278%22%5D")
		}
	}

	return baseURL + "?" + strings.Join(params, "&")
}

func (s *Searcher) getGeoCode(location string) string {
	// Map location names to LinkedIn geo codes
	geoMap := map[string]string{
		"San Francisco":    "%5B%22103644278%22%5D",
		"New York":         "%5B%22103644278%22%5D",
		"Remote":           "",
		"United States":    "%5B%22103644278%22%5D",
		"United Kingdom":   "%5B%22102659887%22%5D",
		"Canada":           "%5B%22101274242%22%5D",
		"Australia":        "%5B%22101552730%22%5D",
		"Germany":          "%5B%22101555305%22%5D",
		"France":           "%5B%22105015198%22%5D",
	}

	if code, ok := geoMap[location]; ok {
		return code
	}
	return ""
}

func (s *Searcher) scrollResults(page *rod.Page) {
	// Natural scrolling pattern
	scrollHeight := page.MustEval("() => document.body.scrollHeight").Int()
	viewportHeight := page.MustEval("() => window.innerHeight").Int()

	currentPos := 0
	for currentPos < scrollHeight {
		// Variable scroll speed
		scrollAmount := stealth.RandomInt(100, 400)

		page.MustEval(fmt.Sprintf("(pos) => window.scrollTo(0, %d)", currentPos))
		currentPos += scrollAmount

		// Random pause
		if stealth.RandomFloat() < 0.3 {
			stealth.RandomSleep(0, 2)
		}

		// Occasionally scroll back slightly (human behavior)
		if stealth.RandomFloat() < 0.1 {
			backScroll := stealth.RandomInt(50, 200)
			page.MustEval(fmt.Sprintf("() => window.scrollBy(0, -%d)", backScroll))
			stealth.RandomSleep(0, 1)
			page.MustEval(fmt.Sprintf("() => window.scrollBy(0, %d)", backScroll))
		}

		// Check if we need to load more content
		if currentPos > scrollHeight-viewportHeight*2 {
			// Trigger lazy loading
			time.Sleep(time.Second * 2)
			newHeight := page.MustEval("() => document.body.scrollHeight").Int()
			if newHeight > scrollHeight {
				scrollHeight = newHeight
			}
		}
	}
}

func (s *Searcher) parseProfiles(page *rod.Page) ([]storage.Profile, error) {
	var profiles []storage.Profile

	profileElements := page.MustElements(".reusable-search__result-container")

	for _, element := range profileElements {
		// Extract profile information
		nameElement := element.MustElement(".entity-result__title-text a")
		name, err := nameElement.Text()
		if err != nil {
			continue
		}

		headlineElement := element.MustElement(".entity-result__primary-subtitle")
		headline, _ := headlineElement.Text()

		locationElement := element.MustElement(".entity-result__secondary-subtitle")
		location, _ := locationElement.Text()

		// Get profile URL
		href, _ := nameElement.Attribute("href")
		if href == nil || *href == "" {
			continue
		}

		profileURL := "https://www.linkedin.com" + strings.Split(*href, "?")[0]

		profile := storage.Profile{
			Name:     strings.TrimSpace(name),
			Headline: strings.TrimSpace(headline),
			Location: strings.TrimSpace(location),
			URL:      profileURL,
			Searched: time.Now(),
		} 