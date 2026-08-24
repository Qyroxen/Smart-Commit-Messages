# ⚡ Smart Commit Messages

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v2.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Transform tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`transform` `data-processing` `cli` `golang`

---

## What is Smart-Commit-Messages?

**Smart-Commit-Messages** is a data transformation tool that converts, formats, and processes files between different formats.

## Features

- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Smart-Commit-Messages.git
cd Smart-Commit-Messages

# Build
go build -o smart-commit-messages .

# Run
./smart-commit-messages Usage: commit-msg <diff-file>
```

### Or directly with `go run`:
```bash
go run main.go Usage: commit-msg <diff-file>
```

## Usage

```bash
# Basic usage
./smart-commit-messages Usage: commit-msg <diff-file>

# With flags
./smart-commit-messages Usage: commit-msg <diff-file> value Usage: commit-msg <diff-file>
```

### Example Output

```
$ ./smart-commit-messages Usage: commit-msg <diff-file>
Usage: commit-msg <diff-file>
Error:
Commit Message Generator
```

## Project Structure

```
Smart-Commit-Messages/
  main.go          # Entry point (43 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
