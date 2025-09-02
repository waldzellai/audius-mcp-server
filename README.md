# Audius MCP Server

Access the Audius music platform through the Model Context Protocol.

## Installation

```bash
smithery install audius-mcp
```

## Features

- **Search Tracks**: Search for music on Audius
- **User Profiles**: Access user information
- **More Coming Soon**: Playlists, artists, trending tracks

## Configuration

The server accepts the following configuration:

- `apiKey` (optional): Audius API key for enhanced features
- `nodeUrl` (optional): Audius discovery node URL (defaults to `https://discoveryprovider.audius.co`)

## Example Usage

Once installed, the server provides:

### Tools
- `search_tracks`: Search for music tracks

### Resources  
- `audius://user/{userId}`: User profile information

## Development

```bash
# Build locally
docker build -t audius-mcp .

# Run locally
docker run -p 8080:8080 audius-mcp

# Test
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'
```

## License

MIT