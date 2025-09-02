package audius

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client represents an Audius API client
type Client struct {
	baseURL    string
	httpClient *http.Client
	apiKey     string
}

// NewClient creates a new Audius API client
func NewClient(nodeURL, apiKey string) *Client {
	if nodeURL == "" {
		nodeURL = "https://discoveryprovider.audius.co"
	}
	
	return &Client{
		baseURL: nodeURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Track represents an Audius track
type Track struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	UserID          string    `json:"user_id"`
	User            *User     `json:"user,omitempty"`
	Duration        int       `json:"duration"`
	Genre           string    `json:"genre"`
	Mood            string    `json:"mood"`
	ReleaseDate     string    `json:"release_date"`
	RemixOf         *RemixOf  `json:"remix_of,omitempty"`
	RepostCount     int       `json:"repost_count"`
	FavoriteCount   int       `json:"favorite_count"`
	PlayCount       int       `json:"play_count"`
	Tags            string      `json:"tags"`
	Downloadable    bool        `json:"downloadable"`
	Description     string      `json:"description"`
	CoverArt        interface{} `json:"cover_art_sizes,omitempty"`
	CreatedAt       string      `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
	Permalink       string    `json:"permalink"`
	IsStreamable    bool      `json:"is_streamable"`
}

// User represents an Audius user
type User struct {
	ID                string      `json:"id"`
	Name              string      `json:"name"`
	Handle            string      `json:"handle"`
	Bio               string      `json:"bio"`
	FollowerCount     int         `json:"follower_count"`
	FolloweeCount     int         `json:"followee_count"`
	RepostCount       int         `json:"repost_count"`
	TrackCount        int         `json:"track_count"`
	PlaylistCount     int         `json:"playlist_count"`
	AlbumCount        int         `json:"album_count"`
	CoverPhoto        interface{} `json:"cover_photo,omitempty"`
	ProfilePicture    interface{} `json:"profile_picture,omitempty"`
	Location          string      `json:"location"`
	IsVerified        bool        `json:"is_verified"`
	CreatedAt         string      `json:"created_at"`
	UpdatedAt         string      `json:"updated_at"`
	SupporterCount    int         `json:"supporter_count"`
	SupportingCount   int         `json:"supporting_count"`
	TotalAudioBalance float64     `json:"total_audio_balance"`
}

// Playlist represents an Audius playlist
type Playlist struct {
	ID            string   `json:"id"`
	PlaylistName  string   `json:"playlist_name"`
	UserID        string   `json:"user_id"`
	User          *User    `json:"user,omitempty"`
	IsAlbum       bool     `json:"is_album"`
	IsPrivate     bool     `json:"is_private"`
	PlaylistContents []PlaylistTrack `json:"playlist_contents"`
	Description   string   `json:"description"`
	RepostCount   int      `json:"repost_count"`
	FavoriteCount int      `json:"favorite_count"`
	TotalPlayCount int         `json:"total_play_count"`
	CreatedAt     string       `json:"created_at"`
	UpdatedAt     string       `json:"updated_at"`
	CoverArt      interface{}  `json:"cover_art_sizes,omitempty"`
	Tags          string       `json:"tags"`
}

// PlaylistTrack represents a track in a playlist
type PlaylistTrack struct {
	TrackID   string `json:"track_id"`
	Timestamp int64  `json:"timestamp"`
	Track     *Track `json:"track,omitempty"`
}

// RemixOf represents remix parent track info
type RemixOf struct {
	Tracks []RemixParentTrack `json:"tracks"`
}

// RemixParentTrack represents a parent track in a remix
type RemixParentTrack struct {
	ParentTrackID string `json:"parent_track_id"`
}

// SearchTracksResponse represents the response from search tracks endpoint
type SearchTracksResponse struct {
	Data []Track `json:"data"`
}

// UserResponse represents the response from get user endpoint
type UserResponse struct {
	Data User `json:"data"`
}

// TrackResponse represents the response from get track endpoint
type TrackResponse struct {
	Data Track `json:"data"`
}

// PlaylistResponse represents the response from get playlist endpoint
type PlaylistResponse struct {
	Data Playlist `json:"data"`
}

// TrendingTracksResponse represents the response from trending tracks endpoint
type TrendingTracksResponse struct {
	Data []Track `json:"data"`
}

// SearchTracks searches for tracks on Audius
func (c *Client) SearchTracks(query string, limit int) ([]Track, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	
	params := url.Values{}
	params.Set("query", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/tracks/search?%s", c.baseURL, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search tracks: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result SearchTracksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return result.Data, nil
}

// GetUser gets a user by ID
func (c *Client) GetUser(userID string) (*User, error) {
	params := url.Values{}
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/users/%s?%s", c.baseURL, userID, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &result.Data, nil
}

// GetUserByHandle gets a user by handle
func (c *Client) GetUserByHandle(handle string) (*User, error) {
	params := url.Values{}
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/users/handle/%s?%s", c.baseURL, handle, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &result.Data, nil
}

// GetTrack gets a track by ID
func (c *Client) GetTrack(trackID string) (*Track, error) {
	params := url.Values{}
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/tracks/%s?%s", c.baseURL, trackID, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get track: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result TrackResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &result.Data, nil
}

// GetPlaylist gets a playlist by ID
func (c *Client) GetPlaylist(playlistID string) (*Playlist, error) {
	params := url.Values{}
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/playlists/%s?%s", c.baseURL, playlistID, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get playlist: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result PlaylistResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return &result.Data, nil
}

// GetTrendingTracks gets trending tracks
func (c *Client) GetTrendingTracks(genre string, timeRange string, limit int) ([]Track, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	
	params := url.Values{}
	if genre != "" {
		params.Set("genre", genre)
	}
	if timeRange != "" {
		params.Set("time", timeRange)
	}
	params.Set("limit", fmt.Sprintf("%d", limit))
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/tracks/trending?%s", c.baseURL, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending tracks: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result TrendingTracksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return result.Data, nil
}

// SearchUsers searches for users on Audius
func (c *Client) SearchUsers(query string, limit int) ([]User, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	
	params := url.Values{}
	params.Set("query", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/users/search?%s", c.baseURL, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result struct {
		Data []User `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return result.Data, nil
}

// SearchPlaylists searches for playlists on Audius
func (c *Client) SearchPlaylists(query string, limit int) ([]Playlist, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	
	params := url.Values{}
	params.Set("query", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	if c.apiKey != "" {
		params.Set("app_name", c.apiKey)
	}
	
	url := fmt.Sprintf("%s/v1/playlists/search?%s", c.baseURL, params.Encode())
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search playlists: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}
	
	var result struct {
		Data []Playlist `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return result.Data, nil
}