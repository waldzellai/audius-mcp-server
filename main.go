package main

import (
    "encoding/json"
    "fmt"
    "log"
    "os"
    "strings"
    "sync"
    "time"

    "github.com/audiusproject/mcp-server/audius"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/google/uuid"
)

// MCPServer represents the Audius MCP server
type MCPServer struct {
    sessions map[string]*Session
    mu       sync.RWMutex
}

// Session represents a client session
type Session struct {
    ID        string         `json:"id"`
    CreatedAt time.Time      `json:"created_at"`
    Config    Config         `json:"config"`
    Client    *audius.Client `json:"-"`
}

// Config holds runtime configuration from Smithery
type Config struct {
    APIKey  string `json:"apiKey,omitempty"`
    NodeURL string `json:"nodeUrl,omitempty"`
}

// NewServer creates a new MCP server
func NewServer() *MCPServer {
    return &MCPServer{
        sessions: make(map[string]*Session),
    }
}

// Initialize handles the MCP initialization
func (s *MCPServer) Initialize(c *fiber.Ctx) error {
    sessionID := uuid.New().String()
    
    // Extract config from query params (Smithery passes config this way)
    config := Config{
        APIKey:  c.Query("apiKey"),
        NodeURL: c.Query("nodeUrl", "https://discoveryprovider.audius.co"),
    }
    
    session := &Session{
        ID:        sessionID,
        CreatedAt: time.Now(),
        Config:    config,
        Client:    audius.NewClient(config.NodeURL, config.APIKey),
    }
    
    s.mu.Lock()
    s.sessions[sessionID] = session
    s.mu.Unlock()
    
    c.Set("Mcp-Session-Id", sessionID)
    
    return c.JSON(map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      c.Locals("request_id"),
        "result": map[string]interface{}{
            "protocolVersion": "2025-06-18",
            "serverInfo": map[string]interface{}{
                "name":    "audius-mcp",
                "version": "1.0.0",
                "capabilities": map[string]interface{}{
                    "tools":     true,
                    "resources": true,
                    "prompts":   false,
                },
            },
            "sessionId": sessionID,
        },
    })
}

// HandleRequest routes MCP requests
func (s *MCPServer) HandleRequest(c *fiber.Ctx) error {
    sessionID := c.Get("Mcp-Session-Id")
    
    var request map[string]interface{}
    if err := c.BodyParser(&request); err != nil {
        return jsonRPCError(c, -32700, "Parse error", nil)
    }
    
    // Store request ID for response
    c.Locals("request_id", request["id"])
    
    method, ok := request["method"].(string)
    if !ok {
        return jsonRPCError(c, -32600, "Invalid request", request["id"])
    }
    
    // Handle initialization specially
    if method == "initialize" {
        return s.Initialize(c)
    }
    
    // Validate session for other requests
    if sessionID == "" {
        return jsonRPCError(c, -32000, "No session", request["id"])
    }
    
    s.mu.RLock()
    _, exists := s.sessions[sessionID]
    s.mu.RUnlock()
    
    if !exists {
        return jsonRPCError(c, -32000, "Invalid session", request["id"])
    }
    
    // Route to appropriate handler
    switch method {
    case "tools/list":
        return s.ListTools(c, request["id"])
    case "tools/call":
        params := request["params"].(map[string]interface{})
        return s.CallTool(c, params, request["id"])
    case "resources/list":
        return s.ListResources(c, request["id"])
    case "resources/read":
        params := request["params"].(map[string]interface{})
        return s.ReadResource(c, params["uri"].(string), request["id"])
    default:
        return jsonRPCError(c, -32601, "Method not found", request["id"])
    }
}

