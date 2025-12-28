package search

import (
	"strings"
	"time"

	"linkedin-automation/internal/storage"

	"github.com/go-rod/rod"
)

func (s *Searcher) parseProfileFromElement(element *rod.Element) (storage.Profile, error) {
	// Extract name
	nameElement := element.MustElement(".entity-result__title-text a")
	name, err := nameElement.Text()
	if err != nil {
		return storage.Profile{}, err
	}

	// Extract headline
	headlineElement := element.MustElement(".entity-result__primary-subtitle")
	headline, _ := headlineElement.Text()

	// Extract location
	locationElement := element.MustElement(".entity-result__secondary-subtitle")
	location, _ := locationElement.Text()

	// Get profile URL
	href, _ := nameElement.Attribute("href")
	profileURL := "https://www.linkedin.com" + strings.SplitN(*href, "?", 2)[0]

	// Extract company and title from headline
	company, title := s.extractCompanyAndTitle(headline)

	profile := storage.Profile{
		Name:      strings.TrimSpace(name),
		Headline:  strings.TrimSpace(headline),
		Location:  strings.TrimSpace(location),
		Company:   company,
		Title:     title,
		URL:       profileURL,
		Searched:  time.Now(),
		Connected: false,
	}

	return profile, nil
}

func (s *Searcher) extractCompanyAndTitle(headline string) (string, string) {
	var company, title string

	// Common patterns in LinkedIn headlines
	parts := strings.Split(headline, " at ")
	if len(parts) == 2 {
		title = strings.TrimSpace(parts[0])
		company = strings.TrimSpace(parts[1])
	} else {
		parts = strings.Split(headline, " | ")
		if len(parts) >= 2 {
			title = strings.TrimSpace(parts[0])
			company = strings.TrimSpace(parts[1])
		}
	}

	// Clean up company name
	if company != "" {
		company = strings.TrimSuffix(company, " · Full-time")
		company = strings.TrimSuffix(company, " · Part-time")
		company = strings.TrimSuffix(company, " · Contract")
		company = strings.TrimSuffix(company, " · Internship")
	}

	return company, title
}

func (s *Searcher) filterProfiles(profiles []storage.Profile) []storage.Profile {
	var filtered []storage.Profile
	seen := make(map[string]bool)

	for _, profile := range profiles {
		// Skip duplicates
		if seen[profile.URL] {
			continue
		}

		// Check if profile matches criteria
		if !s.matchesCriteria(profile) {
			continue
		}

		// Check if already connected or attempted
		existing, err := s.repo.GetProfileByURL(profile.URL)
		if err == nil && existing != nil {
			if existing.Connected || !existing.ConnectionSent.IsZero() {
				continue
			}
		}

		seen[profile.URL] = true
		filtered = append(filtered, profile)
	}

	return filtered
}

func (s *Searcher) matchesCriteria(profile storage.Profile) bool {
	// Check job titles
	if len(s.config.JobTitles) > 0 {
		matched := false
		for _, title := range s.config.JobTitles {
			if strings.Contains(strings.ToLower(profile.Headline), strings.ToLower(title)) ||
				strings.Contains(strings.ToLower(profile.Title), strings.ToLower(title)) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// Check companies
	if len(s.config.Companies) > 0 {
		matched := false
		for _, company := range s.config.Companies {
			if strings.Contains(strings.ToLower(profile.Company), strings.ToLower(company)) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	return true
}
