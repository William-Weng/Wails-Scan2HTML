# Wails-Scan2HTML

# [Wails-Scan2HTML](https://v3.wails.io/features/drag-and-drop/files/)

![Go](https://img.shields.io/badge/Go-1.27.1-00ADD8?logo=go&logoColor=white)
![Node.js](https://img.shields.io/badge/Node.js-20.19.2-339933?logo=nodedotjs&logoColor=white)
![Wails](https://img.shields.io/badge/Wails-v3.1.0-DF0000?logo=wails&logoColor=white)
![LICENSE](https://img.shields.io/github/license/William-Weng/Wails-Device-Mockup?style=flat&label=LICENSE&color=yellow)
![Tag](https://img.shields.io/github/v/tag/William-Weng/Wails-Scan2HTML?style=flat&label=Tag)
![Stars](https://img.shields.io/github/stars/William-Weng/Wails-Scan2HTML?style=flat&label=Stars)

以 [Wails v3](https://v3.wails.io/) 製作的桌面小工具，類似 [Snap2HTML](https://www.rlvision.com/snap2html/)；選擇一個資料夾，掃描後產生**單一、自包含的 HTML 檔**，之後可在任何瀏覽器離線瀏覽整個目錄結構，不需要原本的磁碟或資料夾。

https://github.com/user-attachments/assets/fe55bc3a-a60e-4bb9-89a2-ea827c1c0819

<img height="602" alt="Example" src="https://github.com/user-attachments/assets/7d40fe83-6c5d-4d73-ac33-e23c64aef491" />

## 功能

- 選擇資料夾，或直接把資料夾（或檔案）拖放到視窗
- 輸出檔案預設放在根資料夾的「同一層」，例如 `/Users/me/Desktop/Project` 會輸出 `/Users/me/Desktop/Project.html`，也可手動指定
- 可選擇是否包含隱藏檔案
- 輸出的 HTML 為單一檔案，無外部相依，內容包含：
  - 左側樹狀目錄，右側檔案清單
  - 每個資料夾的遞迴總大小，以及狀態列合計
  - 點擊「名稱 / 大小 / 修改時間」表頭可排序（資料夾固定在檔案上方）
  - 搜尋，支援 `*` 與 `?` 萬用字元
  - 匯出 TXT、CSV、JSON
  - 大小以 KB / MB 顯示

## 環境需求

- Go 1.22 以上
- Node.js 18 以上
- Wails v3 CLI，詳見[官方安裝說明](https://v3.wails.io/getting-started/installation/)
- 目前在 macOS 上開發與測試

## 開發與建置

```bash
# 開發模式（熱重載）
wails3 dev

# 打包成可執行檔
wails3 build
```

前端相依套件若尚未安裝：

```bash
cd frontend
npm install
```

## 專案結構

```text
.
├── main.go                      # 應用程式進入點、視窗與拖放事件
├── backend/
│   ├── snapshot_service.go      # PickFolder / PickOutput / ResolveDir / Generate
│   ├── model.go                 # 資料結構
│   └── template.html            # 輸出 HTML 的模板（以 go:embed 嵌入）
├── frontend/
│   ├── src/                     # Svelte 前端
│   └── bindings/                # Wails 自動產生的繫結（請勿手動修改）
└── build/                       # 各平台打包設定
```

## 運作方式

1. 前端透過 Wails 繫結呼叫 `SnapshotService.Generate`。
2. Go 以 `filepath.WalkDir` 掃描目錄，收集資料夾、檔案名稱、大小與修改時間。
3. 掃描結果序列化為 JSON，寫入 `template.html` 的 `/*__DATA__*/` 位置，輸出成單一 HTML。
4. 資料夾大小、排序、搜尋與匯出都在輸出 HTML 內的 JavaScript 完成。

## 注意事項

- 輸出至同名檔案時會直接覆蓋，不會再次詢問。
- 未勾選「包含隱藏檔案」時，隱藏項目不會出現在快照中，資料夾大小也不會計入。
- 主要針對一般規模（約一萬個檔案以內）的資料夾設計，尚未做平行掃描等大型目錄優化。
- 修改 `backend/template.html` 後需要重新編譯才會生效。

## [建置指令整理](https://v3.wails.io/zh-tw/guides/build/building/)

| 目的 | 指令 |
| --- | --- |
| 建立新專案 | `wails3 init -n <專案名稱> -t <前端框架>` |
| 產生 bindings | `wails3 generate bindings` |
| 更新建置資源 | `wails3 update build-assets -config build/config.yml -dir build` |
| 更新 Windows 與 macOS 專用圖示檔案 | `wails3 generate icons -input build/appicon.png -windowsfilename build/windows/icon.ico -macfilename build/darwin/icons.icns` |
| 拉取（下載）用於跨平台交叉編譯的 Docker 映像檔 | `wails3 task setup:docker` |
| 打包 macOS arm64 | `wails3 package GOOS=darwin GOARCH=arm64` |
| 建置 Windows x64 | `wails3 build GOOS=windows GOARCH=amd64` |
| 打包 Linux arm64 | `wails3 build GOOS=linux GOARCH=arm64` |
