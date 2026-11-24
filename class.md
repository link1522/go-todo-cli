# Go Todo 專案實作課程｜教學規則與續課紀錄

> 最後整理：2026-11-24  
> **目前進度：第 5 堂「CLI Application」進行中；Task 01–31 與 Task 32.1（32.1.1–32.1.3）已完成。**  
> **下次起點：第 5 堂 — Task 33.1「CLI Flags 與 FlagSet」，先回答三個尚未回答的架構思考題，再逐步實作。**

本文件是跨對話續課的**唯一有效進度索引**。請以「下次上課」段落為最新指引；下方「已完成任務」是學習履歷，不是待辦清單。除非當次程式碼出現新的問題，**不得要求重新完成 Task 01–31 或 Task 32.1**。

---

## 一、課程目標與使用方式

使用者以自己的 `todo-cli` 專案學習 Go：從 CLI、測試、Service 與 Repository，循序演進至 SQLite、REST API、Concurrency 和工程化的小型 Go Backend。目標不只是學語法，而是理解實際專案中**資料流、設計取捨、錯誤契約、測試與 Go 慣例**。

每次開課：

1. 先閱讀本文件的「下次上課」及「專案現況」，再檢查**本次提供的最新原始碼**，不得依過時 ZIP 猜測現況。
2. 若單獨上傳的程式檔比 ZIP 新，以**最新提交的檔案**為準；也可使用已整理的整合版 ZIP 作為基準，但仍須核對新檔案。
3. 每次只教一個合理大小的階段，按照「**問題 → 原因 → Go 概念 → 設計討論 → 學員實作 → Code Review → 驗收**」推進。
4. 先說明為什麼需要修改，再給任務、提示、函式簽章或部分 Skeleton；**不要直接交付整個任務的完整答案**。
5. 每階段完成後簡述學到了什麼、專案變化與下一步。已回答的思考題不要重問。

## 二、下次上課：Task 33.1 — CLI Flags 與 FlagSet（唯一有效的續課入口）

### 背景與目標

目前 `list`、`add`、`done`、`delete`、`search`、`--help` 均已完成。`runApp()` 已透過 `runAppWithPath()` 注入 JSON 檔案路徑，但對 CLI 使用者而言仍固定使用 `todos.json`。下一步以 Go 標準函式庫 `flag`／`flag.FlagSet` 支援指定資料檔案，讓使用者能分開管理工作與私人待辦事項。

**目標命令示例（參數順序等細節尚待討論）**：

```bash
todo --file work.json list
todo --file personal.json add "Buy milk"
todo --file work.json done 1
todo list
```

未指定 `--file` 時，保留原有預設路徑 `todos.json`。本次不實作 `--verbose`、`--format`，它們只用於架構思考。學習重點：Positional Arguments、CLI Flags、`flag.FlagSet`、Global Options／Command Options、Configuration 與 Command 的職責分離。

### 當前架構與需要討論的取捨

```text
main()
  -> runApp(args, stdout, stderr)
  -> runAppWithPath(args, stdout, stderr, "todos.json")
       -> parseCommand(args)
       -> 若為 --help：printHelp(stdout)，return 0
       -> storage.NewJSONRepository(path)
       -> todo.NewServiceWithRepository(repo)
       -> runCLI(command, service, stdout)
```

`runApp()` 目前是提供預設路徑的 Wrapper；`runAppWithPath()` 是正式與整合測試共用的執行流程。`--help` 已在命令解析後、Repository 初始化前 Early Return。新增旗標不應破壞既有命令、輸出注入、錯誤契約及 Help 不依賴資料載入的設計。

三種待討論方案：

- **方案 A：擴充 `CLICommand`**，加入 `FilePath string`，由 `parseCommand()` 同時解析 Command 與 Global Flags。
- **方案 B：獨立 `AppOptions`**，例如 `type AppOptions struct { FilePath string }`，另設 Global Flags 解析函式，保留既有 `CLICommand`。
- **方案 C：直接由 `runApp()` 處理**，不新增 Struct，解析 `--file` 後將剩餘參數及路徑傳給 `runAppWithPath()`。

### 下次開場的三個思考題（均尚未回答）

1. **Struct 的職責**：`FilePath` 屬於 Todo Command 的資訊，還是 Application 的執行設定？是否適合放入 `CLICommand`？
2. **架構選擇**：選擇方案 A、B 或 C，說明理由；考量現在只有一個 Global Flag，以及未來可能支援 `todo --file work.json --verbose list`、`todo --file work.json --format json list` 的設計取捨。不需提前實作未來旗標。
3. **參數順序**：比較 `todo --file work.json list` 與 `todo list --file work.json`。選擇 A（只支援第一種）、B（只支援第二種）或 C（兩種都支援），說明理由及對未來 Command 專屬 Flags 的影響。

