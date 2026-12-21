<script lang="ts">
    import { onMount } from "svelte";
    import { Events } from "@wailsio/runtime";

    // Wails 自動產生的後端繫結，每個函式都回傳 Promise。
    // 路徑中的 scan2html/backend 依 go.mod 的模組名稱與套件名稱而定。
    import {
        PickFolder, // 開啟「選擇資料夾」對話框
        PickOutput, // 開啟「儲存檔案」對話框
        Generate, // 掃描並產生 HTML
        ResolveDir, // 將拖入的路徑轉成資料夾（檔案則取其所在資料夾）
    } from "../bindings/scan2html/backend/snapshotservice";

    // ---- 狀態（Svelte 5 runes）----
    let root = $state(""); // 要掃描的根資料夾
    let title = $state("My Snapshot"); // 輸出 HTML 的標題
    let out = $state(""); // 輸出檔案的完整路徑
    let includeHidden = $state(false); // 是否包含隱藏檔案
    let busy = $state(false); // 是否正在掃描中
    let log = $state(""); // 顯示在畫面下方的訊息（進度、結果、錯誤）

    // 衍生狀態：根資料夾與輸出路徑都有填，且沒有在處理中，按鈕才可按
    let canRun = $derived(root !== "" && out !== "" && !busy);

    // 呼叫後端掃描並產生 HTML，過程中鎖住按鈕避免重複執行
    async function run() {
        busy = true;
        log = "掃描中…";
        try {
            const r = await Generate({
                root,
                title,
                includeHidden,
                output: out, // 欄位名稱需與 Go 端 Options 的 json tag 一致
            });
            log = `完成：${r.dirs} 個資料夾、${r.files} 個檔案、${(r.bytes / 1048576).toFixed(1)} MB\n${r.path}`;
        } catch (e) {
            // Go 端回傳的 error 會變成 Promise 的 rejection
            log = "錯誤：" + e;
        } finally {
            busy = false; // 不論成功或失敗都要解除鎖定
        }
    }

    // 點「選擇…」：用對話框挑資料夾；使用者取消時 p 為空，不處理
    async function pickRoot() {
        const p = await PickFolder();
        if (p) await setRoot(p);
    }

    // 取得路徑的上一層，同時支援 "/" 與 "\"
    function parentDir(p: string) {
        const trimmed = p.replace(/[\\/]+$/, "");
        const i = Math.max(trimmed.lastIndexOf("/"), trimmed.lastIndexOf("\\"));
        return i > 0 ? trimmed.slice(0, i) : trimmed;
    }

    // 使用者手動選過輸出位置後，就不再自動覆蓋
    // （一般變數即可，畫面不需要根據它重新渲染）
    let outManual = false;

    // 設定根資料夾，並連動更新標題與輸出路徑
    async function setRoot(p: string) {
        root = p;
        // 標題預設為資料夾名稱，取不到時退回 "snapshot"
        title = p.split(/[\\/]/).filter(Boolean).pop() || "snapshot";
        if (!outManual) {
            // 輸出放在根資料夾「旁邊」（同一層），不放在裡面
            const sep = p.includes("\\") ? "\\" : "/";
            out = parentDir(p) + sep + title + ".html";
        }
    }

    // 點輸出欄位的「選擇…」：用對話框決定儲存位置，之後不再自動帶入
    async function pickOut() {
        const p = await PickOutput((title || "snapshot") + ".html");
        if (p) {
            out = p;
            outManual = true;
        }
    }

    // 元件掛載時註冊拖放事件監聽，卸載時取消，避免重複監聽
    onMount(() => {
        // "files-dropped" 是 Go 端轉發的自訂事件
        const off = Events.On("files-dropped", async (event) => {
            // 不同版本的 data 可能是物件或單元素陣列，兩種都處理
            const data = Array.isArray(event.data) ? event.data[0] : event.data;
            const first = data?.files?.[0]; // 只取第一個拖入的項目
            if (!first) return;
            try {
                // 若拖入的是檔案，ResolveDir 會回傳它所在的資料夾
                await setRoot(await ResolveDir(first));
            } catch (e) {
                log = "錯誤：" + e;
            }
        });
        // onMount 回傳的函式會在元件銷毀時執行，用來取消監聽
        return () => off?.();
    });
</script>

<main>
    <label>
        根資料夾（可拖曳資料夾到這裡）
        <div class="row drop" data-file-drop-target>
            <input
                type="text"
                value={root}
                readonly
                placeholder="拖曳資料夾到這裡"
            />
            <button onclick={pickRoot}>選擇…</button>
        </div>
    </label>

    <label>
        頁面標題
        <input type="text" bind:value={title} />
    </label>

    <label>
        輸出檔案
        <div class="row">
            <input type="text" value={out} readonly />
            <button onclick={pickOut}>選擇…</button>
        </div>
    </label>

    <label class="check">
        <input type="checkbox" bind:checked={includeHidden} />
        包含隱藏檔案
    </label>

    <button class="primary" onclick={run} disabled={!canRun}>
        {busy ? "處理中…" : "產生 HTML"}
    </button>

    {#if log}
        <pre>{log}</pre>
    {/if}
</main>

<style>
    :global(:root) {
        color-scheme: dark;
        --bg: #2e2e2e;
        --panel: #3a3a3a;
        --border: #4a4a4a;
        --text: #e8e8e8;
        --muted: #a0a0a0;
        --accent: #3b82f6;
        --accent-hover: #2563eb;
    }
    :global(body) {
        font: 14px system-ui;
        margin: 0;
        background: var(--bg);
        color: var(--text);
    }
    main {
        display: grid;
        gap: 12px;
        padding: 20px;
    }
    label {
        display: grid;
        gap: 4px;
    }
    label.check {
        display: flex;
        gap: 6px;
        align-items: center;
    }
    .row {
        display: flex;
        gap: 8px;
    }
    .row input {
        flex: 1;
    }
    input[type="text"] {
        background: var(--panel);
        color: var(--text);
        border: 1px solid var(--border);
        border-radius: 6px;
        padding: 6px 8px;
    }
    input[type="text"]:focus {
        outline: none;
        border-color: var(--accent);
    }
    input[type="checkbox"] {
        accent-color: var(--accent);
    }
    button {
        background: var(--panel);
        color: var(--text);
        border: 1px solid var(--border);
        border-radius: 6px;
        padding: 6px 14px;
        cursor: pointer;
    }
    button:hover:not(:disabled) {
        border-color: var(--accent);
    }
    button.primary {
        background: var(--accent);
        border-color: var(--accent);
        color: #fff;
    }
    button.primary:hover:not(:disabled) {
        background: var(--accent-hover);
    }
    button:disabled {
        opacity: 0.4;
        cursor: not-allowed;
    }
    pre {
        white-space: pre-wrap;
        color: var(--muted);
        margin: 0;
    }
    /* 拖曳經過時，Wails 會自動加上 file-drop-target-active 這個 class */
    .drop {
        padding: 6px;
        border: 2px dashed transparent;
        border-radius: 8px;
        transition:
            border-color 0.15s,
            background 0.15s;
    }
    .drop:global(.file-drop-target-active) {
        border-color: var(--accent);
        background: rgba(59, 130, 246, 0.12);
    }
</style>
