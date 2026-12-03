# Go Todo 專案實作課程｜教學規則與續課紀錄

> 最後整理：2026-12-03  
> **目前進度：第 5 堂「CLI Application」依學員決定結案；Task 33.1.4.3 的 18 筆整合測試已提交，剩餘補測延後，不阻擋進度。**  
> **下次起點：第 6 堂 — 擴充 Todo Domain。**

本文件是跨對話續課的**唯一有效進度索引**。請以「下次上課」段落為最新指引；下方「已完成任務」是學習履歷，不是待辦清單。除非當次程式碼出現與新任務直接相關的問題，**不得要求重新完成第 1–5 堂已驗收或經學員同意延後的內容**。

---

## 一、課程目標與使用方式

使用者以自己的 `todo-cli` 專案學習 Go：從 CLI、測試、Service 與 Repository，循序演進至 SQLite、REST API、Concurrency 和工程化的小型 Go Backend。目標不只是學語法，而是理解實際專案中**資料流、設計取捨、錯誤契約、測試與 Go 慣例**。

每次開課：

1. 先閱讀本文件的「下次上課」及「專案現況」，再檢查**本次提供的最新原始碼**，不得依過時 ZIP 猜測現況。
2. 若單獨上傳的程式檔比 ZIP 新，以**最新提交的檔案**為準；也可使用已整理的整合版 ZIP 作為基準，但仍須核對新檔案。
3. 每次只教一個合理大小的階段，按照「**問題 → 原因 → Go 概念 → 設計討論 → 學員實作 → Code Review → 驗收**」推進。
4. 先說明為什麼需要修改，再給任務、提示、函式簽章或部分 Skeleton；**不要直接交付整個任務的完整答案**。
5. 每階段完成後簡述學到了什麼、專案變化與下一步。已回答的思考題不要重問。

## 二、下次上課：第 6 堂 — 擴充 Todo Domain（唯一有效的續課入口）

### 開場與教學範圍

2026-12-03 學員明確決定不再補做第 5 堂剩餘整合測試，直接進入第 6 堂。下次閱讀本文件後，先核對最新 `todo/todo.go`、`todo/todo_test.go`、`todo/service.go`、相關測試及 JSON 持久化程式碼，再開始新的 Domain 設計教學。不要重新講解第 5 堂或要求先完成延期項目。

第 6 堂尚未開始實作。依既有課程路線涵蓋 Custom Type、`const`／`iota`、`time.Time`、Priority、Due Date、Created Time、驗證、排序與篩選。建議第一個小階段從 Priority 的 Domain Modeling 開始；此為續課安排，並非已定案的功能契約。

- 先檢視目前 `Todo` 只有 `ID int`、`Title string`、`Done bool` 的限制，以優先順序需求引出 Go 自訂型別與型別安全。
- 討論 `int`、`string` 與自訂型別、具名常數、`iota`、Zero Value、合法值驗證、JSON 表示與舊資料相容性；先讓學員提出設計與理由，再確認契約。
- 一次只給合理大小的實作任務、測試規格與必要 Skeleton；不直接交付完整解答。Priority 的值、預設值、JSON 格式、Constructor／Service API 變更尚未決定，不得假設學員已選定。
- 後續再依進度介紹 `time.Time`、可選截止日期、建立時間、排序與篩選；注意時間的可測試性、JSON 向後相容性、Struct comparability 與 Slice Ownership。暫不跳到 SQLite 或 REST API，不順手改寫互動模式。

### 第 5 堂結案與延期紀錄（不是下次作業）

