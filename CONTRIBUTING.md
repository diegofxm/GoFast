# Contributing to GoFast Dynamic API

🎉 **Thank you for your interest in contributing to GoFast!** 

GoFast is a community-driven project that aims to provide a powerful, simple, and professional headless CMS and API framework. We welcome contributions from developers of all skill levels.

## 🚀 Quick Start for Contributors

### Prerequisites
- **Go 1.21+** - Latest stable version recommended
- **Git** - For version control
- **Basic knowledge** of REST APIs and databases

### Development Setup
```bash
# Fork and clone the repository
git clone https://github.com/your-username/gofast.git
cd gofast

# Build and test
go build -o gofast cmd/gofast/main.go
./gofast setup
./gofast migrate
./gofast serve
```

## 📋 Ways to Contribute

### 🐛 Bug Reports
- **Search existing issues** before creating new ones
- **Use the bug report template** with clear reproduction steps
- **Include system information** (OS, Go version, database)
- **Provide minimal reproducible examples**

### ✨ Feature Requests
- **Check the roadmap** to avoid duplicate requests
- **Describe the use case** and expected behavior
- **Consider backward compatibility** implications
- **Propose implementation approach** if possible

### 🔧 Code Contributions
- **Bug fixes** - Always welcome with tests
- **New features** - Discuss in issues first
- **Performance improvements** - Include benchmarks
- **Documentation** - Help improve clarity

### 📚 Documentation
- **API documentation** improvements
- **Tutorial and guides** for common use cases
- **Code comments** and inline documentation
- **README** and setup instructions

## 🛠️ Development Guidelines

### Code Style
- **Follow Go conventions** - Use `gofmt` and `golint`
- **Write clear variable names** - Avoid abbreviations
- **Add comments** for complex logic
- **Keep functions small** and focused

### Architecture Principles
- **Single responsibility** - Each module has one purpose
- **Database agnostic** - Support SQLite, MySQL, PostgreSQL
- **Zero dependencies** - Minimize external packages
- **Backward compatibility** - Don't break existing APIs

### Testing Requirements
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Test specific package
go test ./internal/api
```

### Commit Message Format
```
type(scope): brief description

Detailed explanation of the change, including:
- What was changed and why
- Any breaking changes
- Related issue numbers

Examples:
feat(library): add thumbnail generation for videos
fix(auth): resolve JWT token expiration issue
docs(readme): update installation instructions
```

## 📁 Project Structure

```
gofast/
├── cmd/gofast/           # Main application entry point
├── internal/
│   ├── api/             # HTTP handlers and routes
│   ├── auth/            # Authentication logic
│   ├── config/          # Configuration management
│   ├── database/        # Database operations
│   ├── models/          # Data models
│   └── collections/     # Dynamic collection handling
├── storage/             # Default data directory
├── docs/                # Documentation
└── tests/               # Integration tests
```

## 🔄 Pull Request Process

### Before Submitting
1. **Create an issue** to discuss major changes
2. **Fork the repository** and create a feature branch
3. **Write tests** for new functionality
4. **Update documentation** as needed
5. **Run all tests** and ensure they pass

### PR Requirements
- **Clear title** describing the change
- **Detailed description** with context and motivation
- **Link to related issues** using "Fixes #123" or "Closes #123"
- **Screenshots** for UI changes (if applicable)
- **Breaking changes** clearly documented

### Review Process
- **Maintainer review** within 48 hours
- **Address feedback** promptly and professionally
- **Squash commits** before merging (if requested)
- **Update branch** with latest main if needed

## 🎯 Priority Areas

### High Priority
- **Performance optimizations** - Database queries, memory usage
- **Security improvements** - Input validation, authentication
- **Cross-platform compatibility** - Windows, Linux, macOS
- **Database driver improvements** - Better error handling

### Medium Priority
- **New field types** - Date ranges, arrays, custom types
- **Advanced search** - Full-text search, filtering
- **File processing** - Video thumbnails, image optimization
- **API versioning** - Backward compatibility strategies

### Low Priority
- **UI improvements** - Better Swagger documentation
- **Developer tools** - CLI enhancements, debugging
- **Integrations** - Webhooks, external services
- **Performance monitoring** - Metrics and logging

## 🚫 What We Don't Accept

- **Breaking changes** without major version bump
- **Large dependencies** that increase binary size significantly
- **Platform-specific code** without cross-platform alternatives
- **Incomplete features** without proper documentation
- **Code without tests** for new functionality

## 🤝 Community Guidelines

### Be Respectful
- **Professional communication** in all interactions
- **Constructive feedback** that helps improve the project
- **Inclusive language** that welcomes all contributors
- **Patient mentoring** for new contributors

### Be Collaborative
- **Share knowledge** and help others learn
- **Credit contributors** for their work
- **Discuss before implementing** major changes
- **Review others' PRs** when possible

## 📞 Getting Help

### Communication Channels
- **GitHub Issues** - Bug reports and feature requests
- **GitHub Discussions** - General questions and ideas
- **Pull Request Comments** - Code-specific discussions

### Maintainer Response Times
- **Bug reports** - Within 24 hours
- **Feature requests** - Within 48 hours
- **Pull requests** - Within 48 hours
- **Security issues** - Within 12 hours

## 🏆 Recognition

### Contributors
All contributors are recognized in:
- **CONTRIBUTORS.md** file
- **Release notes** for significant contributions
- **GitHub contributors** section

### Maintainer Path
Active contributors may be invited to become maintainers based on:
- **Consistent quality contributions**
- **Community involvement** and helpfulness
- **Understanding of project goals** and architecture
- **Commitment to long-term involvement**

## 📄 Legal

### License Agreement
By contributing to GoFast, you agree that your contributions will be licensed under the same [MIT License](LICENSE) that covers the project.

### Copyright
- **Retain your copyright** on contributed code
- **Grant permission** for use under project license
- **No patent claims** against the project or users

---

## 🎉 Thank You!

Every contribution, no matter how small, makes GoFast better for everyone. Whether you're fixing a typo, reporting a bug, or implementing a major feature, your help is appreciated!

**Happy coding!** 🚀

---

*For questions about contributing, please open a GitHub Discussion or contact the maintainers.*
