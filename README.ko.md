# LiorUI

> **코드가 모든 것을 구축합니다.** LiorUI는 아이디어, 참고 디자인 및 다회차 대화를 실행 가능한 프로젝트 프로토타입으로 신속하게 변환하는 로컬 우선 데스크톱 작업 공간입니다.

[English](README.md) · [中文](README.zh-CN.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [العربية](README.ar.md) · [Bahasa Indonesia](README.id.md)

## 설치

### macOS — Homebrew (권장)

LiorUI는 Homebrew Cask로 배포됩니다. 터미널에서 다음 명령어를 실행하여 설치하거나 업데이트하세요:

```bash
brew update
brew install --cask blue-idea/tap/liorui
```

기존 설치 버전 업데이트:

```bash
brew update
brew upgrade --cask liorui
```

제거:

```bash
brew uninstall --cask liorui
```

아직 Homebrew가 설치되지 않았다면 [Homebrew 공식 설치 가이드](https://brew.sh/)를 참조하여 먼저 설치한 후 위 명령을 실행하세요.

### macOS — 릴리스 다운로드

최신 [`LiorUI.dmg`](https://github.com/blue-idea/lior-ui/releases)를 다운로드하여 `LiorUI.app`을 `/Applications` 폴더로 드래그하세요. macOS 보안 격리로 인해 첫 실행이 차단되는 경우 다음을 실행합니다:

```bash
xattr -dr com.apple.quarantine /Applications/LiorUI.app
```

또는 저장소에서 제공하는 원클릭 설치 스크립트를 사용할 수 있습니다:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/blue-idea/lior-ui/main/scripts/install-mac.sh)"
```

### 기타 플랫폼 및 소스 빌드

해당 플랫폼용 릴리스 패키지가 있다면 이를 사용하고, 그렇지 않다면 [소스에서 빌드](#소스에서-빌드) 안내에 따라 직접 컴파일할 수 있습니다.

## LiorUI를 선택하는 이유

LiorUI는 소프트웨어 제작 과정 중 가장 빠른 시각적 피드백이 요구되는 단계를 위해 설계되었습니다. 아이디어를 자연어로 설명하고, 제품 방향성을 확립하며, 작동 가능한 프로토타입을 생성한 후 코드와 실시간 미리보기를 통해 점진적으로 다듬어갈 수 있습니다. Google Stitch, Bolt.new, v0와 같은 방향을 지향하면서도 프로젝트 작업 공간과 데이터는 로컬 환경에 온전히 유지됩니다.

LiorUI는 **Claude Code, Cursor 또는 기타 코딩 에이전트를 대체하는 것이 아닙니다**. 로컬 프로젝트, 실시간 렌더링, 시각적 의도에서 편집 가능한 코드로 이어지는 가장 빠른 경로를 제공하는 상호보완적 프로토타이핑 레이어입니다.

![LiorUI 홈 화면: 플랫폼 선택, 스타일 프리셋 및 모델 선택](assets/readme/main.png)

*프롬프트 입력, 스타일 프리셋, 모델 선택을 지원하는 집중된 단일 작업 공간에서 Web, Desktop, App 프로토타입 생성을 시작하세요.*

## 스크린샷 및 기능 둘러보기

### 1. 설계도 우선 및 실시간 대화형 미리보기 (Blueprint before Code)

코드를 작성하기 전, LiorUI는 구조화된 질문을 통해 핵심 기능, 레이아웃, 시각적 분위기를 명확히 정리하고 종합 설계도(Blueprint)를 생성합니다. 설계도를 승인하면 AI가 로컬 샌드박스에서 구현을 시작하며, 실시간 Web 렌더링과 코드를 나란히 확인할 수 있습니다.

![LiorUI 대화형 작업 공간](assets/readme/build.png)

*좌측에서는 다회차 요구사항 구체화 및 설계도 승인을 진행하고, 우측에서는 실시간 Web 미리보기와 소스 코드를 즉시 검토할 수 있습니다.*

### 2. 로컬 요소 선택 편집 및 정밀 튜닝 (Local Edit Mode)

작은 수정을 위해 전체 페이지를 다시 생성할 필요가 없습니다. 실시간 미리보기에서 **Local Edit** 모드를 켜고 임의의 요소를 클릭하면 인스펙터가 활성화됩니다. 시스템이 컴포넌트 파일 경로와 해당 코드 행(예: `src/app/page.tsx Lines 86-121`)을 즉시 찾아내어 간편 스타일 조정 및 타깃 AI 편집 명령을 지원합니다.

![LiorUI 로컬 편집 및 인스펙터](assets/readme/edit.png)

*요소 소스 코드 행 범위를 정밀 타깃팅하여 색상, 여백, 텍스트를 빠르게 변경하거나 자연어로 부분 수정을 요청할 수 있습니다.*

### 3. 디자인 스타일 센터 및 스타일 추출 (Design & Style Center)

#### 다양한 산업 표준 디자인 시스템 템플릿
Midnight Slate, Linear, Stripe, Supabase, Vercel, Airbnb, Notion 등 검증된 디자인 시스템 프리셋이 기본 제공되며, Web, Mobile App, Desktop 카테고리별로 원클릭 적용이 가능합니다.

![LiorUI 디자인 스타일 템플릿](assets/readme/style.png)

*정교하게 설계된 멀티 플랫폼 디자인 시스템 프리셋을 둘러보고 바로 적용하세요.*

#### 스타일 레퍼런스 추출기 (Reference Extractor)
대표 브랜드 키워드(예: Linear, Stripe, Apple, Raycast)를 입력하거나 참고 스크린샷을 업로드하면 컬러 팔레트, 타이포그래피, 모서리 곡률(Radius) 및 재사용 가능한 스타일 프롬프트를 자동으로 추출합니다.

![LiorUI 스타일 레퍼런스 추출기](assets/readme/style2.png)

*브랜드 키워드 또는 이미지로부터 디자인 토큰과 스타일 프롬프트를 자동 추출합니다.*

### 4. 컴포넌트 카탈로그 및 MCP 에코시스템

컴포넌트 센터를 통해 Google Stitch, Mobbin, Awwwards, Expo, shadcn/ui, Playwright, Magic UI, Remotion, Figma, Lucide Icons 등 다양한 재사용 도구와 외부 에코시스템(MCP 프로토콜 지원)을 연결할 수 있습니다.

![LiorUI 컴포넌트 및 도구 카탈로그](assets/readme/plugin.png)

*컴포넌트 센터에서 재사용 도구, MCP 서비스, 외부 컴포넌트 리소스를 직접 연결하세요.*

### 5. 버전 타임머신 및 안전한 스냅샷 (Version Time Machine)

AI가 수행하는 모든 수정과 반복 작업은 로컬 Git 커밋 스냅샷으로 자동 기록됩니다. 타임머신 패널에서 히스토리 체크포인트를 확인하고, 파일 차이점(Diff)을 시각적으로 비교하며, 언제든지 안전하게 이전 시점으로 롤백할 수 있습니다.

![LiorUI 버전 타임머신](assets/readme/version.png)

*자동 버전 체크포인트와 시각적 코드 Diff 비교로 안전하게 이전 상태로 되돌릴 수 있습니다.*

### 6. 모델 설정 및 다국어 환경 설정 (Models & Preferences)

#### 유연한 LLM 공급자 구성
OpenAI, DeepSeek, 로컬 Ollama 및 모든 OpenAI 호환 게이트웨이 엔드포인트를 지원합니다. 각 공급자별로 Base URL, API Key, Model Name을 개별 설정하고 저장 전 연결 테스트를 수행할 수 있습니다.

![LiorUI 모델 공급자 설정](assets/readme/llm.png)

*클라우드 및 로컬 대규모 언어 모델 공급자를 유연하게 설정하고 원클릭 연결 테스트를 지원합니다.*

#### 인터페이스 다국어 지원
한국어, 영어, 중국어, 스페인어, 프랑스어 등 다양한 인터페이스 언어를 원클릭으로 전환할 수 있습니다.

![LiorUI 언어 환경 설정](assets/readme/language.png)

*사용자 인터페이스 언어를 손쉽게 전환할 수 있습니다.*

### 7. 생성된 프로토타입 예시 (Prototype Showcase)

실제 프롬프트로부터 생성된 반응형 레이아웃과 카드 스트림을 갖춘 완성도 높은 인터랙티브 프로토타입 결과물입니다:

![LiorUI 생성된 프로토타입](assets/readme/project1.png)

*고품질 프로토타입 예시: PawHeart 반려동물 케어 플랫폼.*

<details>
<summary><b>전체 페이지 스크린샷 펼쳐보기</b></summary>

![LiorUI 생성된 프로토타입 전체 페이지](assets/readme/project.png)

</details>

## 핵심 기능

| 기능 | 설명 |
| --- | --- |
| **로컬 우선 워크플로** | 프로젝트 파일, SQLite 데이터, 대화 히스토리, 미리보기 및 스냅샷이 로컬에 저장됩니다. 원격 모델 요청은 사용자가 설정한 공급자로만 전송됩니다. |
| **현지화** | 영어, 한국어, 중국어 등 다국어 인터페이스를 지원하며, 10개 언어 문서가 제공됩니다. |
| **사용자 정의 모델 & 공급자** | OpenAI, DeepSeek, 로컬 Ollama 및 모든 OpenAI 호환 엔드포인트를 자유롭게 구성할 수 있습니다. |
| **선 설계도, 후 코드** | 코드 작성 전 기능과 레이아웃, 시각적 톤을 명확히 하고 설계도 승인을 거친 뒤 구현을 시작합니다. |
| **로컬 샌드박스 및 격리** | 로컬 샌드박스에서 프로토타입을 실행하며, 임시 detached Git Worktree에서 빌드를 검증하여 메인 작업 트리를 오염시키지 않습니다. |
| **자동 코드 복구** | TypeScript 진단 및 빌드 검사를 실행하고 감지된 문제를 자가 복구 루프로 전달하여 빌드를 완성합니다. |
| **부분 요소 재렌더링 및 편집** | 미리보기에서 요소를 클릭하여 해당 컴포넌트의 소스 코드를 찾고, 전체를 다시 쓰지 않고 해당 영역만 부분 수정합니다. |
| **다회차 대화형 수정** | 점진적인 프롬프트, 요구사항 구체화, 첨부파일을 통해 프로젝트 맥락을 유지하면서 개발을 이어갑니다. |
| **스타일 추출 및 템플릿화** | 브랜드명이나 스크린샷에서 색상, 타이포그래피, 모서리 곡률을 추출하여 재사용 가능한 스타일 템플릿으로 저장합니다. |
| **컴포넌트 중심 프로젝트** | 모던 UI 프리미티브를 바탕으로 컴포넌트 센터와 MCP 도구를 통해 손쉽게 확장할 수 있습니다. |
| **실시간 미리보기 및 스냅샷** | Web, Desktop, App 미리보기를 제공하며 커버 캡처, 코드 확인, ZIP 내보내기, 스냅샷 롤백을 지원합니다. |

## 작업 워크플로

1. **제품 설명.** Web, Desktop, App 중 선택하고 자연어로 아이디어를 설명합니다.
2. **의도 구체화.** 레이아웃, 색상, 핵심 기능에 관한 질문에 답변합니다.
3. **설계도 승인.** 생성된 디자인 방향을 검토하고 승인합니다.
4. **로컬 샌드박스 빌드.** LiorUI가 코드를 작성하고 필요한 패키지를 설치하며 미리보기를 실행합니다.
5. **대화로 점진적 개선.** 페이지 추가, 상호작용 수정, 특정 컴포넌트 정밀 수정을 진행합니다.
6. **스타일 재사용.** 완성된 디자인 언어를 프리셋으로 저장하여 다음 프로젝트에 활용합니다.
7. **검토 및 내보내기.** 소스 코드를 확인하고 스냅샷을 관리하거나 독립 실행형 ZIP으로 내보냅니다.

## 소스에서 빌드

### 필수 요구사항

- Go `1.26+`
- Node.js `20+`
- pnpm `9+`
- Wails CLI `2.13+`
- Git `2.30+`

Wails CLI 설치 및 도구 환경 점검:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails doctor
```

저장소 복제 및 프론트엔드 의존성 설치:

```bash
git clone https://github.com/blue-idea/lior-ui.git
cd lior-ui/frontend
pnpm install
cd ..
```

실시간 핫 리로드를 지원하는 데스크톱 개발 앱 실행:

```bash
wails dev
```

프로덕션 패키지 빌드:

```bash
wails build
```

## 품질 검사

변경 범위에 맞는 검사를 실행하세요:

```bash
# Go 백엔드 테스트
go test -v -race -cover ./...

# README 및 스크립트 계약 테스트
pnpm test:readme
pnpm test:scripts

# 프론트엔드 테스트, Lint, 타입 검사 및 빌드
pnpm --prefix frontend test
pnpm --prefix frontend run lint
pnpm --prefix frontend exec tsc -p tsconfig.json --noEmit
pnpm --prefix frontend run build
```

## 문서 언어

기본 문서는 영어로 제공됩니다. 상단 링크를 클릭하여 언어를 전환할 수 있습니다:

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

## 라이선스

최신 라이선스 및 기여 조건은 저장소의 최신 정보를 참조하세요.