// ListTools returns available tools
func (s *MCPServer) ListTools(c *fiber.Ctx, id interface{}) error {
    tools := []map[string]interface{}{
        {
            "name":        "search_tracks",
            "description": "Search for tracks on Audius",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "query": map[string]interface{}{
                        "type":        "string",
                        "description": "Search query",
                    },
                    "limit": map[string]interface{}{
                        "type":        "integer",
                        "description": "Number of results (max 20)",
                        "default":     10,
                    },
                },
                "required": []string{"query"},
            },
        },
        {
            "name":        "search_users",
            "description": "Search for users/artists on Audius",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "query": map[string]interface{}{
                        "type":        "string",
                        "description": "Search query",
                    },
                    "limit": map[string]interface{}{
                        "type":        "integer",
                        "description": "Number of results (max 20)",
                        "default":     10,
                    },
                },
                "required": []string{"query"},
            },
        },
        {
            "name":        "search_playlists",
            "description": "Search for playlists on Audius",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "query": map[string]interface{}{
                        "type":        "string",
                        "description": "Search query",
                    },
                    "limit": map[string]interface{}{
                        "type":        "integer",
                        "description": "Number of results (max 20)",
                        "default":     10,
                    },
                },
                "required": []string{"query"},
            },
        },
        {
            "name":        "get_user",
            "description": "Get user details by ID or handle",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "user_id": map[string]interface{}{
                        "type":        "string",
                        "description": "User ID",
                    },
                    "handle": map[string]interface{}{
                        "type":        "string",
                        "description": "User handle (alternative to ID)",
                    },
                },
            },
        },
        {
            "name":        "get_track",
            "description": "Get track details by ID",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "track_id": map[string]interface{}{
                        "type":        "string",
                        "description": "Track ID",
                    },
                },
                "required": []string{"track_id"},
            },
        },
        {
            "name":        "get_playlist",
            "description": "Get playlist details by ID",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "playlist_id": map[string]interface{}{
                        "type":        "string",
                        "description": "Playlist ID",
                    },
                },
                "required": []string{"playlist_id"},
            },
        },
        {
            "name":        "get_trending_tracks",
            "description": "Get trending tracks on Audius",
            "inputSchema": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "genre": map[string]interface{}{
                        "type":        "string",
                        "description": "Filter by genre (optional)",
                    },
                    "time": map[string]interface{}{
                        "type":        "string",
                        "description": "Time range: week, month, allTime",
                        "default":     "week",
                    },
                    "limit": map[string]interface{}{
                        "type":        "integer",
                        "description": "Number of results (max 100)",
                        "default":     10,
                    },
                },
            },
        },
    }
    
    return c.JSON(map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      id,
        "result": map[string]interface{}{
            "tools": tools,
        },
    })
}

