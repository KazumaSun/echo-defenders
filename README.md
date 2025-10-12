# Echo Defenders 🎮

タワーディフェンスゲーム - Go + TypeScript + WebSocket

## 🏗️ アーキテクチャ

- **バックエンド**: Go (WebSocket + ゲームロジック)
- **フロントエンド**: TypeScript + Canvas (Vite)
- **通信**: WebSocket (リアルタイム)
- **開発環境**: Docker Compose (ホットリロード対応)

## 🚀 起動方法

```bash
# Docker環境でビルド・起動
docker-compose up --build

# ブラウザでアクセス
open http://localhost:3000
```

## 🎯 遊び方

1. キャンバスをクリックしてユニット（防衛タワー）を配置
2. 「敵を生成」ボタンで敵を出現させる
3. ユニットが自動で攻撃範囲内の敵を攻撃
4. スコアを稼ごう！

## 📁 プロジェクト構造

```
.
├── app/                    # Goバックエンド
│   ├── main.go            # WebSocketサーバー
│   ├── internal/game/     # ゲームロジック
│   │   ├── game.go       # ゲーム状態管理
│   │   ├── player.go     # プレイヤーユニット
│   │   └── enemy.go      # 敵
│   └── .air.toml         # ホットリロード設定
├── web/                   # TypeScriptフロントエンド
│   ├── index.html        # メインHTML
│   ├── game.ts           # ゲーム描画・通信
│   └── vite.config.ts    # Vite設定
└── docker-compose.yaml   # Docker設定
```

## 🔧 開発

### バックエンドのみ起動
```bash
cd app
go run main.go
```

### フロントエンドのみ起動
```bash
cd web
npm install
npm run dev
```

## 📝 技術スタック

- **Go 1.23**: バックエンドロジック
- **gorilla/websocket**: リアルタイム通信
- **TypeScript**: 型安全なフロントエンド
- **Vite**: 高速な開発サーバー
- **Canvas API**: ゲーム描画
- **Docker Compose**: コンテナオーケストレーション

## 🎨 今後の拡張予定

- [ ] 複数種類のユニット
- [ ] 敵のパス（経路）システム
- [ ] ユニットのアップグレード機能
- [ ] ウェーブシステム
- [ ] 効果音・BGM
- [ ] マルチプレイヤー対応
