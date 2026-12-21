package backend

import (
	_ "embed"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed template.html
var tpl string

type SnapshotService struct{}

// PickFolder 開啟系統的「選擇資料夾」對話框，回傳使用者選的路徑；使用者取消時會回傳空字串。
func (service *SnapshotService) PickFolder() (string, error) {

	return application.Get().Dialog.OpenFile().
		SetTitle("選擇要快照的資料夾").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

// PickOutput 開啟系統的「儲存檔案」對話框，讓使用者決定 HTML 的輸出位置；def 是預設檔名，只顯示 .html 檔案的篩選
func (service *SnapshotService) PickOutput(def string) (string, error) {

	return application.Get().Dialog.SaveFile().
		SetFilename(def).
		AddFilter("HTML", "*.html").
		PromptForSingleSelection()
}

// ResolveDir 將拖入的路徑轉成要掃描的資料夾：是資料夾就原樣回傳，是檔案就回傳它所在的資料夾
func (service *SnapshotService) ResolveDir(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return path, nil
	}
	return filepath.Dir(path), nil
}

// Generate 掃描 o.Root 底下的所有檔案與資料夾，把結果以 JSON 形式嵌入模板，輸出成單一 HTML 檔，並回傳統計資訊
func (service *SnapshotService) Generate(options Options) (Result, error) {

	root := filepath.Clean(options.Root)
	dirs := map[string]*Dir{}
	var res Result

	get := func(rel string) *Dir {

		dir, ok := dirs[rel]

		if !ok {
			dir = &Dir{P: rel, F: []File{}, D: []string{}}
			dirs[rel] = dir
		}

		return dir
	}

	// 先建立根目錄
	get("")

	// WalkDir 會遞迴走訪整棵目錄樹，每個項目都呼叫一次這個函式；它只讀目錄項目，比舊的 filepath.Walk 快
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {

		if err != nil {
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if path == root {
			return nil
		}

		if !options.IncludeHidden && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		// 轉成相對於 root 的路徑，並統一用 "/" 分隔（Windows 也一致）。
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)

		parent := ""
		if index := strings.LastIndex(rel, "/"); index >= 0 {
			parent = rel[:index]
		}

		if entry.IsDir() {
			get(rel)
			parentDir := get(parent)
			parentDir.D = append(parentDir.D, entry.Name())
			res.Dirs++
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return nil
		}

		pd := get(parent)
		pd.F = append(pd.F, File{entry.Name(), info.Size(), info.ModTime().Unix()})

		res.Files++
		res.Bytes += info.Size()

		return nil
	})

	if err != nil {
		return res, err
	}

	list := make([]*Dir, 0, len(dirs))
	for _, dir := range dirs {
		list = append(list, dir)
	}

	payload, _ := json.Marshal(map[string]any{
		"title":     options.Title,
		"root":      root,
		"generated": time.Now().Format("2006-01-02 15:04:05"),
		"dirs":      list,
	})

	safe := strings.ReplaceAll(string(payload), "</", `<\/`)
	html := strings.Replace(tpl, "/*__DATA__*/null", safe, 1)
	html = strings.ReplaceAll(html, "__TITLE__", escape(options.Title))

	if err := os.WriteFile(options.Output, []byte(html), 0o644); err != nil {
		return res, err
	}
	res.Path = options.Output

	return res, nil
}

// escape 將 HTML 特殊字元轉成實體，用於把標題安全地放進 HTML
func escape(str string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(str)
}