先收集學員的答案，再評估其取捨。**架構方案與旗標順序均尚未定案，現在不修改程式碼，不提前揭露完整答案。**

### 思考題之後的預定任務與驗收方向

1. 介紹 Go `flag.FlagSet` 的獨立解析狀態、旗標與位置參數的解析行為、剩餘參數、錯誤處理及輸出控制；先與學員選擇的架構連結，再明確定義 CLI Contract。
2. 以小階段讓學員實作 `--file`，保留預設 `todos.json`，不破壞既有命令。未知旗標、缺少值、空值、參數順序及 `--help` 與 Global Flags 的互動須先討論規格，不能擅自擴充。注意標準 `flag` 的 Help 行為與既有 `--help` 契約可能需要協調。
3. 新增解析與整合測試，驗證預設及自訂資料路徑、錯誤輸出與 Exit Code、不同資料檔案相互隔離；使用 `t.TempDir()` 避免操作真實 `todos.json`。維持 Help 在資料損壞時仍成功的回歸測試。
4. 不順手重構 `runInteractive()`，不引入 Cobra 等 Framework。依「討論 → 學員實作 → Code Review → 驗收」推進；完成 CLI 階段後再進入第 6 堂「擴充 Todo Domain」。

**提交方式**：下次先回答上述三題；討論完成後才進入程式實作，並提交當時最新的 `main.go`、`main_test.go`。不重做 Task 32.1。

---

## 三、目前專案現況（Task 32.1 結案）

### 檔案與模組

- Module：`todo-cli`。原專案 `go.mod` 宣告 `go 1.25.5`；先前測試環境為 Go 1.23.2，僅在**暫存副本**調整版本以執行驗證，未修改原始 `go.mod`。
- `main.go`、`main_test.go`：CLI 命令解析、輸出、路徑注入及整合測試。**2026-11-24 最新獨立提交版本優先於 11/20 原始 ZIP。** 最後上傳的 `main_test.go` 已補齊 Help 測試；最後上傳的 `main.go` 仍是換行修正前版本，學員之後以「OK」確認結案，本機修正版未再上傳。下次以最新實際檔案為準，不把舊檔當作本機最新狀態。
- `todo/todo.go`、`todo/todo_test.go`：Todo Domain、資料操作、自訂錯誤。
- `todo/service.go`、`todo/service_test.go`：Service、Repository 注入、狀態一致性。
- `todo/repository.go`、`todo/stats.go`、`todo/stats_test.go`：介面與統計服務。
- `storage/JSONRepository.go`、對應測試及 `storage.go`：JSON 持久化。

### CLI 實作狀態

| 命令 | CLI 子命令狀態 | 備註 |
| --- | --- | --- |
| `list` | 已完成 | `printTodos(io.Writer, ...)` 輸出 |
| `add "Title"` | 已完成 | `Service.AddAndSave()` |
| `done 1` | 已完成 | `Service.CompleteAndSave()` |
| `delete 1` | 已完成 | `Service.DeleteAndSave()` |
| `search "Go"` | **已完成** | Task 31.1–31.3：解析、`Service.Search()`、`printTodos()`、JSON 整合測試 |
| `--help` | **已完成** | Task 32.1：解析、Early Return、完整輸出及回歸測試；本機換行修正已依學員確認結案 |
| `--file` | 尚未實作 | Task 33.1：架構思考題尚未回答 |

核心型別與函式（以最新 `main.go` 為準）：

```go
type CLICommand struct {
    Name string
    Args []string
    ID   int
}

func parseCommand(args []string) (CLICommand, error)
func printHelp(w io.Writer)
func runCLI(command CLICommand, service *todo.Service, w io.Writer) error
func runApp(args []string, stdout io.Writer, stderr io.Writer) int
func runAppWithPath(args []string, stdout io.Writer, stderr io.Writer, path string) int
```

