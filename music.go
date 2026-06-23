package gomusic

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Song represents a YouTube music track
type Song struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Duration  string `json:"duration"`
	Thumbnail string `json:"thumbnail"`
	VideoURL  string `json:"video_url"`
}

// SearchResult holds search results
type SearchResult struct {
	Query   string `json:"query"`
	Songs   []Song `json:"songs"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// Search searches for music on YouTube by scraping search results
// No API key required - uses YouTube's public search page
func Search(query string) string {
	result := SearchResult{
		Query:   query,
		Songs:   []Song{},
		Success: false,
	}

	// Construct search URL
	searchURL := fmt.Sprintf("https://www.youtube.com/results?search_query=%s", url.QueryEscape(query))

	// Make HTTP request
	resp, err := http.Get(searchURL)
	if err != nil {
		result.Error = err.Error()
		data, _ := json.Marshal(result)
		return string(data)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err.Error()
		data, _ := json.Marshal(result)
		return string(data)
	}

	// Parse the HTML to extract video information
	songs := parseYouTubeSearch(string(body))
	
	if len(songs) == 0 {
		result.Error = "No results found"
		data, _ := json.Marshal(result)
		return string(data)
	}

	result.Songs = songs
	result.Success = true

	data, _ := json.Marshal(result)
	return string(data)
}

// parseYouTubeSearch extracts video data from YouTube search HTML
func parseYouTubeSearch(html string) []Song {
	var songs []Song

	// Pattern to match video data in YouTube's initial search results
	// YouTube stores video data in a JavaScript variable called ytInitialData
	re := regexp.MustCompile(`var ytInitialData\s*=\s*({.*?});`)
	matches := re.FindStringSubmatch(html)
	
	if len(matches) < 2 {
		// Fallback: try to find video IDs and titles from simpler patterns
		return parseYouTubeSearchFallback(html)
	}

	// For now, use fallback parser which is more reliable
	return parseYouTubeSearchFallback(html)
}

// parseYouTubeSearchFallback uses simpler regex patterns to extract video info
func parseYouTubeSearchFallback(html string) []Song {
	var songs []Song
	seen := make(map[string]bool)

	// Pattern to match video IDs
	idPattern := regexp.MustCompile(`/watch\?v=([a-zA-Z0-9_-]{11})`)
	idMatches := idPattern.FindAllStringSubmatch(html, -1)

	// Pattern to match video titles
	titlePattern := regexp.MustCompile(`"title":\s*\{"runs":\s*\[\{"text":\s*"([^"]+)"`)
	titleMatches := titlePattern.FindAllStringSubmatch(html, -1)

	// Pattern for simpler title extraction
	simpleTitlePattern := regexp.MustCompile(`"text":\s*"([^"]+)"`)

	for i, idMatch := range idMatches {
		if len(idMatch) < 2 || seen[idMatch[1]] {
			continue
		}
		seen[idMatch[1]] = true

		videoID := idMatch[1]
		title := "Unknown Title"
		
		if i < len(titleMatches) && len(titleMatches[i]) > 1 {
			title = titleMatches[i][1]
		} else {
			// Try to get title from simpler pattern
			allTitleMatches := simpleTitlePattern.FindAllStringSubmatch(html, -1)
			if i < len(allTitleMatches) && len(allTitleMatches[i]) > 1 {
				title = allTitleMatches[i][1]
			}
		}

		// Skip non-music results
		if strings.Contains(strings.ToLower(title), "subscribe") ||
			strings.Contains(strings.ToLower(title), "channel") {
			continue
		}

		song := Song{
			ID:        videoID,
			Title:     title,
			Artist:    "Unknown Artist",
			Duration:  "Unknown",
			Thumbnail: fmt.Sprintf("https://img.youtube.com/vi/%s/mqdefault.jpg", videoID),
			VideoURL:  fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID),
		}

		songs = append(songs, song)

		// Limit to first 10 results
		if len(songs) >= 10 {
			break
		}
	}

	return songs
}

// GetStreamURL retrieves the streaming URL for a video
func GetStreamURL(videoID string) string {
	result := map[string]interface{}{
		"video_id":   videoID,
		"stream_url": fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID),
		"embed_url":  fmt.Sprintf("https://www.youtube.com/embed/%s", videoID),
		"success":    true,
	}

	data, _ := json.Marshal(result)
	return string(data)
}

// SearchSimple is a simpler search that returns hardcoded results for testing
func SearchSimple(query string) string {
	result := SearchResult{
		Query:   query,
		Songs:   getSampleSongs(query),
		Success: true,
	}

	data, _ := json.Marshal(result)
	return string(data)
}

// getSampleSongs returns sample songs for demonstration
func getSampleSongs(query string) []Song {
	_ = query
	return []Song{
		{
			ID:        "dQw4w9WgXcQ",
			Title:     "Never Gonna Give You Up",
			Artist:    "Rick Astley",
			Duration:  "3:32",
			Thumbnail: "https://img.youtube.com/vi/dQw4w9WgXcQ/mqdefault.jpg",
			VideoURL:  "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		},
		{
			ID:        "9bZkp7q19f0",
			Title:     "Gangnam Style",
			Artist:    "PSY",
			Duration:  "4:13",
			Thumbnail: "https://img.youtube.com/vi/9bZkp7q19f0/mqdefault.jpg",
			VideoURL:  "https://www.youtube.com/watch?v=9bZkp7q19f0",
		},
		{
			ID:        "kJQP7kiw5Fk",
			Title:     "Despacito",
			Artist:    "Luis Fonsi",
			Duration:  "4:41",
			Thumbnail: "https://img.youtube.com/vi/kJQP7kiw5Fk/mqdefault.jpg",
			VideoURL:  "https://www.youtube.com/watch?v=kJQP7kiw5Fk",
		},
		{
			ID:        "fJ9rUzIMcZQ",
			Title:     "Bohemian Rhapsody",
			Artist:    "Queen",
			Duration:  "5:55",
			Thumbnail: "https://img.youtube.com/vi/fJ9rUzIMcZQ/mqdefault.jpg",
			VideoURL:  "https://www.youtube.com/watch?v=fJ9rUzIMcZQ",
		},
		{
			ID:        "L_jWHffIx5E",
			Title:     "Smells Like Teen Spirit",
			Artist:    "Nirvana",
			Duration:  "5:02",
			Thumbnail: "https://img.youtube.com/vi/L_jWHffIx5E/mqdefault.jpg",
			VideoURL:  "https://www.youtube.com/watch?v=L_jWHffIx5E",
		},
	}
}