# GophKeeper - Password Manager

GophKeeper is a secure client-server password manager system that allows users to safely store and synchronize their private data including passwords, text data, binary files, and bank card information.

## Features

- **Secure Storage**: Client-side encryption ensures your data is protected
- **Multi-platform**: CLI client works on Windows, Linux, and macOS
- **Data Types**: Support for login/password pairs, text data, binary data, and bank cards
- **Synchronization**: Seamless sync between multiple authorized clients
- **Metadata**: Store additional information with any data entry

## Architecture

```
├── cmd/
│   ├── server/          # Server application entry point
│   └── client/          # CLI client application entry point
├── internal/
│   ├── server/          # Server-side business logic
│   │   ├── handlers/    # HTTP handlers
│   │   ├── middleware/  # Authentication middleware
│   │   ├── models/      # Data models
│   │   └── storage/     # Database layer
│   ├── client/          # Client-side business logic
│   │   ├── commands/    # CLI commands
│   │   ├── crypto/      # Encryption/decryption
│   │   └── sync/        # Synchronization logic
│   └── shared/          # Shared utilities and types
│       ├── auth/        # Authentication utilities
│       ├── crypto/      # Cryptographic functions
│       └── types/       # Common data types
├── pkg/                 # Public API packages
├── migrations/          # Database migrations
└── docs/               # Documentation
```

## Getting Started

### Server Setup

1. Set up PostgreSQL database
2. Run database migrations
3. Configure environment variables
4. Start the server: `go run cmd/server/main.go`

### Client Usage

1. Register: `gophkeeper register <username>`
2. Login: `gophkeeper login <username>`
3. Add data: `gophkeeper add <type> <name>`
4. List data: `gophkeeper list`
5. Sync: `gophkeeper sync`

## Data Types

- **Login/Password**: Store website credentials
- **Text**: Store arbitrary text data
- **Binary**: Store files and binary data
- **Bank Card**: Store credit/debit card information

## Security

- All data is encrypted client-side before transmission
- Uses AES-256-GCM for symmetric encryption
- PBKDF2 for key derivation from user passwords
- JWT tokens for authentication
- TLS for secure communication

## Building

```bash
# Build server
go build -o bin/server cmd/server/main.go

# Build client for current platform
go build -o bin/client cmd/client/main.go

# Cross-platform builds
make build-all
```

## Testing

```bash
go test ./... -v -cover
```

## License

MIT License
