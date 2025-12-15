# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## プロジェクト概要

データベース正規化の学習用リポジトリ + Go/Fiber/Ent による CRUD アプリケーション。

## 技術スタック

- **DB**: PostgreSQL 15
- **バックエンド**: Go + Fiber + Ent ORM
- **フロントエンド**: htmx + HTML テンプレート

## 開発環境

### 全サービス起動
```bash
docker compose up -d     # DB + Adminer + App
docker compose down      # 停止
```

### ローカル開発（推奨）
```bash
docker compose up -d db  # DBのみ起動
cd app && go run main.go # アプリをローカルで起動
```

### アクセス先
- アプリ: http://localhost:3000
- Adminer: http://localhost:8080（認証: test/test/test）

### PostgreSQL直接接続
```bash
docker exec -it ps psql -U test -d test
```

## ディレクトリ構成

```
├── app/                    # Go アプリケーション
│   ├── ent/schema/         # Ent スキーマ定義
│   ├── handlers/           # Fiber ハンドラー
│   └── handlers/templates/ # HTML テンプレート
├── 01seikikei/             # 第1正規形（学習用）
├── 02seikikei/             # 第2正規形（学習用）
├── 03seikikei/             # 第3正規形（学習用）
└── 04.sql                  # 最終形SQL（外部キー制約付き）
```

## Ent スキーマ再生成

```bash
cd app && go generate ./ent
```

## データモデル

```
Company (1) ←→ (N) Employee
Department (1) ←→ (N) Employee
```

- 社員登録には会社が必須
- 部門は任意
- 会社/部門に紐づく社員がいる場合は削除不可
