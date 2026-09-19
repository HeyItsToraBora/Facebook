# Facebook Pages Management Dashboard

A comprehensive dashboard for managing Facebook pages, fetching posts, and automating reactions using multiple accounts.

## Features

- **Account Management**: Store and manage Facebook accounts with credentials, proxies, and user agents
- **Page Management**: Add Facebook pages and fetch their posts via Graph API
- **Post Browser**: View and search through all fetched posts with reaction counts
- **Reaction Tasks**: Create automated reaction tasks with customizable distribution
  - Set percentage for each reaction type (Like, Love, Care, Haha, Wow, Sad, Angry)
  - Specify total number of reactions
  - Distribute reactions across multiple accounts
- **Task Monitoring**: Real-time progress tracking with detailed logs
- **Dashboard**: Overview statistics and charts

## Tech Stack

- **Backend**: Go (Golang) with Gin framework
- **Database**: PostgreSQL with pgx driver
- **Frontend**: Vanilla HTML, CSS, JavaScript with Chart.js
- **Containerization**: Docker & Docker Compose

## Project Structure

```
fb-dashboard/
├── cmd/server/           # Application entry point
├── internal/
│   ├── database/         # Database connection
│   ├── handler/          # HTTP handlers
│   ├── model/            # Data models
│   ├── repository/       # Data access layer
│   └── service/          # Business logic
├── frontend/             # Frontend assets
│   ├── css/
│   ├── js/
│   └── index.html
├── migrations/           # Database migrations
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── Makefile
```

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Docker & Docker Compose (optional)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd fb-dashboard
```

2. Copy environment file:
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. Start with Docker (recommended):
```bash
make docker-up
```

Or run manually:
```bash
# Start PostgreSQL
# Create database 'fb_dashboard'

# Run migrations
make migrate

# Install dependencies
make deps

# Run application
make run
```

4. Access the dashboard at `http://localhost:8080`

## Usage

### Adding Accounts
1. Go to **Accounts** tab
2. Click **Add Account**
3. Enter email, password, user agent, and optional proxy
4. Click **Validate** to test the account

### Adding Pages
1. Go to **Pages** tab
2. Click **Add Page**
3. Enter the Facebook page URL
4. The page ID will be extracted automatically

### Fetching Posts
1. In **Pages** tab, click the download icon on a page
2. Posts will be fetched and stored
3. View posts in the **Posts** tab

### Creating Reaction Tasks
1. Go to **Tasks** tab
2. Click **Create Task**
3. Select a post
4. Configure reaction distribution (percentages)
5. Set total number of reactions
6. Select accounts to use
7. Click **Create Task**

### Running Tasks
1. In **Tasks** tab, click **Play** on a pending task
2. Monitor progress in real-time
3. View logs for detailed information

## API Endpoints

### Accounts
- `POST /api/accounts` - Create account
- `GET /api/accounts` - List accounts
- `GET /api/accounts/:id` - Get account
- `PUT /api/accounts/:id` - Update account
- `DELETE /api/accounts/:id` - Delete account
- `POST /api/accounts/:id/validate` - Validate account

### Pages
- `POST /api/pages` - Create page
- `GET /api/pages` - List pages
- `GET /api/pages/:id` - Get page
- `POST /api/pages/:id/fetch-posts` - Fetch posts from page
- `DELETE /api/pages/:id` - Delete page

### Posts
- `GET /api/posts` - List all posts
- `GET /api/posts/:id` - Get post
- `GET /api/posts/page/:pageId` - Get posts by page

### Tasks
- `POST /api/tasks` - Create task
- `GET /api/tasks` - List tasks
- `GET /api/tasks/:id` - Get task details
- `POST /api/tasks/:id/start` - Start task
- `POST /api/tasks/:id/stop` - Stop task
- `GET /api/tasks/:id/logs` - Get task logs

### Reactions
- `POST /api/reactions/calculate` - Calculate distribution
- `POST /api/reactions/apply` - Apply reaction config

### Dashboard
- `GET /api/dashboard/stats` - Get dashboard statistics

## Reaction Distribution Logic

The system automatically calculates reaction counts based on percentages:

1. User specifies percentages for each reaction type
2. Percentages are normalized to sum to 100%
3. Counts are calculated: `count = round(total * percentage / 100)`
4. Last reaction type gets adjusted to match exact total

Example:
- Total: 100 reactions
- Like: 40% → 40
- Love: 30% → 30
- Care: 20% → 20
- Haha: 10% → 10

## Security Notes

- Passwords are bcrypt hashed before storage
- Use HTTPS in production
- Store `.env` file securely
- Implement proper authentication/authorization for production use
- Facebook automation may violate Terms of Service - use responsibly

## Development

```bash
# Run with hot reload (requires air)
air

# Run tests
make test

# Format code
make fmt

# Lint
make lint
```

## License

MIT License - feel free to use for personal projects.

## Disclaimer

This tool is for educational purposes. Automating interactions on Facebook may violate their Terms of Service. Use at your own risk.