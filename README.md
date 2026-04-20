# SSH Portfolio 🚀

Welcome to **SSH Portfolio** — showcase your work through an interactive, elegant terminal user interface served directly over SSH.

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat-square&logo=go)](https://golang.org/)
[![Charm Bubble Tea](https://img.shields.io/badge/Charm-Bubble%20Tea-B7A0E8?style=flat-square)](https://github.com/charmbracelet/bubbletea)
[![Charm Wish](https://img.shields.io/badge/Charm-Wish-F4D03F?style=flat-square)](https://github.com/charmbracelet/wish)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

---

## 🌟 Introduction

**SSH Portfolio** is a unique CLI tool that serves your professional portfolio over SSH using **Go** and the **Charm ecosystem**. Instead of a traditional web portfolio, visitors connect via a simple SSH command to explore your projects, skills, and contact information through a polished TUI.

### What Makes It Special?
It transforms the humble terminal into a beautiful, interactive showcase. Built with modern Go tools, it offers:

- **Interactive Terminal UI**: Seamless navigation with arrow keys and keyboard shortcuts.
- **Built-in SSH Server**: Powered by Charm's `Wish` library for secure, high-performance connections.
- **YAML Driven**: Simple, declarative configuration to define your entire profile.
- **Premium Styling**: Vibrant layouts and color schemes using `Lipgloss` (Catppuccin-inspired).
- **Zero Dependencies**: Visitors only need an SSH client — which is already on every system.
- **Docker Ready**: Deploy in seconds with included Docker and Compose files.

---

## 🛠️ Key Features

- **Project Showcase**: Display your work with descriptions, tech stacks, and direct links.
- **Skills Matrix**: Categorize your expertise with visual proficiency indicators.
- **Experience Timeline**: A clean, structured view of your professional journey.
- **Responsive Layout**: Adapts beautifully to different terminal sizes.

---

## 🚀 Quickstart

Get your portfolio running in under 5 minutes:

### 1. Clone the repository
```bash
git clone https://github.com/hemanithin/tui-portfolio.git
cd tui-portfolio
```

### 2. Run with Go
```bash
go run main.go
```

### 3. Connect (from another terminal)
```bash
ssh localhost -p 8301
```

---

## ⚙️ Architecture

SSH Portfolio is built with a modern Go stack:
- **Go 1.24+**: Leveraging the latest language features and performance.
- **Bubble Tea**: The foundation for the interactive TUI.
- **Wish**: SSH server middleware for handling connections and PTYs.
- **Lipgloss**: Advanced terminal styling and layout engine.

---

## 🎨 Example View

When someone connects to your SSH portfolio, they are greeted with a premium interface:

```text
  About      Experience    Projects    Skills  
────────────────────────────────────────────

   ██╗  ██╗███████╗███╗   ███╗ █████╗ ███╗   ██╗██╗████████╗██╗  ██╗██╗███╗   ██╗
   ██║  ██║██╔════╝████╗ ████║██╔══██╗████╗  ██║██║╚══██╔══╝██║  ██║██║████╗  ██║
   ███████║█████╗  ██╔████╔██║███████║██╔██╗ ██║██║   ██║   ███████║██║██╔██╗ ██║
   ██╔══██║██╔══╝  ██║╚██╔╝██║██╔══██║██║╚██╗██║██║   ██║   ██╔══██║██║██║╚██╗██║
   ██║  ██║███████╗██║ ╚═╝ ██║██║  ██║██║ ╚████║██║   ██║   ██║  ██║██║██║ ╚████║
   ╚═╝  ╚═╝╚══════╝╚═╝     ╚═╝╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝   ╚═╝   ╚═╝  ╚═╝╚═╝╚═╝  ╚═══╝

             Full Stack Developer & AI Enthusiast

        Hi, I am Hemanithin K S!
        Passionate developer specializing in automation,
        Spring Boot, and AI-driven solutions.

        Navigate with arrow keys and explore my work.

  ← → pages  │  q quit
```

---

## 👤 Who Is This For?

- **Developers** looking for a unique way to stand out.
- **DevOps Engineers** showcasing terminal-based tools and automation.
- **CLI Enthusiasts** who prefer the terminal over a browser.
- **Minimalists** wanting a zero-JavaScript, lightning-fast portfolio.

---

## 📜 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