- Task 33.1.4.1 Application Integration：已驗收；`runAppWithPath()` 已整合 Global Flags、Help Early Return、Remaining Args 及 Resolved FilePath。
- Task 33.1.4.2 Help Contract Migration：已驗收；已移除 `parseCommand()` 舊 Help 分支，更新 `usage`、獨立 `expectedHelp` 及相關測試。
- Task 33.1.4.3 Global Flags Integration Tests：已提交 18/19 筆（File Selection 5、File Isolation 4、Global Flags Error 9），核心路徑驗證可用。尚未補上 File Selection 的兩份 JSON 狀態 Assertion、損壞 JSON 的第 19 筆 Error Precedence 案例；學員明確決定維持現況，接受延期並進入第 6 堂。**不視為全部驗收通過，也不得當成續課前置關卡。**
- 選擇性改善同樣延後：`slices.Clone(tt.args)` 避免修改測試資料、精確替換路徑、`costom` 拼字、stdout Assertion 診斷訊息、原始位元組比對，以及 Help 對 `--help=false` 的精確描述。
- 三階段共九題思考題均已作答及檢討，不必重問。詳見第四節學習履歷。

### 已驗收的前置規格（供查閱，不是待辦）

### 已定案的設計與 CLI Contract

- 思考題 1：學員認為 `FilePath` 屬於 Application 設定，不放入 `CLICommand`；Go 以獨立 Struct 管理設定。
- 思考題 2：選 B，新增 `AppOptions{FilePath string, Help bool}` 與 `parseAppOptions(args []string, defaultPath string) (AppOptions, []string, error)`，維持 `CLICommand` 專注於命令。
- 思考題 3：選 A，Global Flags 必須在 Command 前；不追求前後皆可的 Parser。Go `flag` 遇到首個非 Flag 參數即停止解析。後續 Command 專屬 Flags 可獨立處理，暫不實作 `--verbose`、`--format`、`--pending`。
- 思考題 4：選 B，Help 改為 Application Option；學員優先選擇不允許 `--file` 與 `--help` 同時啟用，也提出可忽略 File 直接顯示 Help 的替代方案。課堂採 Strict Validation：`options.Help == true` 且 `file` 被明確指定即衝突，包含指定與預設值相同的路徑。`--help=false` 不算啟用 Help，可與 File 或 Command 共存（前次 Review 提出的補充契約，本次測試採用）。
- CLI 語法：`todo [global flags] <command> [command arguments]`；`todo --help` 單獨顯示說明，不載入資料。`--help list` 拒絕多餘參數，`-h` 維持 `unknown command`。未提供 `--file` 時使用注入的 `defaultPath`，正式程式預設 `todos.json`。
- `parseAppOptions()` 只負責 Global Flags 的 Parsing／Validation，缺少 Command 或 Command 後方多餘引數交由 `parseCommand()` 處理。Parser 不輸出、不存取檔案、不決定 Exit Code。合法路徑保留原始內容，空字串與全空白路徑拒絕。

### Task 33.1.3.3.1 — TestParseAppOptions（已完成；歷史測試規格）

已統一兩個錯誤訊息：`file cannot be empty` → `file path cannot be empty`；`options conflict` → `--file and --help cannot be used together`。其餘 Parser 核心邏輯已通過；命名與單一 case switch 簡化屬可選改善。

測試使用 `t.Run()`、table-driven cases，欄位：`name string`、`args []string`、`defaultPath string`、`wantOptions AppOptions`、`wantArgs []string`、`wantErr string`。成功時直接用 `==`／`!=` 比較可比較的 Struct，用 `slices.Equal()` 比較剩餘參數（nil 與空 Slice 視為等價）；失敗時驗證預期錯誤訊息後直接 return，不再驗證部分回傳值。非預期錯誤應停止該 Subtest，避免錯誤前提下的 Assertion。學員已完成全部案例。

除另有註記，以下 `defaultPath` 一律為 `test.json`；表中 args 是 CLI 表示方式，實際測試直接建立 `[]string`，不將 Shell 引號納入值。

#### Success Cases（10 筆）

