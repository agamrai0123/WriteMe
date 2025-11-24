# WriteWithMe

A collaborative writing platform built with Go and designed for writers to connect, share ideas, and create together.

## Features

- User authentication (signup/login)
- Clean, modern UI with consistent styling
- Responsive design
- Session management with cookies
- RESTful API structure

## Prerequisites

- Go 1.25 or higher
- Modern web browser

## Getting Started

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd writewithme
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure the application**
   
   Edit `config/config.json` to customize settings:
   - `server_port`: The port the server will run on (default: 8080)
   - `is_production`: Set to `true` for production deployment
   - `logging`: Configure log level and file path

4. **Run the application**
   ```bash
   go run cmd/main.go
   ```

5. **Access the application**
   
   Open your browser and navigate to:
   ```
   http://localhost:8080/writewithme/api/v1/
   ```

## Project Structure

```
writewithme/
├── cmd/
│   └── main.go           # Application entry point
├── pkg/
│   ├── config.go         # Configuration management
│   ├── handlers.go       # HTTP request handlers
│   ├── logger.go         # Logging setup
│   ├── models.go         # Data models
│   ├── render.go         # Template rendering
│   ├── routes.go         # Route definitions
│   └── service.go        # Service setup and lifecycle
├── web/
│   ├── static/
│   │   ├── css/          # Stylesheets
│   │   └── js/           # JavaScript files
│   └── templates/        # HTML templates
├── config/
│   └── config.json       # Application configuration
└── go.mod                # Go module definition
```

## API Endpoints

- `GET /` - Home page
- `GET /about` - About page
- `GET /login` - Login page
- `POST /login` - Process login
- `GET /signup` - Signup page
- `POST /signup` - Process signup

## Current Status

✅ User authentication (in-memory storage)
✅ Session management
✅ Responsive UI with consistent styling
✅ Template rendering system
🔲 Database integration (planned)
🔲 Collaborative writing features (planned)
🔲 Real-time collaboration (planned)

## Next Steps

- Add database support (PostgreSQL/MySQL)
- Implement collaborative writing rooms
- Add real-time features with WebSockets
- Create document version control
- Add user profiles and preferences

## Technologies Used

- **Backend**: Go (Golang)
  - Gin web framework
  - Zerolog for logging
  - Viper for configuration
  - bcrypt for password hashing
- **Frontend**: HTML templates, CSS, JavaScript
  - Bootstrap for base styling
  - Custom CSS for cohesive design

## Development

To run in development mode with hot-reloading templates, ensure `is_production` is set to `false` in the config file.

## License

[Add your license here]

## Contributing

[Add contribution guidelines here]
