package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "sync"
    "time"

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
    ID        string    `json:"id"`
    CreatedAt time.Time `json:"created_at"`
    Config    Config    `json:"config"`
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
    
    switch toolName {
    case "search_tracks":
        query := arguments["query"].(string)
        limit := 10
        if l, ok := arguments["limit"].(float64); ok {
            limit = int(l)
        }
        
        // Mock response for now
        result := map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": fmt.Sprintf("Found tracks matching '%s' (limit: %d)", query, limit),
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
            "description": "Get user profile information",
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
    // Mock user data
    content := map[string]interface{}{
        "id":     "user123",
        "handle": "demo_user",
        "name":   "Demo User",
    }
    
    data, _ := json.Marshal(content)
    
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