| Test Name | args | FilePath | Help | 剩餘參數 |
| --- | --- | --- | --- | --- |
| Default path | `list` | `test.json` | false | `list` |
| Custom file | `--file work.json list` | `work.json` | false | `list` |
| Equals syntax | `--file=work.json list` | `work.json` | false | `list` |
| Preserve arguments | `--file work.json add "Learn Go"` | `work.json` | false | `add`, `Learn Go` |
| Preserve path | `--file=" work.json " list` | ` work.json `（前後空白保留） | false | `list` |
| Help only | `--help` | `test.json` | true | 無 |
| Explicit false help | `--help=false list` | `test.json` | false | `list` |
| File with false help | `--file work.json --help=false list` | `work.json` | false | `list` |
| Flag after command | `list --file work.json` | `test.json` | false | `list`, `--file`, `work.json` |
| Missing command | `--file work.json` | `work.json` | false | 無 |

最後兩筆屬 Parser 成功、Application 後續 Command Validation 失敗的案例，不能混淆兩層職責。

#### Error Cases（10 筆）

| Test Name | args | 預期錯誤訊息 |
| --- | --- | --- |
| Empty file | `--file="" list` | `file path cannot be empty` |
| Blank file | `--file="   " list` | `file path cannot be empty` |
| Missing flag value | `--file` | `flag needs an argument: -file` |
| Unknown flag | `--unknown list` | `flag provided but not defined: -unknown` |
| File and help conflict | `--file work.json --help` | `--file and --help cannot be used together` |
| Reverse flag conflict | `--help --file work.json` | `--file and --help cannot be used together` |
| Explicit default conflict | `--file test.json --help` | `--file and --help cannot be used together` |
| Help with arguments | `--help list` | `too many arguments` |
| Unsupported short help | `-h` | `unknown command` |
| Invalid default path | `list`（defaultPath 為空字串） | `file path cannot be empty` |

#### 驗收與延伸思考（已結案）

- 20 筆正式測試（10 Success／10 Error）全數通過；已修正 Shell 引號誤入 Go String Literal 的三筆案例：`Preserve path` 使用 `[]string{"--file= work.json ", "list"}`，`Empty file` 使用 `[]string{"--file=", "list"}`，`Blank file` 使用 `[]string{"--file= ", "list"}`。單元測試模擬解析後的 `os.Args[1:]`，不是 Shell 原始命令。
- 學員已採 Struct 直接比較、`slices.Equal()`、Error Case 驗證後 return、非預期 Error 使用 `t.Fatalf()`；`%q` 為診斷字串的可選改善。
- 三題 Error Contract 已回答並檢討：學員指出 Parser 不負責 Exit Code 與錯誤輸出；已補充只驗證 Error 是因為其他回傳值未被契約保證，而非僅因職責分離。學員認為改回傳 Zero Value 不應使測試失敗；已澄清部分 options 和 `[]string{}` 不一定是 Zero Value，測試不失敗是因未約束非契約行為。學員正確指出部分結果若仍有後續用途才需驗證；已用 `io.Reader.Read()` 同時回傳有效 `n` 和 `io.EOF` 說明。不得重問或要求為此重構 Parser。
- 本次更新已搭配 ZIP 中的 `main.go` 與最新獨立提交的 `main_test.go`，在 Go 1.23.2 暫存副本重新執行 `go test -count=1 -run '^TestParseAppOptions$' -v`（20/20 PASS）及 `go test -count=1 ./...`（三個 Package 全部通過）。僅在副本調整 `go.mod`，未修改原始專案；Go 1.25.5 仍需本機確認。

---

## 三、目前專案現況（第 5 堂結案後）

### 檔案與模組

- Module：`todo-cli`。原專案 `go.mod` 宣告 `go 1.25.5`；先前測試環境為 Go 1.23.2，僅在**暫存副本**調整版本以執行驗證，未修改原始 `go.mod`。
- `main.go`、`main_test.go`：**2026-12-03 的獨立提交為最新版本**，優先於原 `go-todo-cli.zip` 中舊檔。`main.go` 已整合 Global Flags 與完成 Help Migration；`main_test.go` 包含 20 筆 Parser 測試及 18 筆新增整合測試。下次以實際最新檔案為準。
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
| `--help` | **已完成** | Global Flag；Early Return，不載入 Repository；舊 Command 入口已移除 |
| `--file` | **已完成** | 使用 `options.FilePath` 建立 JSONRepository；支援預設及自訂路徑 |

