# Search Engine

A distributed web crawler and search engine built with Go, Elasticsearch, and Redis.

## Features

- 🕷️ **Multi-threaded Web Crawler** - Configurable worker threads for parallel crawling
- 🔍 **Elasticsearch Integration** - Full-text search with fuzzy matching
- 📬 **Redis Queue Management** - Distributed task queue for URL management
- 🌍 **Multiple Entry Points** - Crawl multiple domains simultaneously
- 🔄 **Scheduled Crawling** - Automated daily crawl jobs with cron
- 🌐 **Robots.txt Support** - Respects website crawling rules
- 📦 **Docker Compose** - One-command deployment for development and production
- 🔐 **Environment-based Configuration** - All settings from `.env` file
- ⚡ **Memory Optimized** - Runs on minimal resources (6$ DigitalOcean droplet)

## Tech Stack

- **Language**: Go 1.21+
- **Search Engine**: Elasticsearch 7.17
- **Queue**: Redis 6
- **Framework**: Gin Web Framework
- **Containerization**: Docker & Docker Compose

## Prerequisites

- Docker & Docker Compose >= 3.8
- Git
- (Optional) Go 1.21+ for local development

## Quick Start

### 1. Clone the Repository

```bash
git clone <your-repo-url>
cd search-engine
```

### 2. Configure Environment

Create or update `.env` file:

```bash
cat > .env << EOF
PORT=8080
ES_HOST=http://elasticsearch:9200
REDIS_HOST=redis
REDIS_PORT=6379
REDIS_DB=0
ENVIRONMENT=development
ENTRY_POINTS=https://www.example.com/
BOT_NAME=MyBot
MAX_CRAWL_DEPTH=50
MAX_PAGES_TO_CRAWL=500
QUEUE_SIZE=50000
MAP_SIZE=50000
MAXIMUM_WORDS_IN_PAGE=300
EOF
```

### 3. Start with Docker Compose

```bash
docker compose --env-file .env up --build
```

The crawler will:
- Start the web server on `http://localhost:8080`
- Initialize Elasticsearch on `http://localhost:9200`
- Start Redis on `localhost:6379`
- Begin crawling from configured entry points

### 4. Check Status

```bash
# View logs
docker compose logs -f app

# Check running containers
docker compose ps

# Access search API
curl http://localhost:8080/search?q=golang
```

## Configuration

All settings are managed via `.env` file or environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `ES_HOST` | `http://elasticsearch:9200` | Elasticsearch URL |
| `REDIS_HOST` | `redis` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_DB` | `0` | Redis database number |
| `ENVIRONMENT` | `development` | App environment |
| `ENTRY_POINTS` | `https://www.example.com` | Comma-separated URLs to crawl |
| `BOT_NAME` | `MyBot` | Crawler user-agent name |
| `MAX_CRAWL_DEPTH` | `50` | Maximum crawl depth per URL |
| `MAX_PAGES_TO_CRAWL` | `500` | Maximum pages to crawl per session |
| `QUEUE_SIZE` | `50000` | Max pending URLs in queue |
| `MAP_SIZE` | `50000` | Max URLs to track in memory |
| `MAXIMUM_WORDS_IN_PAGE` | `300` | Max words to extract per page |

### Example: Custom Entry Points

```bash
export ENTRY_POINTS=https://example1.com/,https://example2.com/,https://example3.com/
docker compose up --build
```

## Project Structure

```
.
├── .github/workflows/
│   └── deploy.yml              # GitHub Actions deployment
├── cmd/
│   └── crawler/
│       └── main.go             # Application entry point
├── internal/
│   ├── api/
│   │   ├── routes.go           # API routes
│   │   └── handlers/
│   │       └── search.go       # Search handler
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── crawler/
│   │   ├── constants.go        # Crawler constants
│   │   ├── crawler.go          # Crawling logic
│   │   ├── fetcher.go          # HTTP fetching
│   │   ├── parser.go           # HTML parsing
│   │   ├── queue.go            # Redis queue management
│   │   ├── robots.go           # robots.txt handling
│   │   └── runner.go           # Crawler worker
│   ├── middleware/
│   │   └── middleware.go       # HTTP middleware
│   ├── models/
│   │   └── models.go           # Data models
│   └── repositories/
│       └── elastic-container.go # Elasticsearch client
├── .env                        # Environment variables
├── .dockerignore               # Docker build ignore
├── docker-compose.yml          # Docker Compose configuration
├── Dockerfile                  # Container image
├── go.mod                      # Go module definition
└── README.md                   # This file
```

## API Endpoints

### Search

```bash
GET /search?q=<query>&from=<offset>&size=<limit>
```

**Parameters:**
- `q` (required): Search query
- `from` (optional): Offset for pagination (default: 0)
- `size` (optional): Number of results (default: 10)

**Example:**

```bash
curl "http://localhost:8080/search?q=golang&size=20"
```

## Development

### Local Setup

