# DeckHub

DeckHub is a lightweight, cross-platform, open-source dashboard designed to control desktop applications from devices connected to a local network.

## Project Status

DeckHub is currently under active development and is not yet ready for production use.

## Implemented Features

- Embedded HTTP server
- JSON configuration management
- Automatic configuration recovery
- Graceful shutdown
- Responsive web interface
- Light, dark and system themes
- Portuguese, English and Spanish localization
- Automatic connection monitoring

## Planned Features

- Linux and Windows application discovery
- Native application icons
- Application launching and closing
- Real-time application monitoring
- Custom application ordering
- Device pairing and access control
- Native desktop interface
- Automatic startup
- Standalone executable distribution

## Technology Stack

- Go
- React
- TypeScript
- Vite
- Tailwind CSS
- React Router
- i18next
- Lucide React

## Development Requirements

- Go 1.27.5
- Node.js 22.24.0
- Yarn 1.22.22

## Development

Install the frontend dependencies:

```bash
yarn --cwd frontend install --frozen-lockfile
```

Start the Go server:

```bash
go run ./cmd/deckhub
```

Start the frontend in a separate terminal:

```bash
yarn --cwd frontend dev
```

Open the following address in your browser:

http://127.0.0.1:5173

The default Go server port is 28467.

Remote network access is currently disabled until device pairing and security mechanisms are implemented.

## Contributing

Contributions, suggestions and bug reports are welcome.

Please open an issue or submit a pull request. Changes are subject to maintainer review before being merged into the official repository.

## License

DeckHub is licensed under the MIT License.

See the [LICENSE](LICENSE) file for details.

Copyright (c) 2026 Alex Amaral