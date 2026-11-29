# LiorUI

> **Code baut alles.** LiorUI ist ein lokaler Desktop-Arbeitsbereich, um Ideen, Referenzen und Unterhaltungen in lauffähige Projekt-Prototypen zu verwandeln.

[English](README.md) · [中文](README.zh-CN.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [العربية](README.ar.md) · [Bahasa Indonesia](README.id.md)

## Installation

### macOS — Homebrew (empfohlen)

LiorUI wird als Homebrew Cask bereitgestellt. Über das Terminal installieren oder aktualisieren:

```bash
brew update
brew install --cask blue-idea/tap/liorui
```

Bestehende Installation aktualisieren:

```bash
brew update
brew upgrade --cask liorui
```

Deinstallieren:

```bash
brew uninstall --cask liorui
```

Falls Homebrew noch nicht installiert ist, bitte der [offiziellen Homebrew-Anleitung](https://brew.sh/) folgen und danach die obigen Befehle ausführen.

### macOS — Release-Download

Laden Sie das neueste [`LiorUI.dmg`](https://github.com/blue-idea/lior-ui/releases) herunter und ziehen Sie `LiorUI.app` in `/Applications`. Falls macOS den ersten Start wegen Quarantäne blockiert:

```bash
xattr -dr com.apple.quarantine /Applications/LiorUI.app
```

Oder das Installationsskript des Repositorys verwenden:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/blue-idea/lior-ui/main/scripts/install-mac.sh)"
```

### Andere Plattformen und Quellcode-Builds

Verwenden Sie bei Verfügbarkeit ein Plattform-Release oder bauen Sie lokal gemäß [Aus dem Quellcode bauen](#aus-dem-quellcode-bauen).

## Warum LiorUI

LiorUI ist für die schnelle, visuelle Phase der Softwareentwicklung konzipiert: Ideen beschreiben, die Produktrichtung festlegen, einen lauffähigen Prototyp generieren und diesen durch Code und Live-Vorschau kontinuierlich verfeinern. Es bewegt sich im gleichen Umfeld wie Google Stitch, Bolt.new und v0, behält den Arbeitsbereich und Ablauf jedoch auf Ihrem lokalen Rechner.

LiorUI ist **kein Ersatz für Claude Code, Cursor oder andere Coding-Agents**. Es ist eine komplementäre Prototyping-Schicht für alle, die ein lokales Projekt, eine Live-Vorschau und einen direkten Weg von der visuellen Vorstellung zu editierbarem Code wünschen.

![LiorUI Startbildschirm mit Plattform-, Stil- und Modellauswahl](assets/readme/main.png)

*Starten Sie einen Web-, Desktop- oder App-Prototyp aus einem fokussierten Arbeitsbereich mit Prompteingabe, Stilvorlagen und Modellauswahl.*

## Screenshots und visueller Rundgang

### 1. Blueprint vor dem Code & Live-Vorschau

Vor dem Schreiben von Code klärt LiorUI Kernfunktionen, Layout und visuelle Ausrichtung durch strukturierte Fragen und erstellt einen vollständigen Design-Blueprint. Nach der Freigabe beginnt die Implementierung in der lokalen Sandbox mit Live-Vorschau und Codeansicht.

![LiorUI interaktiver Arbeitsbereich](assets/readme/build.png)

*Anforderungen klären und Blueprints im linken Bereich freigeben, während rechts die Web-Vorschau und der Code synchron dargestellt werden.*

### 2. Lokale Bearbeitung & Inspektor-Modus (Local Edit)

Kleine Änderungen erfordern kein Neugenerieren der gesamten Seite. Aktivieren Sie **Local Edit** in der Live-Vorschau und wählen Sie ein beliebiges Element aus. LiorUI identifiziert den genauen Komponentenpfad und Zeilenbereich (z. B. `src/app/page.tsx Lines 86-121`) für schnelle Anpassungen oder gezielte KI-Prompts.

![LiorUI Lokale Bearbeitung und Inspektor](assets/readme/edit.png)

*Quellcodebereiche direkt ansteuern und Farben, Abstände, Texte oder gezielte Anweisungen präzise anpassen.*

### 3. Design-Center & Stilvorlagen

#### Industrielle Designsystem-Vorlagen
Wählen Sie aus praxiserprobten Voreinstellungen (wie Midnight Slate, Linear, Stripe, Supabase, Vercel, Airbnb, Notion u. a.), geordnet nach Web, Mobile App und Desktop.

![LiorUI Design- und Stilvorlagen](assets/readme/style.png)

*Durchsuchen und Anwenden von Designsystem-Vorlagen für Web-, Mobil- und Desktop-Plattformen.*

#### Stil-Referenzextraktor (Reference Extractor)
Geben Sie einen Markennamen ein (z. B. Linear, Stripe, Apple, Raycast) oder laden Sie einen Design-Screenshot hoch, um Farbpaletten, Typografie, Radien und wiederverwendbare Prompts automatisch zu extrahieren.

![LiorUI Stil-Referenzextraktor](assets/readme/style2.png)

*Design-Tokens und Prompts anhand von Markennamen oder Referenzbildern automatisch extrahieren.*

### 4. Komponenten-Katalog & MCP-Ökosystem

Binden Sie wiederverwendbare Tools und externe Komponentenregister über das Komponentenzentrum ein (unterstützt durch MCP), darunter Google Stitch, Mobbin, Awwwards, Expo, shadcn/ui, Playwright, Magic UI, Remotion, Figma und Lucide Icons.

![LiorUI Komponenten- und Werkzeugkatalog](assets/readme/plugin.png)

*MCP-Werkzeuge, Designsysteme und Komponentenkataloge direkt anbinden.*

### 5. Versions-Zeitmaschine & sichere Snapshots

Jede KI-Iterationen erzeugt automatisch einen lokalen Git-Checkpoint. Nutzen Sie die Versions-Zeitmaschine, um Historien zu prüfen, Code-Diffs zu vergleichen und bei Bedarf sicher zurückzuspringen.

![LiorUI Versions-Zeitmaschine](assets/readme/version.png)

*Automatische Versionsprüfpunkte mit visueller Diff-Ansicht und schneller Wiederherstellung.*

### 6. Modell-Setup & Lokalisierungseinstellungen

#### Flexible LLM-Provider-Konfiguration
Unterstützt OpenAI, DeepSeek, lokales Ollama sowie jeden OpenAI-kompatiblen Gateway. Jeder Provider bietet konfigurierbare Base URL, API Key und Modellnamen mit Verbindungstest vor dem Speichern.

![LiorUI Modell-Provider-Einstellungen](assets/readme/llm.png)

*Eigene OpenAI-kompatible Endpunkte und lokales Ollama mit Verbindungstest einrichten.*

#### Mehrsprachige Benutzeroberfläche
Wechseln Sie die Benutzeroberfläche nahtlos zwischen Englisch, Deutsch, Chinesisch, Spanisch, Französisch und weiteren Sprachen.

![LiorUI Spracheinstellungen](assets/readme/language.png)

*Umfassende Lokalisierungs- und Spracheinstellungen.*

### 7. Ausgearbeitetes Prototyp-Beispiel

Ein durch Prompts generierter, interaktiver High-Fidelity-Prototyp mit responsivem Layout und sauberer Komponentenstruktur:

![LiorUI generierter Prototyp](assets/readme/project1.png)

*Interaktives Prototyp-Beispiel: Haustier-Gesundheits- und Vermittlungsplattform PawHeart.*

<details>
<summary><b>Vollständigen Seiten-Screenshot anzeigen</b></summary>

![LiorUI generierter Prototyp Ganzseite](assets/readme/project.png)

</details>

## Kernfähigkeiten

| Fähigkeit | Beschreibung |
| --- | --- |
| **Local-First-Workflow** | Speichert Projektdateien, SQLite-Daten, Verläufe, Previews und Snapshots lokal. Remote-Anfragen gehen ausschließlich an den konfigurierten Provider. |
| **Lokalisierung** | Bietet UI und Modellanweisungen in mehreren Sprachen; Dokumentation in 10 Sprachen verfügbar. |
| **Eigene Modelle & Provider** | Verbindet OpenAI, DeepSeek, Ollama oder beliebige OpenAI-kompatible Schnittstellen mit Base URL, API-Schlüssel und Modellname. |
| **Blueprint vor Code** | Klärt Kernfunktionen, Layout und Stil vor der Generierung und wartet auf Ihre Blueprint-Freigabe. |
| **Lokale Sandbox & Isolation** | Führt Projekte lokal aus und prüft Builds in isolierten temporären Git Worktrees, um den Hauptarbeitsbereich sauber zu halten. |
| **Automatische Reparatur** | Führt TypeScript-Diagnosen und Build-Checks durch und behebt erkannte Probleme in einer automatischen Reparaturschleife. |
| **Gezielte lokale Bearbeitung** | Ermöglicht das Anklicken von Elementen in der Vorschau, um Quellbereiche gezielt anzupassen, ohne die Seite neu zu schreiben. |
| **Mehrstufige Konversation** | Entwickelt Projekte durch fortlaufende Anweisungen, Nachfragen und gezielte Edits mit vollem Projektkontext weiter. |
| **Stilextraktion & Vorlagen** | Extrahiert Design-Tokens aus Screenshots oder Markennamen und speichert sie als wiederverwendbare Stilvorlagen. |
| **Komponentenbasierte Projekte** | Basiert auf modernen UI-Primitiven und ermöglicht die einfache Erweiterung über das Komponenten- und MCP-Zentrum. |
| **Live-Vorschau & Snapshots** | Bietet Vorschauen für Web, Desktop und App, Cover-Aufnahmen, Code-Inspektion, ZIP-Export und Snapshot-Rollbacks. |

## Arbeitsablauf

1. **Produkt beschreiben.** Web, Desktop oder App auswählen und das Vorhaben in natürlicher Sprache schildern.
2. **Absicht klären.** Optionale Fragen zu Layout, Farbpalette und Funktionsumfang beantworten.
3. **Blueprint freigeben.** Die generierte Designrichtung prüfen und freigeben.
4. **In lokaler Sandbox bauen.** LiorUI schreibt den Code, installiert Abhängigkeiten, startet die Vorschau und verifiziert das Projekt.
5. **Per Konversation verfeinern.** Seiten ergänzen, Interaktionen überarbeiten oder einzelne Komponenten anpassen.
6. **Stil wiederverwenden.** Design-Systeme als Vorlage speichern und für zukünftige Projekte nutzen.
7. **Prüfen und exportieren.** Vorschau und Quelltext prüfen, Snapshots verwalten oder das Projekt als ZIP exportieren.

## Aus dem Quellcode bauen

### Voraussetzungen

- Go `1.26+`
- Node.js `20+`
- pnpm `9+`
- Wails CLI `2.13+`
- Git `2.30+`

Wails CLI installieren und Umgebung prüfen:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails doctor
```

Repository klonen und Frontend-Abhängigkeiten installieren:

```bash
git clone https://github.com/blue-idea/lior-ui.git
cd lior-ui/frontend
pnpm install
cd ..
```

Desktop-Entwicklungsanwendung mit Live-Reload starten:

```bash
wails dev
```

Produktionspaket erstellen:

```bash
wails build
```

## Qualitätsprüfungen

Führen Sie die relevanten Tests für Ihren Änderungsbereich aus:

```bash
# Go-Backend-Tests
go test -v -race -cover ./...

# README- und Skript-Vertragstests
pnpm test:readme
pnpm test:scripts

# Frontend-Tests, Lint, Typcheck und Build
pnpm --prefix frontend test
pnpm --prefix frontend run lint
pnpm --prefix frontend exec tsc -p tsconfig.json --noEmit
pnpm --prefix frontend run build
```

## Dokumentationssprachen

Die Standarddokumentation ist in englischer Sprache verfügbar. Über die Sprachlinks kann gewechselt werden:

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

## Lizenz

Die aktuellen Lizenz- und Beitragsbedingungen finden Sie im Repository.
