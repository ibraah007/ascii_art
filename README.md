# ASCII Art Generator

A Go program that converts text into graphic representations using ASCII art characters. This project takes input strings and outputs them in stylized ASCII format using predefined banner templates.

![ASCII Art Example](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)

## 📋 Table of Contents
- [Features](#features)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Usage](#usage)
- [Supported Banners](#supported-banners)
- [Examples](#examples)
- [Testing](#testing)
- [Contributing](#contributing)
- [License](#license)

## ✨ Features

- ✅ Convert text to ASCII art using multiple banner styles
- ✅ Support for letters, numbers, spaces, and special characters
- ✅ Handle newline characters (`\n`) in input
- ✅ Three different banner templates: Standard, Shadow, and Thinkertoy
- ✅ Command-line interface with flexible input options
- ✅ Unit tested with comprehensive test coverage
- ✅ Clean, modular architecture

## 📁 Project Structure

```
ascii-art/
├── cmd/
│   ├── main.go              # Entry point and CLI handler
│   ├── standard.txt         # Standard banner template
│   ├── shadow.txt           # Shadow banner template
│   └── thinkertoy.txt       # Thinkertoy banner template
├── pkg/
│   ├── banner/
│   │   ├── LoadBanner.go    # Banner file loading logic
│   │   └── LoadBanner_test.go # Tests for banner loading
│   └── render/
│       ├── RenderChars.go   # Character rendering engine
│       └── RenderChars_test.go # Tests for rendering
├── .gitignore              # Git ignore rules
├── LICENSE                 # Project license
├── README.md               # This documentation file
└── go.mod                  # Go module definition
```

## 🚀 Installation

### Prerequisites
- Go 1.21 or higher
- Git

### Clone and Build
```bash
# Clone the repository
git clone https://learn.zone01kisumu.ke/git/bkoimett/ascii-art.git
cd ascii-art

# Build the project
go build -o ascii-art ./cmd/main.go

# Alternatively, install globally
go install ./cmd/main.go
```

## 📖 Usage

### Basic Usage
```bash
# Run directly with go run
go run ./cmd/main.go "Hello"

# Or using the compiled binary
./ascii-art "Hello There"

# With newlines
./ascii-art "Hello\nThere"

# Empty string
./ascii-art "" | cat -e
```

### Command Line Options
```bash
# Default banner (standard)
./ascii-art "Hello World"

# Specify banner type
./ascii-art --banner=shadow "Shadow Style"
./ascii-art --banner=thinkertoy "Thinkertoy Style"

# Read from file
./ascii-art --file=input.txt

# Help message
./ascii-art --help
```

## 🎨 Supported Banners

The program supports three different ASCII art styles:

1. **`standard`** - Default style, clean and readable
2. **`shadow`** - Shadow effect style with depth
3. **`thinkertoy`** - Blocky, retro computer terminal style

Each banner file contains 95 printable ASCII characters, with each character represented in an 8-line height format.

## 📊 Examples

### Single Word
```bash
$ go run ./cmd/main.go "Hello"
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
```

### Multiple Words with Newlines
```bash
$ go run ./cmd/main.go "Hello\nThere"
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
 _______   _                           
|__   __| | |                          
   | |    | |__     ___   _ __    ___  
   | |    |  _ \   / _ \ | '__|  / _ \ 
   | |    | | | | |  __/ | |    |  __/ 
   |_|    |_| |_|  \___| |_|     \___| 
                                       
                                       
```

### Special Characters
```bash
$ go run ./cmd/main.go "{Hello There}"
   __  _    _          _   _                 _______   _                           __    
  / / | |  | |        | | | |               |__   __| | |                          \ \   
 | |  | |__| |   ___  | | | |   ___            | |    | |__     ___   _ __    ___   | |  
/ /   |  __  |  / _ \ | | | |  / _ \           | |    |  _ \   / _ \ | '__|  / _ \   \ \ 
\ \   | |  | | |  __/ | | | | | (_) |          | |    | | | | |  __/ | |    |  __/   / / 
 | |  |_|  |_|  \___| |_| |_|  \___/           |_|    |_| |_|  \___| |_|     \___|  | |  
  \_\                                                                              /_/   
                                                                                         
```

## 🧪 Testing

Run the test suite to ensure everything works correctly:

```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./pkg/banner/...
go test ./pkg/render/...

# Run tests with verbose output
go test -v ./pkg/...

# Run tests with coverage report
go test -cover ./...
```

### Test Coverage
- **LoadBanner**: Tests banner file loading and error handling
- **RenderChars**: Tests ASCII art generation with various inputs
- **Edge Cases**: Empty strings, newlines, special characters

## 🤝 Contributing

### Group Members
- **Benjamin Koimett** - [@bkoimett](https://learn.zone01kisumu.ke/git/bkoimett)
- **Ibrahim Samwel** - [@ibrsamwel](https://learn.zone01kisumu.ke/git/ibrsamwel)
- **Kipkosgei Silas** - [@ksilas](https://learn.zone01kisumu.ke/git/ksilas)

### Development Workflow
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Code Style
- Follow Go standard formatting (`gofmt`)
- Write comprehensive tests for new features
- Update documentation for API changes
- Use meaningful variable and function names

## 📄 License

This project is licensed under the terms specified in the [LICENSE](LICENSE) file.

## 🔧 Technical Details

### Banner Format
- Each character has a height of 8 lines
- Characters are separated by newlines
- 95 printable ASCII characters supported
- Files are formatted specifically and should not be modified

### Implementation Notes
- Uses Go's standard `fmt`, `os`, and `strings` packages
- Implements efficient file I/O operations
- Handles edge cases like empty strings and multiple newlines
- Modular design for easy maintenance and testing

## 📈 Project Progress

- [x] Basic ASCII art generation
- [x] Support for multiple banner styles
- [x] Newline character handling
- [x] Unit test coverage
- [x] Command-line interface
- [ ] Additional banner styles
- [ ] Color output support
- [ ] GUI interface

---

**Created with ❤️ by Team BwanaChairman and The Boys**