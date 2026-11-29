# LiorUI

> **コードがすべてを構築する。** LiorUI は、アイデア、参考デザイン、会話を動作するプロジェクトのプロトタイプへ変える、ローカルファーストのデスクトップワークスペースです。

[English](README.md) · [中文](README.zh-CN.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [العربية](README.ar.md) · [Bahasa Indonesia](README.id.md)

## インストール

### macOS — Homebrew（推奨）

LiorUI は Homebrew Cask として配布されています。ターミナルからインストールまたは更新できます。

```bash
brew update
brew install --cask blue-idea/tap/liorui
```

既存のインストールを更新する場合：

```bash
brew update
brew upgrade --cask liorui
```

アンインストール：

```bash
brew uninstall --cask liorui
```

Homebrew がまだない場合は、[Homebrew 公式インストールガイド](https://brew.sh/) に従ってから上記のコマンドを実行してください。

### macOS — リリースをダウンロード

最新の [`LiorUI.dmg`](https://github.com/blue-idea/lior-ui/releases) をダウンロードし、`LiorUI.app` を `/Applications` にドラッグして起動します。macOS が隔離属性によって初回起動をブロックする場合は、次を実行してください。

```bash
xattr -dr com.apple.quarantine /Applications/LiorUI.app
```

リポジトリのインストーラーも利用できます。

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/blue-idea/lior-ui/main/scripts/install-mac.sh)"
```

### その他のプラットフォームとソースビルド

利用可能なプラットフォーム向けリリースを使うか、[ソースからビルド](#ソースからビルド)の手順に従ってください。

## LiorUI の目的

LiorUI はソフトウェア作成の中でも、視覚的なフィードバックが重要な段階に向けて設計されています。アイデアを説明し、プロダクトの方向性を決め、動作するプロトタイプを生成し、コードとライブプレビューで改善できます。Google Stitch、Bolt.new、v0 と同じ高速プロトタイピングの領域にありながら、プロジェクトと開発フローをローカルに保ちます。

LiorUI は **Claude Code、Cursor、その他のコーディングエージェントの代替ではありません**。ローカルプロジェクト、ライブプレビュー、視覚的な意図から編集可能なコードまでの短い経路を提供する、補完的なプロトタイピングレイヤーです。

## スクリーンショットと機能ツアー

### 1. 初期ワークスペース
![プラットフォーム、スタイル、モデルを選択できる LiorUI ホーム](assets/readme/main.png)

*Web、Desktop、App のプロトタイプを一つのワークスペースから開始し、プロンプト入力やモデル選択を行えます。*

### 2. コード前の設計図とリアルタイムプレビュー
![LiorUI インタラクティブワークスペース](assets/readme/build.png)

*左側で要件確認と設計図の承認を行い、右側でリアルタイムの Web プレビューとコードを連動表示します。*

### 3. ローカル編集とインスペクターモード
![LiorUI ローカル編集とインスペクター](assets/readme/edit.png)

*要素のソースコード行範囲を特定し、AI を使ったピンポイントなスタイル微調整を行えます。*

### 4. デザインセンターとスタイルテンプレート
![LiorUI スタイルテンプレート](assets/readme/style.png)

*実績あるデザインシステムプリセット（Midnight Slate、Linear、Stripe、Supabase、Vercel など）を適用できます。*

![スタイルリファレンス抽出ツール](assets/readme/style2.png)

*ブランド名や参考スクリーンショットからデザイントークンとプロンプトを自動抽出します。*

### 5. コンポーネントカタログと MCP エコシステム
![LiorUI のコンポーネントとツールカタログ](assets/readme/plugin.png)

*再利用可能なツールやコンポーネントリソース（Figma、shadcn/ui、Google Stitch、Mobbin など）を接続します。*

### 6. バージョンタイムマシン
![LiorUI バージョンタイムマシン](assets/readme/version.png)

*自動 Git チェックポイントによる差分確認と安全な巻き戻しに対応します。*

### 7. モデル設定と環境設定
![LLM プロバイダー設定](assets/readme/llm.png)

*OpenAI、DeepSeek、ローカル Ollama、互換エンドポイントを設定し、接続テストを実施できます。*

![言語設定](assets/readme/language.png)

*インターフェース言語の切り替えとローカライズ設定。*

### 8. 生成されたプロトタイプの例
![LiorUI 生成プロトタイプ](assets/readme/project1.png)

*高精度なインタラクティブプロトタイプ例：PawHeart プラットフォーム。*

<details>
<summary><b>フルページスクリーンショットを表示</b></summary>

![生成プロトタイプ フルページ](assets/readme/project.png)

</details>

## 主な機能

| 機能 | 内容 |
| --- | --- |
| **ローカルファースト** | プロジェクトファイル、SQLite データ、会話履歴、プレビュー、バージョンスナップショットをローカルワークスペースに保持します。リモート通信は設定したプロバイダーだけに送られます。 |
| **ローカライズ** | 英語と簡体字中国語の UI、およびモデル応答の言語指示に対応します。ドキュメントは英語、中文、スペイン語、ポルトガル語、フランス語、日本語で利用できます。 |
| **カスタムモデルとプロバイダー** | OpenAI、DeepSeek、ローカル Ollama に加え、OpenAI-compatible エンドポイントを利用でき、Base URL、API key、モデル名を設定できます。 |
| **コード生成前のブループリント** | 機能、レイアウト、ビジュアル方向を整理し、ブループリントを承認してから実装を開始します。 |
| **ローカルサンドボックスと分離検証** | 生成したプロジェクトをローカルプレビューで実行し、一時的な detached Git Worktree で本番ビルドを検証します。 |
| **自動コード修復** | TypeScript 診断とビルドチェックを実行し、問題を修復ループへ戻してから結果を再検証します。 |
| **部分的な再描画とローカル編集** | ライブプレビューで要素を選び、コンポーネントとソース領域を特定し、ボックスモデルを確認して対象だけを変更できます。 |
| **複数ターンの会話** | 追加指示、確認回答、添付ファイル、後続の修正を通じてプロジェクトのコンテキストを維持します。 |
| **スタイルの抽出と定義** | ブランド名、参考デザイン、スクリーンショットから配色、タイポグラフィ、角丸、タグ、再利用可能なスタイルプロンプトを抽出できます。 |
| **コンポーネント中心の設計** | スターターテンプレートと再利用可能な UI プリミティブから始め、プレビューの背後にあるソースコンポーネントを確認できます。 |
| **ライブプレビューとスナップショット** | Web、Desktop、App のプレビュー、カバー画像、コード確認、ZIP エクスポート、過去バージョンの確認に対応します。 |

## ワークフロー

1. **プロダクトを説明する。** Web、Desktop、App を選び、自然言語でプロトタイプを説明します。
2. **意図を整理する。** 機能、レイアウト、色、雰囲気について任意の質問に答えます。
3. **ブループリントを承認する。** 実装前に生成されたデザイン方針を確認します。
4. **ローカルサンドボックスで構築する。** LiorUI がプロジェクトを書き込み、不足する依存関係を追加し、プレビューを起動してコードを検証します。
5. **会話で改善する。** ページ、インタラクション、ビジュアル方針、選択したコンポーネントを変更します。
6. **スタイルを抽出して再利用する。** デザイン言語をプリセットとして保存し、次のプロトタイプに適用します。
7. **確認してエクスポートする。** プレビューとソースを確認し、カバーを保存、スナップショットへ戻す、またはプロジェクトをエクスポートします。

## モデル設定

**Settings → Models** からプロバイダーを設定します。

- **OpenAI** と **DeepSeek**：ホスト型モデル。
- **Ollama (Local)**：API key 不要のローカルモデルエンドポイント。
- **Custom (OpenAI-compatible)**：自前のゲートウェイや互換プロキシ。
- プロバイダーごとの **Base URL**、**API key**、**model name**。保存前に接続テストもできます。

LiorUI はモデルキーを同梱していません。自分の認証情報を使用し、選択したホスト型プロバイダーのプライバシーポリシーを確認してください。

## ソースからビルド

必要な環境：Go `1.26+`、Node.js `20+`、pnpm `9+`、Wails CLI `2.13+`、Git `2.30+`。

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails doctor
git clone https://github.com/blue-idea/lior-ui.git
cd lior-ui/frontend
pnpm install
cd ..
wails dev
```

プロダクションパッケージを作成する場合：

```bash
wails build
```

## 品質チェック

```bash
go test -v -race -cover ./...
pnpm test:readme
pnpm test:scripts
pnpm --prefix frontend test
pnpm --prefix frontend run lint
pnpm --prefix frontend exec tsc -p tsconfig.json --noEmit
pnpm --prefix frontend run build
```

UI を変更した場合は Playwright のフローでも確認し、スクリーンショットを証跡として保存してください。

## ドキュメントの言語

デフォルトは英語です。各 README の上部にあるリンクから切り替えられます。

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

## ライセンス

現在のライセンスとコントリビューション条件はリポジトリを確認してください。