- `runApp()` 保持原簽章，轉呼叫 `runAppWithPath(args, stdout, stderr, "todos.json")`；正式環境與整合測試走同一段邏輯，以不同路徑隔離資料。
- `runAppWithPath()` 先 `parseCommand()`；若為 `--help`，呼叫 `printHelp(stdout)` 並直接回傳 `0`，其他命令才建立 `storage.NewJSONRepository(path)`、`todo.NewServiceWithRepository(repo)`、執行 `runCLI()`。解析、讀檔或執行錯誤寫入 stderr，回傳 Exit Code `1`；成功回傳 `0`。
- `parseCommand()` 僅支援 `--help`，保留 `CLICommand{Name: "--help"}`（方案 A），多餘引數回傳 `too many arguments`，`help` 與 `-h` 仍回傳 `unknown command`。`usage` 為 Raw String Literal 常數，`printHelp(w io.Writer)` 輸出完整說明及結尾換行（規格為 `fmt.Fprintln(w, usage)` 或等效方式）。本階段不處理 Writer Error，留待統一改善。
- `main()` 有參數時呼叫 `runApp(os.Args[1:], os.Stdout, os.Stderr)` 並 `os.Exit(exitCode)`；無參數時仍執行原有 `runInteractive()`。
- `runCLI()` 不建立 Repository、不呼叫 `os.Exit()`，只執行 Service 動作並向注入的 `io.Writer` 寫入結果。
- `parseCommand()` 的 `search` 只接受**恰好一個**關鍵字參數；使用 `strings.TrimSpace()` 驗證非空白，但成功時保留原始關鍵字。缺少、多餘、空白參數分別回報 `search missing keyword`、`too many arguments`、`search empty keyword`。
- `runCLI()` 的 `search` 分支呼叫 `service.Search(command.Args[0])`；有結果時共用 `printTodos()`，無結果輸出 `"找不到任何項目\n"`；不呼叫 `Save()`，因為搜尋是唯讀操作。已移除多餘的「搜尋成功」與額外空白行。
- `done`／`delete` 仍共用 `parsePositiveID()` 的轉換與正整數驗證，並在 Service 中執行相應的 *AndSave 方法。
- `runInteractive()` 仍採 Scanner／Domain／storage 的舊路徑。**互動模式與 `os.Args` 子命令是不同流程**；除非任務需要，不要順手改動。

### 最新測試涵蓋範圍

- `TestPrintHelp`：以 `bytes.Buffer` 驗證完整 Help 內容及結尾 `\n`，獨立定義預期文字，不引用正式程式的 `usage` 常數。
- `TestRunApp_Help`：合法 JSON（`[]`）、缺檔、損壞 JSON（`[{`）三個 table-driven cases，使用 `t.TempDir()`；檢查 `os.WriteFile()` 的 error、Exit Code `0`、精確 stdout、空 stderr、既有檔案原始內容不變及缺檔未被建立。損壞 JSON 案例可辨識錯誤的初始化順序，但不能單憑這些測試證明完全沒有 I/O。
- `TestParseCommand`／`TestParseCommand_Failed` 及 `TestRunAppCommand_Error` 已新增 Help 成功、額外參數與未支援別名的對應測試；應保留既有契約。
- Help 測試的可選改善：在測試檔共用獨立 `expectedHelp` 常數、`errors.Is(err, os.ErrNotExist)` 取代 `os.IsNotExist`、用 `%q` 比對原始 JSON。皆非阻擋項目，不得要求重做。

- `TestParseCommand`／`TestParseCommand_Failed`：搜尋合法與非法引數、保留關鍵字前後空白等。
- `TestRunCLI_Search`：多筆符合、無符合、精確 stdout 比對、Service 與 Fake Repository 的資料內容不變。
- `TestRunApp_Search`：`t.TempDir()` 建立獨立 JSON 檔案，透過 `runAppWithPath()` 測試真實 JSON Repository、stdout、stderr、Exit Code 及搜尋後資料相同。
- `TestRunApp_Search_Failed`：缺少、空字串、全空白、過多關鍵字引數，驗證 Exit Code `1`、stdout 空、精確 stderr、資料內容不變。
- **可選小改善**：以 `bytes.Equal(before, after)` 比較搜尋前後原始檔案，從「內容不變」加強到「檔案位元組不變」；此前列為非阻擋，不得要求重做 Task 31。

### 既有 Service／Repository 契約

```go
type TodoRepository interface {
    Load() ([]Todo, error)
    Save(todos []Todo) error
}
```