// CallTool executes a tool
func (s *MCPServer) CallTool(c *fiber.Ctx, params map[string]interface{}, id interface{}) error {
    toolName := params["name"].(string)
    arguments := params["arguments"].(map[string]interface{})
    
    // Get session to access the Audius client
    sessionID := c.Get("Mcp-Session-Id")
    s.mu.RLock()
    session, exists := s.sessions[sessionID]
    s.mu.RUnlock()
    
    if !exists || session.Client == nil {
        return jsonRPCError(c, -32000, "Invalid session or client not initialized", id)
    }
    
    switch toolName {
    case "search_tracks":
        query := arguments["query"].(string)
        limit := 10
        if l, ok := arguments["limit"].(float64); ok {
            limit = int(l)
        }
        
        tracks, err := session.Client.SearchTracks(query, limit)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to search tracks: %v", err), id)
        }
        
        // Format tracks for MCP response
        var trackTexts []string
        for _, track := range tracks {
            artistName := "Unknown Artist"
            if track.User != nil {
                artistName = track.User.Name
            }
            trackTexts = append(trackTexts, fmt.Sprintf("🎵 %s by %s (plays: %d, ❤️ %d)",
                track.Title, artistName, track.PlayCount, track.FavoriteCount))
        }
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": strings.Join(trackTexts, "\n"),
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "search_users":
        query := arguments["query"].(string)
        limit := 10
        if l, ok := arguments["limit"].(float64); ok {
            limit = int(l)
        }
        
        users, err := session.Client.SearchUsers(query, limit)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to search users: %v", err), id)
        }
        
        var userTexts []string
        for _, user := range users {
            verified := ""
            if user.IsVerified {
                verified = "✓"
            }
            userTexts = append(userTexts, fmt.Sprintf("👤 %s%s (@%s) - %d followers, %d tracks",
                user.Name, verified, user.Handle, user.FollowerCount, user.TrackCount))
        }
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": strings.Join(userTexts, "\n"),
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "search_playlists":
        query := arguments["query"].(string)
        limit := 10
        if l, ok := arguments["limit"].(float64); ok {
            limit = int(l)
        }
        
        playlists, err := session.Client.SearchPlaylists(query, limit)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to search playlists: %v", err), id)
        }
        
        var playlistTexts []string
        for _, playlist := range playlists {
            playlistType := "Playlist"
            if playlist.IsAlbum {
                playlistType = "Album"
            }
            userName := "Unknown"
            if playlist.User != nil {
                userName = playlist.User.Name
            }
            playlistTexts = append(playlistTexts, fmt.Sprintf("📁 %s - %s by %s (%d tracks, ❤️ %d)",
                playlist.PlaylistName, playlistType, userName, len(playlist.PlaylistContents), playlist.FavoriteCount))
        }
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": strings.Join(playlistTexts, "\n"),
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "get_user":
        var user *audius.User
        var err error
        
        if userID, ok := arguments["user_id"].(string); ok && userID != "" {
            user, err = session.Client.GetUser(userID)
        } else if handle, ok := arguments["handle"].(string); ok && handle != "" {
            user, err = session.Client.GetUserByHandle(handle)
        } else {
            return jsonRPCError(c, -32602, "Either user_id or handle is required", id)
        }
        
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get user: %v", err), id)
        }
        
        verified := ""
        if user.IsVerified {
            verified = " ✓"
        }
        
        userText := fmt.Sprintf(`👤 %s%s (@%s)

📊 Stats:
- Followers: %d
- Following: %d
- Tracks: %d
- Playlists: %d
- Albums: %d

📝 Bio: %s
📍 Location: %s`,
            user.Name, verified, user.Handle,
            user.FollowerCount, user.FolloweeCount,
            user.TrackCount, user.PlaylistCount, user.AlbumCount,
            user.Bio, user.Location)
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": userText,
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "get_track":
        trackID := arguments["track_id"].(string)
        
        track, err := session.Client.GetTrack(trackID)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get track: %v", err), id)
        }
        
        artistName := "Unknown Artist"
        if track.User != nil {
            artistName = track.User.Name
        }
        
        trackText := fmt.Sprintf(`🎵 %s
🎤 Artist: %s
⏱ Duration: %d seconds
🎭 Genre: %s
📅 Released: %s

📊 Stats:
- Plays: %d
- Likes: %d
- Reposts: %d

📝 Description: %s
🏷 Tags: %s`,
            track.Title, artistName, track.Duration,
            track.Genre, track.ReleaseDate,
            track.PlayCount, track.FavoriteCount, track.RepostCount,
            track.Description, track.Tags)
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": trackText,
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "get_playlist":
        playlistID := arguments["playlist_id"].(string)
        
        playlist, err := session.Client.GetPlaylist(playlistID)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get playlist: %v", err), id)
        }
        
        playlistType := "Playlist"
        if playlist.IsAlbum {
            playlistType = "Album"
        }
        
        userName := "Unknown"
        if playlist.User != nil {
            userName = playlist.User.Name
        }
        
        playlistText := fmt.Sprintf(`📁 %s (%s)
👤 Created by: %s
🔒 Private: %v

📊 Stats:
- Tracks: %d
- Total plays: %d
- Likes: %d
- Reposts: %d

📝 Description: %s
🏷 Tags: %s`,
            playlist.PlaylistName, playlistType, userName, playlist.IsPrivate,
            len(playlist.PlaylistContents), playlist.TotalPlayCount,
            playlist.FavoriteCount, playlist.RepostCount,
            playlist.Description, playlist.Tags)
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": playlistText,
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    case "get_trending_tracks":
        genre := ""
        if g, ok := arguments["genre"].(string); ok {
            genre = g
        }
        
        timeRange := "week"
        if t, ok := arguments["time"].(string); ok {
            timeRange = t
        }
        
        limit := 10
        if l, ok := arguments["limit"].(float64); ok {
            limit = int(l)
        }
        
        tracks, err := session.Client.GetTrendingTracks(genre, timeRange, limit)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get trending tracks: %v", err), id)
        }
        
        var trackTexts []string
        for i, track := range tracks {
            artistName := "Unknown Artist"
            if track.User != nil {
                artistName = track.User.Name
            }
            trackTexts = append(trackTexts, fmt.Sprintf("%d. 🎵 %s by %s (plays: %d, ❤️ %d)",
                i+1, track.Title, artistName, track.PlayCount, track.FavoriteCount))
        }
        
        headerText := fmt.Sprintf("🔥 Trending Tracks (%s", timeRange)
        if genre != "" {
            headerText += fmt.Sprintf(", genre: %s", genre)
        }
        headerText += "):\n\n"
        
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": headerText + strings.Join(trackTexts, "\n"),
                },
            },
        }
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result":  result,
        })
        
    default:
        return jsonRPCError(c, -32602, "Unknown tool", id)
    }
}