核心型別與函式（以最新 `main.go` 為準）：

```go
type CLICommand struct {
    Name string
    Args []string
    ID   int
}

type AppOptions struct {
    FilePath string
    Help     bool
}

func parseAppOptions(args []string, defaultPath string) (AppOptions, []string, error)
func parseCommand(args []string) (CLICommand, error)
func printHelp(w io.Writer)
func runCLI(command CLICommand, service *todo.Service, w io.Writer) error
func runApp(args []string, stdout io.Writer, stderr io.Writer) int
func runAppWithPath(args []string, stdout io.Writer, stderr io.Writer, defaultPath string) int
```

- `runApp()` 保持原簽章，轉呼叫 `runAppWithPath(args, stdout, stderr, "todos.json")`；正式環境與整合測試走同一段邏輯，以不同路徑隔離資料。
- `runAppWithPath()` 先 `parseAppOptions(args, defaultPath)`；若 `options.Help` 為 true，呼叫 `printHelp(stdout)` 並直接回傳 `0`。其他情況將 Remaining Args 交給 `parseCommand()`，成功後建立 `storage.NewJSONRepository(options.FilePath)`、`todo.NewServiceWithRepository(repo)`、執行 `runCLI()`。解析、讀檔或執行錯誤寫入 stderr，回傳 Exit Code `1`；成功回傳 `0`。
- `parseCommand()` 僅接受 `list/add/done/delete/search`；`--help` 不再是合法 Command，`help`／`-h` 亦不支援。`todo -- --help` 與 `todo --file work.json -- --help` 回傳 `unknown command`；`todo add "--help"` 則將其作為標題。`usage` 為 Raw String Literal，包含兩種 Usage、Global Flags、五種命令、Examples 與非法用法；`printHelp()` 使用 `fmt.Fprintln(w, usage)`。Writer Error 暫不處理。
- 最新 `parseAppOptions()` 已使用 `flag.NewFlagSet("todo", flag.ContinueOnError)`、`io.Discard`、`StringVar`／`BoolVar`、注入 `defaultPath`、`errors.Is(err, flag.ErrHelp)`、`fs.Visit()` 辨識 File Presence、`strings.TrimSpace()` 驗證有效路徑、`options.Help` 驗證衝突與剩餘參數；回傳 `fs.Args()`。錯誤訊息已統一為 `file path cannot be empty` 與 `--file and --help cannot be used together`。錯誤時仍回傳部分 options 與空 Slice；不要求此階段重構。
- `main()` 有參數時呼叫 `runApp(os.Args[1:], os.Stdout, os.Stderr)` 並 `os.Exit(exitCode)`；無參數時仍執行原有 `runInteractive()`。
- `runCLI()` 不建立 Repository、不呼叫 `os.Exit()`，只執行 Service 動作並向注入的 `io.Writer` 寫入結果。
- `parseCommand()` 的 `search` 只接受**恰好一個**關鍵字參數；使用 `strings.TrimSpace()` 驗證非空白，但成功時保留原始關鍵字。缺少、多餘、空白參數分別回報 `search missing keyword`、`too many arguments`、`search empty keyword`。
- `runCLI()` 的 `search` 分支呼叫 `service.Search(command.Args[0])`；有結果時共用 `printTodos()`，無結果輸出 `"找不到任何項目\n"`；不呼叫 `Save()`，因為搜尋是唯讀操作。已移除多餘的「搜尋成功」與額外空白行。
- `done`／`delete` 仍共用 `parsePositiveID()` 的轉換與正整數驗證，並在 Service 中執行相應的 *AndSave 方法。
- `runInteractive()` 仍採 Scanner／Domain／storage 的舊路徑。**互動模式與 `os.Args` 子命令是不同流程**；除非任務需要，不要順手改動。

