# LiorUI

> **Code builds everything.** LiorUI is a local-first desktop workspace for turning ideas, references, and conversations into working project prototypes.

[English](README.md) · [中文](README.zh-CN.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [العربية](README.ar.md) · [Bahasa Indonesia](README.id.md)

## Install

### macOS — Homebrew (recommended)

LiorUI is distributed as a Homebrew Cask. Install or update it from Terminal:

```bash
brew update
brew install --cask blue-idea/tap/liorui
```

Update an existing installation:

```bash
brew update
brew upgrade --cask liorui
```

Uninstall:

```bash
brew uninstall --cask liorui
```

If Homebrew is not installed yet, follow the [official Homebrew installation guide](https://brew.sh/), then run the commands above. Homebrew installs `LiorUI.app` for normal use from the Applications folder.

### macOS — release download

Download the latest [`LiorUI.dmg`](https://github.com/blue-idea/lior-ui/releases) and drag `LiorUI.app` into `/Applications`. If macOS blocks the first launch because the downloaded app is quarantined, run:

```bash
xattr -dr com.apple.quarantine /Applications/LiorUI.app
```

Or use the repository installer, which downloads the latest release and installs it into `/Applications`:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/blue-idea/lior-ui/main/scripts/install-mac.sh)"
```

### Other platforms and source builds

Use a platform release when one is available, or build locally with the instructions in [Build from source](#build-from-source).

## Why LiorUI

LiorUI is for the fast, visual part of software creation: describe an idea, shape the product direction, generate a working prototype, and keep refining it through code and preview. It is designed in the same space as Google Stitch, Bolt.new, and v0, while keeping the project workspace on your machine.

LiorUI is **not a replacement for Claude Code, Cursor, or other coding agents**. It is a complementary prototyping layer for teams and individuals who want a local project, a live preview, and a short path from visual intent to editable code.

![LiorUI home with platform selection, style presets, and model selection](assets/readme/main.png)

*Start a Web, Desktop, or App prototype from one focused workspace with prompt input, style presets, and model selection.*

## Feature Walkthrough & Screenshots

### 1. Blueprint before code & Live preview

Before writing any code, LiorUI clarifies key features, layout, and visual direction through structured questions and generates a comprehensive design blueprint. Once you approve the blueprint, implementation starts in the local sandbox with dual-pane code and live preview.

![LiorUI interactive workspace with live preview](assets/readme/build.png)

*Interactive workspace: Clarify requirements and approve blueprints on the left, with real-time Web preview and code inspection on the right.*

### 2. Local edit mode & Inspector

No need to regenerate the whole page for small updates. Activate **Local Edit** in live preview and click any element to enter Inspector mode. LiorUI identifies the exact component file path and line numbers (e.g. `src/app/page.tsx Lines 86-121`), providing quick style buttons and targeted prompt edits.

![LiorUI local edit and inspector mode](assets/readme/edit.png)

*Inspect element source ranges and make quick adjustments to colors, spacing, text, or apply targeted AI edits.*

### 3. Design & style center

#### Curated design system templates
Choose from industrial design system presets (such as Midnight Slate, Linear, Stripe, Supabase, Vercel, Airbnb, Notion, and more), organized by Web, Mobile App, and Desktop.

![LiorUI design and style templates](assets/readme/style.png)

*Browse and apply curated design system presets across Web, Mobile, and Desktop platforms.*

#### Reference extractor
Provide a brand keyword (e.g. Linear, Stripe, Apple, Raycast) or upload a design reference screenshot to automatically extract color tokens, typography, radii, and reusable style prompts.

![LiorUI style reference extractor](assets/readme/style2.png)

*Extract design tokens and style prompts from a brand keyword or uploaded reference image.*

### 4. Plugin catalog & component ecosystem

Connect reusable tools and external component registries via the Component Center (powered by MCP), including Google Stitch, Mobbin, Awwwards, Expo, shadcn/ui, Playwright, Magic UI, Remotion, Figma, and Lucide Icons.

![LiorUI component and tool catalog](assets/readme/plugin.png)

*Connect MCP tools, design systems, and component catalogs directly from the component center.*

### 5. Version time machine & safe snapshots

Every AI update automatically creates a local Git checkpoint. Use the Version Time Machine to inspect change history, view code diffs, and safely roll back to any previous snapshot.

![LiorUI version time machine](assets/readme/version.png)

*Automated version checkpoints with visual diff inspection and instant rollback.*

### 6. Model setup & localization preferences

#### Flexible LLM provider settings
Configure OpenAI, DeepSeek, local Ollama, or any custom OpenAI-compatible endpoint. Each provider supports its own Base URL, API key, and model name, with connection testing before saving.

![LiorUI model provider settings](assets/readme/llm.png)

*Configure custom OpenAI-compatible endpoints, Ollama, and test connections.*

#### Multi-language preferences
Switch the application user interface between English, Simplified Chinese, Spanish, French, and other languages seamlessly.

![LiorUI language preferences](assets/readme/language.png)

*Interface localization settings for global workflows.*

### 7. Generated prototype showcase

High-fidelity prototype generated from natural language prompts, featuring polished responsive layouts, rich typography, and interactive components:

![LiorUI generated prototype showcase](assets/readme/project1.png)

*High-fidelity prototype example: PawHeart pet health and adoption platform.*

<details>
<summary><b>View full page screenshot</b></summary>

![LiorUI generated prototype full page](assets/readme/project.png)

</details>

## Core capabilities

| Capability | What it does |
| --- | --- |
| **Local-first workflow** | Keeps project files, SQLite app data, conversation history, previews, and version snapshots in the local desktop workspace. Remote model traffic only goes to the provider you configure. |
| **Localization** | Provides English and Simplified Chinese UI and model-response instructions. The documentation is available in English, Chinese, Spanish, Portuguese, French, and Japanese. |
| **Custom models and providers** | Configure OpenAI, DeepSeek, local Ollama, or any custom OpenAI-compatible endpoint with its own Base URL, API key, and model name. |
| **Blueprint before code** | Clarifies product features, layout, and visual direction before code generation, then waits for blueprint approval before implementation. |
| **Local sandbox and isolation** | Runs the generated project in a local preview environment and validates production builds inside a temporary detached Git Worktree. This keeps verification changes away from the main workspace. |
| **Automatic code repair** | Runs TypeScript diagnostics and build checks, feeds actionable problems back into the repair loop, and verifies the result before marking a build complete. |
| **Partial redraw and local editing** | Select an element in the live preview, resolve its component path and source region, inspect its box model, and submit a targeted change without rewriting the whole page. |
| **Multi-turn conversation** | Continue a project through incremental prompts, clarification answers, attachments, and follow-up edits while keeping the live preview and changed files in context. |
| **Style extraction and definition** | Start from a brand name, design reference, or uploaded screenshot. Extract a palette, typography, radius, tags, and reusable style prompt, then save it as a Web, App, or Desktop preset. |
| **Component-first projects** | Begin with starter templates and reusable UI primitives, inspect the component behind a preview element, and use the component center to connect tools and component resources. |
| **Live preview and project snapshots** | Run Web, Desktop, and App previews, capture project covers, inspect source code, export a standalone ZIP, and revisit version snapshots. |

## The workflow

1. **Describe the product.** Choose Web, Desktop, or App and describe the prototype in natural language.
2. **Clarify the intent.** Answer optional questions about features, layout, colors, and mood.
3. **Approve the blueprint.** Review the generated design direction before implementation starts.
4. **Build in the local sandbox.** LiorUI writes the project, installs missing dependencies when needed, starts the preview, and verifies the code.
5. **Refine through conversation.** Ask for another page, a new interaction, a different visual direction, or a focused change to one selected component.
6. **Extract and reuse style.** Save a design language as a preset and apply it to future prototypes.
7. **Review and export.** Inspect the preview and source, capture a cover, roll back a snapshot, or export the project.

## Build from source

### Prerequisites

- Go `1.26+`
- Node.js `20+`
- pnpm `9+`
- Wails CLI `2.13+`
- Git `2.30+`

Install the Wails CLI and check the native toolchain:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails doctor
```

Clone the repository and install the frontend dependencies:

```bash
git clone https://github.com/blue-idea/lior-ui.git
cd lior-ui/frontend
pnpm install
cd ..
```

Start the desktop development app with live reload:

```bash
wails dev
```

Build a production package:

```bash
wails build
```

## Quality checks

Run the checks that match the area you changed:

```bash
# Go backend tests
go test -v -race -cover ./...

# README and release-script contract tests
pnpm test:readme
pnpm test:scripts

# Frontend tests, lint, typecheck, and build
pnpm --prefix frontend test
pnpm --prefix frontend run lint
pnpm --prefix frontend exec tsc -p tsconfig.json --noEmit
pnpm --prefix frontend run build
```

UI changes should also be verified with the repository Playwright flows and screenshot evidence.

## Repository layout

```text
LiorUI/
├── assets/readme/       # README product screenshots
├── config/              # Shared application and release configuration
├── frontend/            # React + TypeScript desktop UI
├── internal/            # Go services for projects, agents, previews, and verification
├── scripts/             # Release and documentation contract tests
├── build/               # Wails packaging assets
├── app.go               # Wails application bridge
└── README*.md           # Localized project documentation
```

## Documentation languages

The default documentation is English. Use the language links at the top of any README to switch between:

- [English](README.md)
- [中文](README.zh-CN.md)
- [Español](README.es.md)
- [Português](README.pt-BR.md)
- [Français](README.fr.md)
- [日本語](README.ja.md)
- [Deutsch](README.de.md)
- [한국어](README.ko.md)
- [العربية](README.ar.md)
- [Bahasa Indonesia](README.id.md)

## License

See the repository for the current license and contribution terms.