- `Service` 包含 `todos []Todo` 與 `repo TodoRepository`；具有 `NewService`、`NewServiceWithRepository`、`Add`、`List`、`Complete`、`Delete`、`Search`、`Save`、`AddAndSave`、`CompleteAndSave`、`DeleteAndSave`。
- `AddAndSave()`／`CompleteAndSave()`／`DeleteAndSave()` 使用「**複製候選狀態 → 修改候選 → Save 複製資料 → Save 成功後提交到 Service**」流程；存檔失敗時不更新 `s.todos`，並以 `%w` 保留錯誤鏈。
- `CompleteAndSave()`／`DeleteAndSave()` 找不到 ID 時保留 `TodoNotFoundError{ID:id}` 的錯誤鏈；其 `Unwrap()` 連到 `ErrTodoNotFound`，讓 `errors.Is()` 與 `errors.As()` 都能使用。
- Service 在 Load、List、Save 和變更候選值時利用 `slices.Clone()` 隔離 Slice 底層陣列。**`slices.Clone` 是淺複製**：目前 `Todo` 只有 `int`、`string`、`bool` 等值型別欄位，足以滿足目前的元素隔離需求；未來如加入 Map、Slice、Pointer 欄位須重新評估。
- `DeleteTodo()` 仍允許修改輸入 Slice 的底層陣列；需要保留原始資料的呼叫端自行 Clone。`SearchTodos("")` 的既定規格是回傳全部 Todo。
- `fakeRepository.Load()` 直接回傳 `r.todos`，`Save()` 成功時直接保存傳入 Slice；這是為了刻意檢查 Service 的 Ownership 防護，不必擅自改成 Clone。Fake 的記憶體狀態測試**不是**真正的磁碟持久化測試。

### 最近一次驗收（歷史紀錄；新提交需重新驗證）

- **2026-11-24，Task 32.1.1–32.1.3 結案**：Help 解析、執行、Unit／Integration／Regression Tests 已審查。最後提交的測試包含全部必要 Assertion。舊版 `main.go` 的 `fmt.Fprint(w, usage)` 缺結尾換行，先前回覆記錄暫存副本改為 `fmt.Fprintln(w, usage)` 後三個 Package 測試與 `go vet` 通過（Go 1.23.2）；學員回覆「OK」後依本機修正及驗收確認結案。**未取得修正後的正式 `main.go`，本次更新 class.md 未重新執行測試。** 新課程直接從 Task 33.1 開始，如實際新檔仍有問題才處理。

- **2026-11-20，Task 31.3.1 + 搜尋整合測試通過**：最新 `main.go`、`main_test.go` 審查確認 `runAppWithPath()`、`t.TempDir()`、JSON 載入搜尋、stdout／stderr／Exit Code、查詢前後資料內容比對；先前回覆記錄 `go test -count=1 ./...`、`go vet ./...`、`gofmt` 均通過。這是**當時的驗收紀錄**，不是本次修改課程檔時重新測試的結果。
- **Task 31.2** 初稿自行格式化搜尋結果，包含多餘 `"搜尋成功"` 與空白行；因使用 `strings.Contains()` 測試產生 False Positive。學員改用 `printTodos()` 與完整字串比對，修正後驗收通過。
- **Task 31.1** 搜尋引數解析及 table-driven tests 通過；學員已正確理解 Shell 引號、CLI 參數契約，及未來 flags 不應被 `strings.Join()` 混入 keyword。
- **Task 31.3 思考題**：學員指出共用真實 `todos.json` 會導致初始狀態不確定、平行測試相互干擾。**Task 31.3.1 思考題**：學員指出 Wrapper 能共用正式／測試的核心邏輯；已討論向後相容性。
- **Task 31.2 CQS 思考題**：學員原先說 `search` 與持久層無關；已補充唯讀操作不需要 `Save()`，但未來可透過 Repository 查詢資料庫。**不要重問。**
- Task 30.1–30.3 的解析、`DeleteAndSave()`、`delete` CLI 均已驗收通過。之前測試環境 Go 1.23.2，僅在暫存副本調整 `go.mod` 的版本宣告；不要把此視為原專案已改版。

---

## 四、已完成任務與學習成果

> 以下是去重後的知識與驗收紀錄。相同概念僅保留首次學習或關鍵深化的部分，避免把已完成的歷史任務誤當成新作業。

### 第 1 堂｜Testing、Slice 與 Todo Domain（初期 Task 01–08）【已完成】

- **AddTodo／Testing**：`testing`、`t.Run`、table-driven tests；驗證新增 Todo 的長度、ID、標題、預設 `Done=false` 與原資料不變。
- **Slice 基礎**：Slice Header、`len`／`cap`、`append`、Backing Array，共享資料與 Mutation；理解 `backup := original` 只複製 Header，`slices.Clone` 會建立另一份元素儲存空間。
- **DeleteTodo**：測試刪第一、中、末、找不到 ID、空 Slice；以 `slices.Equal` 檢查結果；建立 `TestDeleteTodo_MutatesInput` 與 Clone 後原資料不變的測試，修正 `found` 與 Mutation 驗證混在一起可能產生的假陽性。保留「`DeleteTodo` 可能修改原輸入 Backing Array」的契約。
- **CompleteTodo**：測試存在、不存在與重複完成；理解 `range` 複製 Struct 元素，修改 `item.Done` 不會修改 `todos[i].Done`。
- **GetNextID**：測試空、連續、不連續、亂序 ID；理解 `maxID + 1` 在刪除、資料庫歷史關聯或並行情境可能面臨 ID 管理限制。
- **SearchTodos**：完整／部分匹配、大小寫不敏感、找不到、空字串與順序；定義空關鍵字回傳全部，並測試搜尋不修改輸入。當前 `Todo` 值型別欄位可避免元素引用共享，未來有巢狀參考型欄位則須重新檢查。

