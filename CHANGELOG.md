# Changelog

## v2.0.0

### Added

- hvm-framework: standalone Go HVM service (no external dependencies)
  compatible with hashburst/blockchain production node
- hvm-framework: /api/contracts GET and POST endpoints
- hvm-framework: /api/contracts/<address> GET endpoint
- hvm-framework: /health endpoint with contract count
- hvm-framework: /favicon.ico 204 handler (no error in browser)
- hvm-framework: concurrent-safe contract registry (sync.RWMutex)
- backend_test.py: test suite for standalone HVM (port 8181)
- .gitignore: comprehensive rules for Go, Python, Node.js, macOS
- CHANGELOG.md: this file

### Fixed

- Removed all emoji from INSTALLATION_GUIDE.md, USAGE_GUIDE.md, deploy.sh,
  backend_test.py, and all script comments
- deploy.sh: added hvm-framework build step
- deploy.sh: replaced emoji output functions with plain [OK]/[WARN]/[ERROR]
- backend_test.py: added HVM framework tests, removed hardcoded external URL
- README.md: replaced placeholder text with complete repository documentation
- Removed .DS_Store and __MACOSX artifacts from repository
- Removed compiled binary (hashburst-core) from repository

### Changed

- README.md: complete rewrite with architecture, API reference, component overview
- INSTALLATION_GUIDE.md: added hvm-framework installation and nginx integration
- USAGE_GUIDE.md: added standalone HVM API examples
- hvm-framework/hvm/hvm.go: improved error responses, concurrent access safety,
  HTTP 201 on successful deploy, favicon handler

## v1.0.0

Initial release with blockchain-core (Go), backend (FastAPI), frontend (React),
DeFi protocols (DEX, lending, staking), scalability (sharding, sidechains,
state channels), and HVM (HBT-20, HBT-721).