// ListResources returns available resources
func (s *MCPServer) ListResources(c *fiber.Ctx, id interface{}) error {
    resources := []map[string]interface{}{
        {
            "uri":         "audius://user/{userId}",
            "name":        "User Profile",
            "description": "Get user profile information by ID or handle",
            "mimeType":    "application/json",
        },
        {
            "uri":         "audius://track/{trackId}",
            "name":        "Track Details",
            "description": "Get track information by ID",
            "mimeType":    "application/json",
        },
        {
            "uri":         "audius://playlist/{playlistId}",
            "name":        "Playlist Details",
            "description": "Get playlist or album information by ID",
            "mimeType":    "application/json",
        },
    }
    
    return c.JSON(map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      id,
        "result": map[string]interface{}{
            "resources": resources,
        },
    })
}

// ReadResource reads a resource
func (s *MCPServer) ReadResource(c *fiber.Ctx, uri string, id interface{}) error {
    // Get session to access the Audius client
    sessionID := c.Get("Mcp-Session-Id")
    s.mu.RLock()
    session, exists := s.sessions[sessionID]
    s.mu.RUnlock()
    
    if !exists || session.Client == nil {
        return jsonRPCError(c, -32000, "Invalid session or client not initialized", id)
    }
    
    // Parse the URI to extract resource type and ID
    // Format: audius://user/{userId} or audius://track/{trackId} etc.
    if strings.HasPrefix(uri, "audius://user/") {
        userID := strings.TrimPrefix(uri, "audius://user/")
        
        user, err := session.Client.GetUser(userID)
        if err != nil {
            // Try by handle if ID fails
            user, err = session.Client.GetUserByHandle(userID)
            if err != nil {
                return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get user: %v", err), id)
            }
        }
        
        data, _ := json.Marshal(user)
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result": map[string]interface{}{
                "contents": []map[string]interface{}{
                    {
                        "uri":      uri,
                        "mimeType": "application/json",
                        "text":     string(data),
                    },
                },
            },
        })
    } else if strings.HasPrefix(uri, "audius://track/") {
        trackID := strings.TrimPrefix(uri, "audius://track/")
        
        track, err := session.Client.GetTrack(trackID)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get track: %v", err), id)
        }
        
        data, _ := json.Marshal(track)
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result": map[string]interface{}{
                "contents": []map[string]interface{}{
                    {
                        "uri":      uri,
                        "mimeType": "application/json",
                        "text":     string(data),
                    },
                },
            },
        })
    } else if strings.HasPrefix(uri, "audius://playlist/") {
        playlistID := strings.TrimPrefix(uri, "audius://playlist/")
        
        playlist, err := session.Client.GetPlaylist(playlistID)
        if err != nil {
            return jsonRPCError(c, -32603, fmt.Sprintf("Failed to get playlist: %v", err), id)
        }
        
        data, _ := json.Marshal(playlist)
        
        return c.JSON(map[string]interface{}{
            "jsonrpc": "2.0",
            "id":      id,
            "result": map[string]interface{}{
                "contents": []map[string]interface{}{
                    {
                        "uri":      uri,
                        "mimeType": "application/json",
                        "text":     string(data),
                    },
                },
            },
        })
    }
    
    return jsonRPCError(c, -32602, fmt.Sprintf("Unknown resource URI: %s", uri), id)
}

// jsonRPCError returns a JSON-RPC error response
func jsonRPCError(c *fiber.Ctx, code int, message string, id interface{}) error {
    return c.JSON(map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      id,
        "error": map[string]interface{}{
            "code":    code,
            "message": message,
        },
    })
}

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    
    app := fiber.New(fiber.Config{
        AppName: "Audius MCP Server",
    })
    
    // Middleware
    app.Use(logger.New())
    app.Use(cors.New(cors.Config{
        AllowOrigins:     "*",
        AllowHeaders:     "Content-Type, Mcp-Session-Id",
        ExposeHeaders:    "Mcp-Session-Id",
        AllowCredentials: false,
    }))
    
    // Health check
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "healthy"})
    })
    
    // Create server
    server := NewServer()
    
    // MCP endpoint
    app.Post("/mcp", server.HandleRequest)
    
    // Start server
    log.Printf("Audius MCP Server starting on port %s", port)
    log.Fatal(app.Listen(":" + port))
}