### 第 2 堂｜Error Handling（本堂 Task 01–09）【已完成】

- `storage.LoadTodos() ([]todo.Todo, error)`：檔案不存在（`errors.Is(err, os.ErrNotExist)`）視為首次使用；其他 I/O／JSON 解析錯誤往上回傳，避免以空資料覆寫損壞檔。
- `fmt.Errorf("...: %w", err)` 的 `%w` 保留錯誤鏈；`%v` 只有字串內容。練習 `errors.Is`、`errors.As`、`Unwrap()`。
- 理解 `var pathErr *os.PathError` 與 `&pathErr` 的 `*T`／`**T` 關係，以及 `errors.As()` 如何填入目標變數。
- 建立 `TodoNotFoundError{ID int}`（Pointer Receiver `Error()`）與 Sentinel `ErrTodoNotFound`，透過 `Unwrap()` 連接。`DeleteTodo()` 改回傳 `([]Todo, error)`；測試錯誤語意、具體型別、ID 與包裝後的行為。
- 學會在 `errors.As()` 失敗、後續需解參照指標時使用 `t.Fatal`／`t.Fatalf` 而非 `t.Errorf`。

### 第 3 堂｜Struct、Method 與 Service（Task 10–15）【已完成】

- **Task 10**：`(*Todo).MarkDone()`，以 Pointer Receiver 更新原始物件；`CompleteTodo` 使用 `todos[i].MarkDone()`。
- **Task 11**：`NewTodo(id, title)` Constructor 與 Go Zero Value；理解 Constructor 是設計選項而非強制。
- **Task 12**：`(Todo).Matches(keyword)` Value Receiver，使用 `strings.ToLower`／`strings.Contains`；保留空關鍵字比對全部，討論 Method Set。
- **Task 13**：`Service{todos []Todo}`、`NewService`、`Add`、`List`；在建構與回傳時 Clone，保障呼叫端不能修改 Service 內部 Slice。
- **Task 14**：`Service.Complete()` 與自訂錯誤傳遞；測試存在、不存在、已完成等情境，以及 `errors.Is`／`errors.As`。
- **Task 15**：`Service.Delete()`、`Service.Search()`，沿用 Domain 邏輯、錯誤契約與搜尋行為；已有成功／失敗與狀態不變測試。早期曾在暫存測試中檢查額外搜尋 Ownership 情境，是否寫入正式測試須以最新檔案為準。

### 第 4 堂｜Interface、Dependency Injection 與資料一致性（Task 16–21）【已完成】

- **Task 16 — `TodoReader`**：定義 `List() []Todo` 小介面與 `CountPending()`；以真實 Service、Fake Reader、空集合測試。理解 Go 隱式實作，及 `List` 是 Pointer Receiver 時 `*Service` 符合介面、`Service` 值不符合的 Method Set 差異。
- **Task 17 — `StatsService`**：Constructor Injection 與 `PendingCount()`；介面降低依賴耦合，避免為假想需求過度抽象。
- **Task 18 — `TodoRepository`**：定義 `Load() ([]Todo,error)`、`Save([]Todo) error`；釐清 Package Function 與型別 Method 的差異。
- **Task 19 — `storage.JSONRepository`**：Constructor 注入檔案路徑、`os.ReadFile`／`os.WriteFile` 與 JSON Marshal／Unmarshal；`t.TempDir()` 測試檔案隔離、合法資料、缺檔及錯誤。可選編譯期介面斷言 `var _ todo.TodoRepository = (*JSONRepository)(nil)`。
- **Task 20 — Repository 注入 Service**：`NewServiceWithRepository()`、`Save()`、Fake Repository；處理 `nil`、Load Error、Save Error，並在 Load／Save 邊界 Clone 防止共用 Backing Array。認知「Save 過」不代表記憶體自動隔離。
- **Task 21 — `AddAndSave()`**：改成候選資料先持久化、成功才提交的模式；儲存失敗時保留原始狀態，錯誤使用 `%w`。學員正確解釋 Slice Ownership、`candidate` 與 Repository 傳入 Clone 的差異。早期版本曾在最末提交時額外 Clone，屬安全但冗餘；**目前最新程式碼是 `s.todos = candidate`**。這套模式不等於 Mutex 並發安全、檔案原子寫入或 SQL Transaction。