1. Install Go 1.21+
2. Install Redis and Elasticsearch locally
3. Update `.env` for local connections:

```bash
ES_HOST=http://localhost:9200
REDIS_HOST=localhost
REDIS_PORT=6379
```

4. Run the application:

```bash
go run ./cmd/crawler/main.go
```

### Running Tests

```bash
go test ./...
```

## Crawling Algorithm

### HTML Traversal: Depth-First Search (DFS)

The crawler uses **Depth-First Search (DFS)** to traverse the HTML DOM tree and extract links. This approach:

1. **Recursive Node Traversal**
   - Starts from the root of the HTML document
   - Recursively visits each child node
   - Processes nodes in depth-first order

2. **Link Extraction**
   ```
   For each HTML node:
     - If node is an <a> (anchor) element:
       * Extract href attribute
       * Resolve relative URLs against base URL
       * Validate and filter link
       * Add to discovered links list
     - Recursively process all child nodes
   ```

3. **Algorithm Characteristics**
   - **Time Complexity**: O(n) where n = number of nodes in DOM
   - **Space Complexity**: O(h) where h = height of DOM tree (recursion stack)
   - **Memory Efficient**: Processes page sequentially without storing entire tree

4. **URL Filtering During Traversal**
   - Ignores fragments (`#anchor`)
   - Skips JavaScript protocols (`javascript:`)
   - Filters mailto and tel links
   - Validates same-domain URLs only
   - Respects `robots.txt` rules
   - Tracks visited URLs to avoid duplicates

### Crawling Flow

```
Entry Points → Redis Queue
     ↓
For each worker:
  1. Pop URL from queue
  2. Fetch page content
  3. Check robots.txt permissions
  4. Detect meta robots noindex tag
  5. Parse HTML with DFS traversal
  6. Extract links and content
  7. Filter links (same domain, allowed paths)
  8. Push new links to queue
  9. Index content in Elasticsearch
  10. Mark URL as visited
  11. Continue with next URL
```

### Code Structure


- **main.go**: Initializes services, starts API server, schedules crawl jobs
- **crawler.go**: Core crawling logic (URL resolution, link extraction, filtering)
- **queue.go**: Redis-backed URL queue with visited tracking
- **fetcher.go**: HTTP client for downloading pages
- **parser.go**: Content extraction and indexing
- **repositories/elastic-container.go**: Elasticsearch integration

## Deployment

### Docker Compose (Production-Ready)

```bash
docker compose --env-file .env up -d
```

Memory limits (for 6$ droplet):
- App: 256MB
- Redis: 256MB
- Elasticsearch: 512MB

### GitHub Actions (Auto-Deploy)

The `.github/workflows/deploy.yml` automatically:
1. Builds Docker image
2. Pushes to Docker Hub
3. Deploys to DigitalOcean droplet via SSH

**Setup:**
1. Add secrets to GitHub:
   - `DOCKER_TOKEN`: Docker Hub token
   - `DOCKER_USERNAME`: Docker Hub username
   - `DROPLET_IP`: DigitalOcean droplet IP
   - `SSH_PRIVATE_KEY`: SSH private key
2. Add variables to GitHub:
   - `DOCKER_USERNAME`: Docker Hub username
   - `PORT`, `ES_HOST`, `REDIS_HOST`, etc.

## Crawling Schedule

By default, the crawler runs:
- **On startup**: Immediately indexes configured entry points
- **Daily**: Runs automatically at midnight (UTC)

To modify the schedule, edit `cmd/crawler/main.go`:

```go
c.AddFunc("0 0 * * *", func() {  // Midnight daily
    runCrawlers(rq, cfg.EntryPoints)
})
```

## Troubleshooting

### Elasticsearch Not Starting

```bash
docker compose logs elasticsearch
```

Issues:
- Memory too low: Increase `ES_JAVA_OPTS` in `docker-compose.yml`
- Port already in use: Change mapped port in compose file

### Redis Connection Refused

Ensure `REDIS_HOST=redis` (not `localhost`) when using Docker Compose.

### Low Memory on Droplet

Reduce in `.env`:
- `MAX_PAGES_TO_CRAWL` → 250
- `QUEUE_SIZE` → 25000
- `MAX_CRAWL_DEPTH` → 30

## Performance Tuning

For optimal performance:

1. **Increase Workers**: In `cmd/crawler/main.go`, change worker count (currently 2)
2. **Adjust Queue Size**: Set in `.env` based on available memory
3. **Batch Size**: Modify crawl depth and page limits
4. **Index Optimization**: Configure Elasticsearch shards/replicas

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push to branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

## Support

For issues, bugs, or feature requests, please open a GitHub issue.

## Roadmap

- [ ] Web UI for search results
- [ ] Advanced query syntax
- [ ] Faceted search
- [ ] Distributed crawling across multiple nodes
- [ ] Machine learning for ranking
- [ ] Real-time crawl status dashboard

Added some change to test