### 最新測試涵蓋範圍

- 正式 `TestParseAppOptions()` 已提交並驗收：10 筆 Success Cases、10 筆 Error Cases，涵蓋第二節記錄的全部規格。

- `TestPrintHelp`：以 `bytes.Buffer` 驗證完整 Help 內容及結尾 `\n`，獨立定義預期文字，不引用正式程式的 `usage` 常數。
- `TestRunApp_Help`：合法 JSON（`[]`）、缺檔、損壞 JSON（`[{`）三個 table-driven cases，使用 `t.TempDir()`；檢查 `os.WriteFile()` 的 error、Exit Code `0`、精確 stdout、空 stderr、既有檔案原始內容不變及缺檔未被建立。損壞 JSON 案例可辨識錯誤的初始化順序，但不能單憑這些測試證明完全沒有 I/O。
- `TestParseCommand` 已移除 Help 成功案例；`TestParseCommand_Failed` 驗證 `--help`／`help`／`-h` 為非法 Command；`TestRunAppCommand_Error` 保留 Help 多餘引數與未支援別名的錯誤測試。
- `TestRunApp_FileSelection`（5 筆）：預設／自訂路徑、等號語法、`--help=false`、`-- list`，驗證 Exit Code、stdout、stderr；檔案內容不變 Assertion 延後。
- `TestRunApp_FileIsolation`（4 筆）：寫入自訂／預設檔、Flag-like Argument、缺少自訂檔；驗證兩份 Todo 資料與輸出。
- `TestRunApp_GlobalFlags_Error`（9 筆）：缺值、空路徑、未知 Flag、兩種衝突順序、缺 Command、Flag 在 Command 後、兩種 `-- --help` 情境；驗證錯誤與資料內容不變。損壞 JSON Error Precedence 案例延後。
- `writeTestTodos()`／`readTestTodos()` 使用 `t.Helper()`，各 Subtest 使用 `t.TempDir()`；目前檔案不變主要採語意比較。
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

- **2026-12-03，第 5 堂依學員決定結案**：Task 33.1.4.1、33.1.4.2 已驗收；Task 33.1.4.3 提交 18 筆整合測試，剩餘補測延後。更新本文件時已使用原 ZIP 搭配最新獨立 `main.go`／`main_test.go` 在 Go 1.23.2 暫存副本實際執行 `go test -count=1 ./...`（三個 Package 全通過）、`go vet ./...`（無異常）、`gofmt -l main.go main_test.go`（無輸出）；僅暫存副本調整 `go.mod`，未修改原始程式。原專案 Go 1.25.5 仍需本機確認。先前課堂記錄的手動 Mutation Testing 已驗證路徑注入錯誤可被測試偵測，本次更新未重跑 Mutation。

- **2026-11-27，Task 33.1.3.3 結案**：最新獨立提交 `main_test.go` 修正三筆 Shell 引號案例與 Struct Assertion；本次更新課程紀錄時，已重新執行 20 筆 Parser 測試及完整三個 Package 回歸測試，全部通過（Go 1.23.2 暫存副本，原專案 `go 1.25.5` 未修改）。當時 Task 33.1.4.1 已介紹但尚未提交實作（2026-12-03 已完成）。

- **2026-11-25，Task 33.1.3.2**：第二次 Parser Review 核心邏輯通過（7/8 項，剩餘錯誤訊息統一）。前次課堂回覆記錄獨立 Parser 測試 18/18 通過，使用當時錯誤文字，未執行 Go 1.25.5 完整專案測試；本次更新紀錄僅核對最新原始碼，未重跑測試。正式 20 筆 Table-driven Tests 尚待學員實作。

- **2026-11-24，Task 32.1.1–32.1.3 結案**：Help 解析、執行、Unit／Integration／Regression Tests 已審查。最後提交的測試包含全部必要 Assertion。舊版 `main.go` 的 `fmt.Fprint(w, usage)` 缺結尾換行，先前回覆記錄暫存副本改為 `fmt.Fprintln(w, usage)` 後三個 Package 測試與 `go vet` 通過（Go 1.23.2）；學員回覆「OK」後依本機修正及驗收確認結案。當時未取得修正版；2026-11-25 最新獨立提交已確認 `fmt.Fprintln(w, usage)`。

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