### 第 5 堂｜CLI Application（Task 22–32.1）【已完成項目；Task 33.1 待開始】

- **Task 22–24 — CLI 與輸出測試**：`os.Args`、`list` 子命令、空參數防護；`printTodos(w io.Writer, ...)` 搭配 `fmt.Fprintf`，在測試使用 `bytes.Buffer`。理解 `*bytes.Buffer` 實作 `io.Writer`，並用 table-driven tests 比對空清單、未完成、已完成與多筆資料的精確輸出。
- **Task 25 — Fake Repository**：使用 Fake 提供可預期的 Todo 資料，避免 CLI 單元測試依賴真實 JSON 檔案。
- **Task 26 — 解析與執行分離**：`parseCommand()` 先驗證，`runCLI()` 改為接收 `*todo.Service` 而非 Repository；依賴建立置於外層。此設計是學員自行選擇，當前沒有必要額外建立專屬 CLI Interface。
- **Task 27 — `add` 子命令**：`CLICommand{Name, Args}`，驗證非空白標題、精確參數數量，使用 `Service.AddAndSave`；測試成功輸出、Service 與 Fake Repository 狀態、Save 失敗錯誤傳遞及無成功訊息。
- **Task 28 — `runApp()`、stderr／Exit Code**：合法命令才初始化依賴；`runApp()` 集中處理錯誤輸出並回傳狀態碼，`main()` 才能 `os.Exit`。學員理解 `os.Exit` 不執行仍待執行的 `defer`，且 `return`／`os.Exit(0)` 有不同生命週期語意；測試 `unknown`、缺標題、多餘參數的 Exit Code、stdout 與 stderr。區分 Unit／Integration／E2E，Fake Repository 測試不代表磁碟測試。
- **Task 29.1 — `done` 解析**：選擇在 `parseCommand()` 轉成 `int`，避免多處重複解析；將 `ID int` 加入 `CLICommand`，測試正整數、缺參數、非整數、零、負數、多餘參數。學員提出「每個 Command 個別 Struct」設計；已討論 Interface／Type Switch，但現階段不重構。即便 `DoneCommand`、`DeleteCommand` 欄位相同，學員主張不同業務語意應保持分離，已獲認可。
- **Task 29.2 — `CompleteAndSave()`**：使用 Clone Before Mutation、Save Before Commit；找不到時回傳可供 `errors.Is`／`errors.As` 使用的 `TodoNotFoundError`，Save 失敗用 `%w` 包裝並保持狀態不變。涵蓋成功、ID 不存在、已完成、無 Repository、Save 失敗、Ownership 測試。學員已理解 Repository 不可任意修改 Service 候選狀態。
- **Task 29.3 — `done` 執行**：`runCLI()` 呼叫 `service.CompleteAndSave(command.ID)`，成功才寫 `"%d 已完成\n"`；錯誤交給 `runApp()`，使職責分離且容易用 `bytes.Buffer` 測試。成功／NotFound／SaveFailed 測試已涵蓋 Service、Fake Repository 狀態、錯誤型別、`t.Fatalf` 防止 nil 解參照；已完成整合與核心驗收。
- **Task 30.1 — Extract Function / `delete` 解析**：將 ID 轉換與正整數驗證提取為 `parsePositiveID(raw string)`，供 `done`、`delete` 共用；缺參數與參數過多仍由 `parseCommand()` 負責。學員選擇方案 A，理由是函式命名與職責一致，不應混合 CLI 參數數量驗證；新增成功與失敗 table-driven tests 並修正一次測試資料誤植，驗收通過。
- **Task 30.2 — `DeleteAndSave()`**：學員正確說明 `slices.Clone()` 是避免 `DeleteTodo()` 的 `append()` 修改相同 Backing Array；實作 Clone 候選狀態、`DeleteTodo(candidate,id)`、`repo.Save(slices.Clone(newTodos))`、成功才提交 `s.todos`，以 `%w` 包裝 Delete/Save 錯誤。測試成功、NotFound、SaveFailed、無 Repository，驗收通過。
- **Task 30.3 — `delete` CLI 執行**：`runCLI()` 呼叫 `service.DeleteAndSave(command.ID)`，錯誤直接回傳，成功才輸出 `"%d 刪除成功\n"`；新增成功、NotFound、SaveFailed 測試並驗收通過。學員選擇錯誤直接向上傳遞（方案 B），理解 `runApp()` 統一將錯誤寫入 stderr 並決定 Exit Code；不必重問。
- **Task 31.1 — `search` 參數解析**：加入 `parseCommand()` 的 `search` 分支，驗證恰好一個非空白關鍵字，保留原始字串，加入正常、保留空白、缺參數、空白、多餘參數的 table-driven tests。學員正確說明 Shell 引號與避免 `strings.Join()` 混淆 keyword／未來旗標的原因；驗收通過。
- **Task 31.2 — `search` CLI 執行**：`runCLI()` 使用 `Service.Search()` 和既有 `printTodos()`，查無結果輸出 `"找不到任何項目\n"`；不修改資料。初稿重複格式化與使用 `strings.Contains()` 容易誤判，修正為共用輸出函式與完整字串比較後驗收通過。已補充 Command Query Separation：查詢可讀取持久層，但不需寫入。
- **Task 31.3／31.3.1 — 搜尋整合測試與可測試性重構**：學員提出真實 `todos.json` 狀態不定及平行測試衝突，並正確說明 Wrapper 共用正式與測試邏輯。保留 `runApp()` 簽章，新增可注入路徑的 `runAppWithPath()`；使用 `t.TempDir()`、JSON Marshal／Unmarshal、`os.WriteFile`／`os.ReadFile` 測試真實 Repository 的搜尋成功／失敗、精確輸出、Exit Code 與資料內容不變。程式與測試均驗收通過。原始檔案位元組比較是可選建議，不影響驗收。

