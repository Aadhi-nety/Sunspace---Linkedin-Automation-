# LinkedIn Automation Proof-of-Concept

A sophisticated Go-based LinkedIn automation tool using the Rod library with advanced anti-detection techniques and human-like behavior simulation.

## ⚠️ Important Disclaimer

**This tool is for educational purposes only.** Using automation tools on LinkedIn violates their Terms of Service. This project demonstrates browser automation techniques and should only be used in controlled environments with proper authorization.

## Features

### Core Functionality
- **Authentication System**: Secure login with session persistence and 2FA detection
- **Smart Search**: Advanced user targeting by keywords, location, company, and job title
- **Connection Management**: Automated connection requests with personalized notes
- **Messaging System**: Follow-up messages for newly accepted connections

### Advanced Anti-Detection Techniques (8+ Implemented)
1. **Human-like Mouse Movement**: Bézier curves with variable speed and micro-corrections
2. **Randomized Timing Patterns**: Natural delays between actions simulating human cognition
3. **Browser Fingerprint Masking**: Modified user agents, viewports, and automation flags
4. **Random Scrolling Behavior**: Variable speeds with occasional scroll-back movements
5. **Realistic Typing Simulation**: Keystroke variations with occasional typos and corrections
6. **Mouse Hovering & Movement**: Natural cursor wandering during interactions
7. **Activity Scheduling**: Operates only during configured business hours
8. **Rate Limiting & Throttling**: Conservative daily limits with exponential backoff

## 🚀 Installation

### Prerequisites
- Go 1.21 or higher
- Chrome/Chromium browser installed
- LinkedIn account (for testing purposes only)

### Quick Start
```bash
# Clone the repository
git clone https://github.com/yourusername/linkedin-automation.git
cd linkedin-automation

# Install dependencies
go mod download

# Configure environment
cp .env.example .env
# Edit .env with your configuration

# Configure YAML settings
# Edit config/config.yaml for search criteria

# Run the application
go run cmd/main.go