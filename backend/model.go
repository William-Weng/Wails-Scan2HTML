package backend

// File 代表快照中的單一檔案。
// 欄位名稱刻意縮短成單一字母，讓嵌入 HTML 的 JSON 體積更小，
// 檔案很多時能明顯減少輸出大小。
type File struct {
	N string `json:"n"` // 檔名（不含路徑）
	S int64  `json:"s"` // 檔案大小，單位為位元組
	M int64  `json:"m"` // 修改時間，Unix 時間戳（秒）
}

// Dir 代表快照中的單一資料夾。
// 每個資料夾只記錄「直屬」的檔案與子資料夾名稱，
// 完整的樹狀結構由前端依路徑組合而成。
type Dir struct {
	P string   `json:"p"` // 相對於根目錄的路徑，用 "/" 分隔；根目錄為空字串 ""
	F []File   `json:"f"` // 此資料夾直屬的檔案
	D []string `json:"d"` // 此資料夾直屬的子資料夾名稱（只有名稱，沒有路徑）
}

// Options 是前端呼叫 Generate 時傳入的設定。
// JSON tag 必須和前端傳入的欄位名稱完全一致。
type Options struct {
	Root          string `json:"root"`          // 要掃描的根資料夾路徑
	Title         string `json:"title"`         // 輸出 HTML 的標題
	IncludeHidden bool   `json:"includeHidden"` // 是否包含以 "." 開頭的隱藏檔案與資料夾
	Output        string `json:"output"`        // 輸出 HTML 檔的完整路徑
}

// Result 是 Generate 完成後回傳給前端的統計資訊。
type Result struct {
	Dirs  int    `json:"dirs"`  // 掃描到的資料夾數量（不含根目錄）
	Files int    `json:"files"` // 掃描到的檔案數量
	Bytes int64  `json:"bytes"` // 所有檔案的總大小，單位為位元組
	Path  string `json:"path"`  // 實際寫出的 HTML 檔路徑
}