- **Task 32.1.1 — Help Command Parsing**：學員選方案 A，保留 `--help` 原始名稱，待有別名擴充需求再正規化（YAGNI）。拒絕額外引數與未定義別名；新增成功與失敗 table-driven tests，已移除 `case` 中不必要的大括號。驗收通過。
- **Task 32.1.2 — Help Command Execution**：學員正確分析 JSON 載入錯誤會從 Service Constructor 向上傳至 Exit Code `1`，並自行選擇在 `runAppWithPath()` 解析成功後、初始化 Repository／Service 前處理 Help。新增 `const usage`（Raw String Literal）及 `printHelp(w io.Writer)`；理解 Early Return、Side Effect、Output Abstraction 與 DI。學員指出直接 `fmt.Println()` 會繞過注入輸出，造成測試及檔案輸出不一致。Help 末尾換行在最終驗收處理。
- **Task 32.1.3 — Help Integration Testing**：新增 `TestPrintHelp`、三種 JSON 狀態的 `TestRunApp_Help` 及 Help 錯誤引數測試。補齊檔案建立錯誤、完整 stdout、stderr、Exit Code、檔案存在性及原始內容 Assertion。學員選擇獨立 Test Oracle，理解正式程式常數與測試規格不應共用；已補充共用正式常數仍可驗證部分輸出行為，但無法獨立驗證文字規格。學員正確指出 valid／missing JSON 不能辨識初始化順序回歸，invalid JSON 可以；理解 False Positive 與 Regression Testing。實作正確區分 `t.Fatal`（後續驗證依賴成功前提）與 `t.Error`（其餘 Assertion 仍有價值）；在 Subtest 中 `t.Fatal` 不停止其他案例。測試審查通過，依學員最後確認完成換行修正並結案。
- **Task 33.1 — CLI Flags 與 FlagSet**：已介紹 `--file` 需求與三種架構方向；三個思考題尚未回答，沒有實作。下次從第二節開始，不將本項誤列為已完成。

---

## 五、教學與 Code Review 約定

1. **真實專案導向**：每堂課直接延續當前 Todo 程式碼；不另做無關的玩具範例，也不為了教概念而硬塞設計。
2. **循序漸進**：一次一個小階段、先讓學員嘗試；思考題先收集理由，再討論不同設計的取捨，不預設唯一答案。
3. **優先標準函式庫**：CLI 以 `os.Args`／`flag` 為主；日後 API 先用 `net/http`，資料庫先用 `database/sql`；不急著引入 Cobra、Gin、Echo、GORM 等 Framework。
4. **Go 慣例**：若程式可執行但不夠 idiomatic，指出具體差異及原因，不只說「比較好」。
5. **Review 重點**：Correctness、Error Handling、Ownership／Mutation、Pointer／Method Set、Package Responsibility、命名、Testability、Go Idioms、錯誤契約與測試是否存在 False Positive。
6. **測試習慣**：Table-driven tests、`t.Run`、`errors.Is`／`errors.As`、必要時 `t.Fatalf`、狀態與持久化結果分開斷言；確認 Save 失敗時不出現成功訊息。
7. **避免過度推進**：Concurrency、原子寫檔、資料庫 Transaction、複雜 CLI Framework 等主題留到專案自然需要時再深入。
8. **每次驗收依據最新檔案**：歷史「測試通過」只是紀錄；如要宣稱本次測試通過，需實際執行。若 Go toolchain 不符，明確揭露暫存副本的處理方式。