### 第 5 堂｜CLI Application（Task 22–33.1.4.3）【依學員決定結案；剩餘補測延後】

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
- **Task 33.1 — 架構設計討論**：三題均已回答，學員選獨立 `AppOptions`（B）、Global Flags 放 Command 前（A），明確區分 Configuration／Command／Domain；已討論 Separation of Concerns、YAGNI、CLI Contract。
- **Task 33.1.1 — FlagSet 基礎**：已學 `flag.NewFlagSet`、`ContinueOnError`／`ExitOnError`／`PanicOnError`、`String`／`StringVar`、Pointer Binding、`Parse`／`Args`、`SetOutput(io.Discard)`、Parsing vs Validation 與停止解析規則。
- **Task 33.1.2 — CLI Contract**：思考題 4 已回答，學員選 Help 放入 `AppOptions`（B），優先選 Strict Validation，提出 Help Priority 作為替代。已確立 File Presence 與 Help Value 的區分、錯誤及輸出契約。
- **Task 33.1.3.1 — Parser 初次實作**：學員已完成 Struct、FlagSet、Visit Callback、路徑驗證；首次 Review 指出 `path` 命名與 `defaultPath` 未使用、Callback 混合 Validation、Help Presence 與 Value 差異、`flag.ErrHelp` 相容問題。
- **Task 33.1.3.2 — Parser Refactoring**：最新提交修正全部核心邏輯；`Visit` 僅辨識 File Presence，路徑驗證移出 Callback，使用 `options.Help` 與 `errors.Is`。已討論 Closure 的 `return` 不會離開外層函式，以及 Value／Presence 差異。核心邏輯驗收通過，兩個錯誤訊息已於 Task 33.1.3.3 統一；命名及 Early Return 風格非阻擋項目。
- **Task 33.1.3.3 — Table-driven Tests（已結案）**：完成 20 筆測試及回歸驗收；理解多回傳值測試、Struct comparability、`reflect.DeepEqual` 與 `slices.Equal` 對 nil／空 Slice 的差異、Shell 引號與實際 `os.Args` 的區別、Error Contract 與 Test Coupling。三題思考已回答及檢討；理解部分回傳值不一定為 Zero Value，以及 `io.Reader` 的有效部分結果契約。