## 六、後續長期學習路線

| 階段 | 主題                        | 重點                                                                                                                        | 狀態                       |
| ---- | --------------------------- | --------------------------------------------------------------------------------------------------------------------------- | -------------------------- |
| 1    | Testing 與 Slice            | `testing`、table-driven tests、`len/cap`、Backing Array、Mutation                                                           | 完成                       |
| 2    | Error Handling              | `%w`、`errors.Is/As`、Sentinel／Custom Error、I/O 錯誤                                                                      | 完成                       |
| 3    | Struct 與 Method            | Pointer／Value Receiver、Constructor、Service                                                                               | 完成                       |
| 4    | Interface 與 DI             | Small Interface、Repository Pattern、JSONRepository                                                                         | 完成                       |
| 5    | CLI Application             | `os.Args`、`flag/FlagSet`、stdout／stderr、Exit Code、`add/list/done/delete/search`、Help Command                         | **進行中，下一步 Task 33.1** |
| 6    | 擴充 Todo Domain            | `time.Time`、Custom Type、`const/iota`、驗證、排序、Priority、Due Date、Created Time、Filter                                | 未開始                     |
| 7    | SQLite                      | `database/sql`、Query／QueryRow／Exec／Scan、SQLiteRepository                                                               | 未開始                     |
| 8    | SQL Transaction 與 Relation | Migration、Foreign Key、Transaction、1:N／N:M、Tags                                                                         | 未開始                     |
| 9    | REST API                    | `net/http`、Handler／ServeMux、JSON、HTTP Method／Status Code                                                               | 未開始                     |
| 10   | HTTP Testing 與 Middleware  | `httptest`、Logging、Request ID、Recovery、API Error Handling                                                               | 未開始                     |
| 11   | Goroutine／Channel          | Goroutine、Channel、Select、WaitGroup、Mutex、Context、Cancellation、Graceful Shutdown                                      | 未開始                     |
| 12   | 工程化                      | `cmd/`、`internal/`、Package Design、fmt／vet／test／race、Config、Structured Logging、Makefile、Dockerfile、GitHub Actions | 未開始                     |

---

## 七、跨次續課的重要提醒

- **唯一待辦起點**：Task 33.1 — CLI Flags 與 FlagSet；先收集第二節的三個思考題答案（`FilePath` 職責、A／B／C 架構選擇、旗標順序）。**均尚未回答**。之後才介紹 `flag.FlagSet` 與實作，不跳回 Task 32.1 或跳往 SQLite／REST API。
- **最新檔案優先**：2026-11-24 獨立提交的 `main.go`、`main_test.go` 比 11/20 原始 ZIP 更新；最後上傳的 `main.go` 早於本機換行修正確認。下次若提供更新版本，優先使用；若只有舊 ZIP，不可假定包含 Help。需要 Code Review 時再核對或取得最新原始碼，不得根據歷史結論捏造本次測試結果。
- **歷史決策不要重問**：Task 29 Command Struct 的取捨、Task 30 `parsePositiveID`／Clone／錯誤傳遞、Task 31 Shell 參數契約、`printTodos()` 共用、CQS、`t.TempDir()`、Wrapper；Task 32.1 Help 初始化順序、保留 `--help` 名稱、`io.Writer` 注入、Raw String Literal、獨立 Test Oracle、損壞 JSON 回歸測試、`t.Fatal`／`t.Error` 均已學過。
- **Task 31 與 Task 32.1 已完成**：`search` 與 `--help` 的解析、執行及測試均已結案；`--help` 不需 Repository／Service，未支援 `help`／`-h` 別名。Task 33.1 尚未實作，不將未決設計寫成既定契約。
- **非阻擋改善不得變成新關卡**：搜尋前後 JSON 原始位元組比對、Help 測試端共用預期文字、`errors.Is`、`%q`、早期 NotFound stdout 補充斷言等。除非新提交實際發現問題，不得要求重做已驗收工作。
- **教學節奏**：從 Task 33.1 三個架構思考題開始，評估學員提出的方案，再以小步驟讓學員自己實作 flags、提供 Code Review；不要直接交付整個方案。