- **Task 33.1.4.1 — Application Integration（已驗收）**：完成 `parseAppOptions()`、錯誤處理、Help Early Return、Remaining Args、`options.FilePath` 注入與原有 Service／CLI 流程。三題已回答：學員理解 `--` 後 Help 可能繞過原有衝突檢查；已補充 `remaining` 為 Slice。理解 Parser Unit Tests 無法辨識 Application 路徑使用錯誤；整合測試需同時檢查目標檔新增及非目標檔不變，並保留原資料、驗證 ID／Title／Done。
- **Task 33.1.4.2 — Help Contract Migration（已驗收）**：學員選方案 B，移除 Command Parser 的舊 Help 分支，維持職責分離；正確區分 Intentional Contract Change 與 Regression。第三題已檢討：`todo --help` 不進 `parseCommand()`；`todo -- --help` 及 `todo add "--help"` 均進入，分別報錯及新增標題。已更新 Help 文件與獨立 Test Oracle，補齊 Usage、Examples 及衝突說明。
- **Task 33.1.4.3 — Global Flags Integration Tests（核心完成，學員同意結案）**：新增 5+4+9 筆測試及 Test Helper。思考題 1 已檢討：兩檔內容相同時 File Selection 可能誤通過，錯寫預設檔也可能正常回傳 0，需檔案狀態 Assertion 偵測。思考題 2 正確理解 Test Isolation／Independence、順序依賴；思考題 3 全對：改用 `defaultPath` 時 Parser／Error／Help PASS，File Selection／Isolation FAIL。先前課堂記錄的手動 Mutation Testing 偵測到 5 筆 Subtest 失敗（自訂讀取 2 筆、自訂寫入 3 筆）；重新引入舊 Help Command 時，合法 JSON 的 Error Tests 無法單獨辨識錯誤初始化順序。已學 Mutation Testing、Killed／Survived Mutant、Test Fixture 差異性、Semantic／Byte Comparison、`t.Helper()`。File Selection 狀態 Assertion 與損壞 JSON Error Precedence 未補，依學員決定延期，不得當成下次作業。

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
| 5    | CLI Application             | `os.Args`、`flag/FlagSet`、stdout／stderr、Exit Code、`add/list/done/delete/search`、Help Command                         | **結案（剩餘補測延後）** |
| 6    | 擴充 Todo Domain            | `time.Time`、Custom Type、`const/iota`、驗證、排序、Priority、Due Date、Created Time、Filter                                | **下次開課起點**            |
| 7    | SQLite                      | `database/sql`、Query／QueryRow／Exec／Scan、SQLiteRepository                                                               | 未開始                     |
| 8    | SQL Transaction 與 Relation | Migration、Foreign Key、Transaction、1:N／N:M、Tags                                                                         | 未開始                     |
| 9    | REST API                    | `net/http`、Handler／ServeMux、JSON、HTTP Method／Status Code                                                               | 未開始                     |
| 10   | HTTP Testing 與 Middleware  | `httptest`、Logging、Request ID、Recovery、API Error Handling                                                               | 未開始                     |
| 11   | Goroutine／Channel          | Goroutine、Channel、Select、WaitGroup、Mutex、Context、Cancellation、Graceful Shutdown                                      | 未開始                     |
| 12   | 工程化                      | `cmd/`、`internal/`、Package Design、fmt／vet／test／race、Config、Structured Logging、Makefile、Dockerfile、GitHub Actions | 未開始                     |

---

## 七、跨次續課的重要提醒

- **唯一續課起點**：第 6 堂 — 擴充 Todo Domain。直接依第二節開課，先檢查最新 Domain 與 Service 程式碼。第 5 堂已依學員決定結案，不重做已回答的九題思考題或延期測試。
- **最新檔案優先**：2026-12-03 獨立提交的 `main.go` 已完成 Global Flags 與 Help 整合；`main_test.go` 已包含 18 筆新增整合測試。原 ZIP 較舊，若下次提供新檔，應核對並以新檔為準。
- **歷史決策不要重問**：Task 29 Command Struct 的取捨、Task 30 `parsePositiveID`／Clone／錯誤傳遞、Task 31 Shell 參數契約、`printTodos()` 共用、CQS、`t.TempDir()`、Wrapper；Task 32.1 Help 初始化順序、保留 `--help` 名稱、`io.Writer` 注入、Raw String Literal、獨立 Test Oracle、損壞 JSON 回歸測試、`t.Fatal`／`t.Error`；Task 33.1 AppOptions、旗標順序、Help Strict Validation、Flag Value／Presence、`flag.ErrHelp` 均已討論。
- **CLI 契約已整合**：`search`、`--help`、`--file` 皆可用；Help 是 Global Flag 而非 Command，不需 Repository／Service，不支援 `help`／`-h` 別名。
- **非阻擋改善不得變成新關卡**：搜尋前後 JSON 原始位元組比對、Help 測試端共用預期文字、`errors.Is`、`%q`、早期 NotFound stdout 補充斷言、Parser 變數命名及 Early Return 等。除非新提交實際發現問題，不得要求重做已驗收工作。
- **教學節奏**：從第 6 堂的新 Domain 需求及設計討論開始，一次一個小階段，不直接交付完整實作，不順手修改互動模式，不跳往 SQLite／REST API。第 5 堂剩餘補測與可選改善均延期，不是前置作業。
