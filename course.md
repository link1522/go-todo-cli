# Go Todo 專案實作課程｜教學規則與續課紀錄

> 最後整理：2027-01-02
> **目前進度：Task 6.2.1–6.2.11.3、Task 6.3.1、Task 6.3.2.1–6.3.2.11、Task 6.4 Sorting Design 及 Task 6.4.11 Priority Sorting 均已完成；Task 6.4 Sorting 持續進行。**
> **下次起點：第 6 堂 — Task 6.4.12 — DueDate Sorting（TDD Red）。後續課程與驗收固定使用 Go 1.23.2。**

本文件是跨對話續課的**唯一有效進度索引**。請以「下次上課」段落為最新指引；下方「已完成任務」是學習履歷，不是待辦清單。除非當次程式碼出現與新任務直接相關的問題，**不得要求重新完成第 1–5 堂已驗收或經學員同意延後的內容**。

------------------------------------------------------------------------

## 一、課程目標與使用方式

使用者以自己的 `todo-cli` 專案學習 Go：從 CLI、測試、Service 與 Repository，循序演進至 SQLite、REST API、Concurrency 和工程化的小型 Go Backend。目標不只是學語法，而是理解實際專案中**資料流、設計取捨、錯誤契約、測試與 Go 慣例**。

每次開課：

1.  先閱讀本文件的「下次上課」及「專案現況」，再檢查**本次提供的最新原始碼**，不得依過時 ZIP 猜測現況。
2.  若單獨上傳的程式檔比 ZIP 新，以**最新提交的檔案**為準；也可使用已整理的整合版 ZIP 作為基準，但仍須核對新檔案。
3.  每次只教一個合理大小的階段，按照「**問題 → 原因 → Go 概念 → 設計討論 → 學員實作 → Code Review → 驗收**」推進。
4.  先說明為什麼需要修改，再給任務、提示、函式簽章或部分 Skeleton；**不要直接交付整個任務的完整答案**。
5.  每階段完成後簡述學到了什麼、專案變化與下一步。已回答的思考題不要重問。

## 二、下次上課：第 6 堂 — Task 6.4.12 — DueDate Sorting（唯一有效的續課入口）

### 最新 checkpoint 與教學邊界

2027-01-02 checkpoint：Task 6.4 Sorting Design 已完成討論與定案；Task 6.4.11 Priority Sorting 已完成 TDD Red／Green／Refactor。下次直接從 **Task 6.4.12 — DueDate Sorting（TDD Red）** 開始，不重新討論已定案的排序行為、方向、Stable Sort、空值政策或責任分層。

後續固定以 Go 1.23.2 驗收；原始 `go.mod` 保持 `go 1.25.5`，不得為了驗收修改原始檔。若需要相容性驗收，只能在獨立暫存副本調整 module directive。

每次仍依「問題 → 原因 → Go 概念 → 設計／測試 → 學員實作 → Code Review → 驗收」推進。一次只處理一個合理大小的任務；先測試、再實作，不直接交付整個任務的完整答案。

### Task 6.4.12 — DueDate Sorting（TDD Red）

#### 目前程式狀態

- `todo/sorting.go` 已存在 `SortField`、`SortOrder`、`SortTodos()`，目前只支援 `SortFieldPriority`。
- 已有常數 `SortFieldPriority`、`SortOrderAsc`、`SortOrderDesc`。
- Priority 排序使用 `slices.Clone()` 保護輸入 Slice，並使用 `slices.SortStableFunc()`；無效欄位及方向會 Fail Fast 回傳 error。
- DueDate 尚未加入 `SortField` 常數，也尚未實作 Comparator。
- 本階段先新增測試，不修改 Production Code、Service、CLI 或 Storage。

#### 測試資料與預期結果

| ID | DueDate |
|---:|---|
| 1 | 2027-01-10 |
| 2 | 無（`Date("")`） |
| 3 | 2027-01-03 |
| 4 | 2027-01-05 |
| 5 | 2027-01-03 |
| 6 | 無（`Date("")`） |

- DueDate ASC：`3 → 5 → 4 → 1 → 2 → 6`
- DueDate DESC：`1 → 4 → 3 → 5 → 2 → 6`

#### 必須驗證的行為

1. ASC：日期由早到晚。
2. DESC：日期由晚到早。
3. 無 DueDate 不論 ASC／DESC 都排在最後（NULLS LAST）。
4. 相同 DueDate 保留原始相對順序：ID 3 必須在 ID 5 前。
5. 多筆空 DueDate 保留原始相對順序：ID 2 必須在 ID 6 前。
6. 排序不得修改輸入 Slice；測試應先用 `slices.Clone()` 保存 Snapshot，再比較。
7. 驗證輸出長度，再逐筆驗證 ID 順序，避免索引越界或漏項。

#### 學員實作任務

在 `todo/sorting_test.go` 新增：

```go
func TestSortTodos_DueDate(t *testing.T)
```

使用 Table-driven Tests，至少包含 ASC 與 DESC 兩個案例。測試呼叫可暫時使用 `SortField("due-date")`，因為 Production Code 尚未新增 DueDate 欄位常數；這是刻意讓測試進入 Red 的安排。

先執行：

```bash
gofmt -w todo/sorting_test.go
go test ./todo -run TestSortTodos_DueDate -count=1
```

預期因目前 `SortTodos()` 尚不支援 `due-date` 而回傳錯誤，形成預期 Red。提交測試檔後，先做 Test Code Review，確認 Test Oracle、Stable Sort、NULLS LAST 與輸入 Slice 不變的 Assertion 正確，再進入 Green。Green 階段才擴充 Production Code。

### 已定案的 Sorting Contract（不可重問）

- **View-only Sorting**：排序是 Query，只改變本次查詢結果順序，不修改 Service 內部資料或 JSON 儲存順序。
- 排序欄位：Priority、DueDate、CreatedAt。
- 排序方向：ASC、DESC；有指定欄位但未指定方向時預設 ASC。
- 未指定 `--sort` 時維持原始 Slice 順序，不排序。
- 所有排序使用 Stable Sort；相同排序值保留排序前的相對順序，不以 ID 作為 Tie-breaker。
- DueDate 為空時，不論 ASC／DESC 均排在最後。
- CreatedAt 為 `time.Time{}` 時視為最早時間：ASC 排最前、DESC 排最後；不補造時間、不 Migration、不修改舊 JSON。
- CLI Contract：`todo list --sort <field> --order <asc|desc>`；`--sort` 欄位為 `priority`、`due-date`、`created-at`；`--order` 必須搭配 `--sort`，無效欄位或方向回報錯誤。
- 責任分層：CLI 解析參數；Service 協調查詢及排序；Domain 提供比較與排序規則；Storage 不參與排序。
- Domain API 已採用 `SortTodos(todos []Todo, field SortField, order SortOrder) ([]Todo, error)`；Service 的 `ListSorted()` 是已討論的設計方向，尚未實作。
- Invalid SortField／SortOrder 採 Fail Fast，不默默套用預設值；錯誤時不得修改輸入 Slice。

### 已完成：Task 6.4.11 — Priority Sorting

- 已完成 TDD Red → Green → Refactor。
- `SortTodos()` 支援 Priority ASC／DESC。
- 使用 `slices.Clone()` 與 `slices.SortStableFunc()`。
- 已定義 `SortFieldPriority`、`SortOrderAsc`、`SortOrderDesc`。
- 測試涵蓋 ASC、DESC、相同 Priority 的穩定順序、輸入 Slice 不變、無效 SortField 與無效 SortOrder。
- Refactor 已改用 Named Constants，Production Code 與測試均已完成 Code Review。

### Task 6.3.2.11 — Due Date Display Design（已結案；2026-12-31）

#### 已定案設計（不得重問）

- 思考題 1：學員選方案 A — Suffix Display（行尾顯示），理由「簡單易用」。無日期的 Todo 維持原有輸出，日期附加在 Title 後，不採固定欄位或多行排版。
- 思考題 2：學員選方案 A — 一律顯示 DueDate，不依 Done 狀態隱藏；未提供其他理由。
- `printTodos(w io.Writer, todos []todo.Todo)` 共用 Display Contract：

```text
1. [ ] Learn Go
2. [x] Write Tests
3. [ ] Review Code (Due: 2027-01-10)
4. [x] Read Docs (Due: 2027-01-15)
```

- 空清單無輸出；多筆保持輸入順序；每筆恰好一個結尾換行；`list`、`search` 與舊互動模式共用格式。搜尋無結果仍輸出 `找不到任何項目\n`。Presentation Layer 不修改 Todo、不重複 Domain Validation、不改 Repository；過去日期也照常顯示。

#### 已完成實作與測試

| 階段 | 成果 |
|---|---|
| 6.3.2.11.1 TDD Red | 保留 `TestPrintTodos` 四筆舊案例，新增 single unfinished with due date、single done with due date、multiple todos with mixed due dates（涵蓋四種 Done／DueDate 組合）；課堂回報 4 PASS、3 預期 FAIL |
| 6.3.2.11.2 TDD Green | `printTodos()` 分別計算 status 與選填的 dueDate suffix，非空時 `fmt.Sprintf(" (Due: %s)", todo.DueDate)`，統一 `fmt.Fprintf(w, "%d. %s %s%s\n", todo.ID, status, todo.Title, dueDate)`；七筆 Subtests 通過，無需額外 Refactor |
| 6.3.2.11.3 CLI Integration Testing Design | 學員正確判斷假設 list 分支清空 DueDate，既有 `TestPrintTodos`、`TestRunCLI_List`、`TestRunAppWithPath_Add_WithDueDate` 仍會 PASS；理由只填 `1`，教師已檢討三條測試路徑與 Test Gap |
| 6.3.2.11.4 CLI Integration Tests | 新增 `TestRunAppWithPath_List_WithDueDate`、`TestRunAppWithPath_Search_WithDueDate`，以真實 JSON、`t.TempDir()`、`runAppWithPath()` 驗證 Exit Code 0、精確 stdout、空 stderr 與 `bytes.Equal` 檔案內容不變；Search 驗證篩選、ID 與日期保留 |
| 6.3.2.11.5 Final Regression Review | 課堂回報兩種局部 Mutation（list／search 分支清空 DueDate）均被對應測試偵測，2/2 killed；CLI 手動驗收 add／done／list／search／查無結果與檔案內容不變通過；本次文件更新重新驗證 Unit、Integration、Regression 與 vet，結果見下 |

**已學概念：** Display Contract、Backward Compatibility、Presentation Policy、Separation of Concerns、YAGNI、Zero Value、Defined Type 與 `%s`、TDD、Test Gap／Behavior Coverage、Supplementary Integration Testing、Mutation Testing、Byte-level Comparison。Bytes 不變只能證明前後內容一致，不能單獨證明完全沒有寫入操作。

**非阻擋改善（不要求重做）：** `dueDate` 區域變數可改名 `dueDateSuffix`；兩個 Integration Tests 的 `beforeDate` 是 `beforeData` 的命名筆誤。兩筆測試直接 `json.Marshal`／`os.WriteFile` 以保留原始 Bytes，未重用 `writeTestTodos()`，已接受為替代實作。

**本次文件更新實際驗收（2026-12-31）：** 以原始 ZIP 加上最新獨立 `main.go`、`main_test.go` 建立暫存專案，Go 1.23.2，僅副本 `go.mod` 改為 `go 1.23.0`。差異比對確認 Production Code 僅修改 `printTodos()`，測試僅新增三筆 Subtests 及兩個 Integration Tests，既有測試保留。

- `go test -count=1 -run '^(TestPrintTodos|TestRunAppWithPath_(List|Search)_WithDueDate)$' -v`：7/7 Subtests、2/2 Integration Tests PASS。
- `go test -count=1 ./...`：`todo-cli` 0.039s、`todo-cli/storage` 0.008s、`todo-cli/todo` 0.011s，全部 PASS。
- `go vet ./...`：通過，無診斷輸出。
- `gofmt -l main.go main_test.go`：無輸出。`gofmt -l .` 仍列出歷史檔案 `todo/repository.go`、`todo/stats.go`、`todo/stats_test.go`，非阻擋，不順手修正。
- Red、Mutation Testing 與手動 CLI 驗收為課堂回報，本次文件更新未重新執行這三項。未使用 Go 1.25.5 驗收；原始 ZIP、Go 程式及原始 `go.mod` 未修改，本次只輸出 course.md。

**結案邊界：** Task 6.3.2.11 與 Task 6.3.2 整體正式結案。下次直接進入 Task 6.4 — Sorting Design；不重做日期基礎功能或顯示設計。

### Task 6.3.2.10 — Due Date 建立介面設計（已結案；2026-12-30）

#### 已定案設計（不得重問）

- 學員選方案 A：建立時選擇性設定日期，理由是簡單順手；不採獨立 set-due 或兩者並行。標準語法為 `todo add "Title" [--due <date>]`，學員選擇 Title 在前、`--due` 在後；不擴充其他排列或等號語法。
- A1：Constructor 直接接收 `dueDate Date`，先以簡單為主，不使用 Options Struct 或 variadic。S1：Service 的 Add 與 AddAndSave 均接收相同的日期參數。
- `CLICommand` 新增獨立 `DueDate todo.Date`，不混入 `Args`。`--due` 是 Command-specific Flag；`--file`、`--help` 仍是 Global Flags。
- 不給 `--due` 時使用空字串 Zero Value；明確提供空字串（含全空白）則拒絕（學員選 B）。缺值：`add missing due date`；空值：`add empty due date`；多餘參數／未知第三參數：`too many arguments`。非空日期原樣轉型，由 Domain 驗證日期內容，不在 Parser 重複實作 `IsValid()`。
- `runInteractive()` 不支援新的日期旗標，沿用原本 SplitN 及 Title 行為，呼叫 `AddTodo(..., "")`。獨立日期更新命令未實作。

#### 最新 API 與資料流

```go
func NewTodo(id int, title string, dueDate Date) (Todo, error)
func AddTodo(todos []Todo, title string, id int, dueDate Date) ([]Todo, error)
func (s *Service) Add(title string, dueDate Date) (Todo, error)
func (s *Service) AddAndSave(title string, dueDate Date) (Todo, error)
```

`parseAppOptions` → `parseCommand` → `CLICommand.DueDate` → `runCLI` → `Service.AddAndSave` → `NewTodo` → `Todo.Validate` → JSON Repository。保留 Validation Before Side Effects、`%w` 錯誤鏈、Commit After Save。合法輸入可與 `--file` 搭配；非法日期回報 `create todo failed: invalid todo: due_date: invalid date`，CLI Exit Code 1，stdout 空，不 Save。未設定日期的舊 add 用法仍可使用。

#### 已完成實作與測試

| 階段 | 成果 |
|---|---|
| CLICommand／Parser | DueDate 欄位、合法日期及零值、缺值、空值、多餘參數測試；Red 後 Green |
| Domain Constructor／AddTodo | API 遷移、初始化日期、合法／非法日期、保留原始 FieldError.Value 的 Date Dynamic Type、失敗不修改 Slice |
| Service API | Add／AddAndSave 傳值、成功回傳與 Service／Repository 狀態、非法日期、errors.Is／As、驗證失敗 saveCalls == 0 |
| Service Success Path | `TestTodoService_Add_WithDueDate` 驗證回傳 Todo 與 List 完整資料 |
| CLI Success Path | `TestRunAppWithPath_Add_WithDueDate`：真實 JSON、Exit Code 0、精確 stdout、空 stderr、原資料不變、新資料 DueDate 與非零 CreatedAt；已重用 Test Helpers |
| CLI Failure Path | `TestRunAppWithPath_Add_InvalidDueDate`：Exit Code 1、空 stdout、精確 stderr、`bytes.Equal` 驗證原始檔案內容不變；已補 os.WriteFile error handling |
| Help | `usage`／獨立 `expectedHelp` 更新 add 語法、日期格式、位置、範例；`TestPrintHelp`／`TestRunApp_Help` 通過；未提供獨立 Red 執行紀錄 |
| Final Regression | 全專案測試、vet、修改檔案格式通過；保留歷史格式問題 |

**已學概念：** Command-specific vs Global Flag、Defined Type 轉型、Go 不支援 Default Parameter、API Migration、Zero Value、TDD／Regression Test、Unit vs Integration Test、`t.Fatal` vs `t.Error`、Semantic vs Byte-Level Comparison、Test Helper、Error Handling、獨立 Test Oracle。Bytes 不變不能單獨證明沒有寫入，Service 的 `saveCalls == 0` 補足此測試目的。

**本次文件更新實際驗收（2026-12-30）：** 原始 `go-todo-cli.zip` 的專案基準，加上最新六個獨立提交 `main.go`、`main_test.go`、`todo/todo.go`、`todo/todo_test.go`、`todo/service.go`、`todo/service_test.go`。以 Go 1.23.2 暫存副本（僅副本 go.mod 為 1.23.0）重新執行：

- `go test -count=1 ./...`：`todo-cli` 0.109s、`todo-cli/storage` 0.012s、`todo-cli/todo` 0.011s，全部 PASS。
- `go vet ./...`：通過，無診斷輸出。
- `gofmt -l` 六個最新提交檔案：無輸出；`gofmt -l .` 仍列出歷史檔案 `todo/repository.go`、`todo/stats.go`、`todo/stats_test.go`，非阻擋，不順手修正。
- 前次課堂已回報 CLI 手動回歸驗收通過（含無日期、合法／過去／非法日期、缺值／空值、自訂檔案、完成後日期保留、空日期 JSON 欄位省略）；本次文件更新未重跑手動 CLI 操作。
- `todo/todo_test.go` 的 DueDate Assertion 訊息仍寫 `expected Title`，為既有非阻擋改善；不要求重做。原始 ZIP、Go 程式、原始 go.mod 未修改；本次只輸出 course.md。

**歷史結案邊界：** Task 6.3.2.10 正式結案；當時續課 Task 6.3.2.11，已於 2026-12-31 結案，Task 6.3.2 整體亦已完成。

### Task 6.3.2.1–6.3.2.9 — Due Date Domain & Persistence（已結案；2026-12-28）

#### 已定案的設計決策（不得重問）

- DueDate 為 Optional、僅供參考及顯示的截止日期，不影響 Todo 完成狀態；不設定日期仍是合法 Todo。
- Date Only，預期格式 `YYYY-MM-DD`，不包含時間、時區，不以現在時間判斷日期合法性。允許過去日期；逾期狀態與日期合法性分離。
- 使用 Go Defined Type `type Date string`（非 alias、非 pointer），以空字串 Zero Value 表示未設定，保留 `Todo` 的可比較性。
- `DueDate Date` 使用 JSON Tag `json:"due_date,omitempty"`。有值輸出 JSON String；未設定則省略欄位。舊 JSON 沒有 `due_date`，解碼到新的零值 Todo 時仍為空字串，不做 Migration、不補造日期。
- `Date.IsValid() bool` 驗證日期本身；空字串回傳 false。Optionality 由 `Todo.Validate()` 負責，不由 `Date.IsValid()` 特判空字串為合法。
- `Todo.Validate()` 保持唯讀、Collect All Errors；非空且非法時 append `FieldError{Field: "due_date", Value: todo.DueDate, Reason: "invalid date"}`，順序為 ID → Title → Priority → DueDate。沿用 `ValidationError`／`ErrInvalidTodo` 錯誤鏈。

#### 已完成實作與子任務

| 子任務 | 內容與狀態 |
|---|---|
| 6.3.2.1–6.3.2.5 | Optionality、Date Only、過去日期、JSON 契約、Defined Type／Value Type 等設計已定案 |
| 6.3.2.6 | `Todo.DueDate` 與 `type Date string` 已實作 |
| 6.3.2.7 | `Date.IsValid()` 與 7 筆 Table-driven Tests 已驗收 |
| 6.3.2.8 | `Todo.Validate()` 整合（Red／Green），4 筆日期案例含 `PastDueDateAllowed` 已驗收 |
| 6.3.2.9.1 | Marshal Tests：有值、空值省略、實際 JSON 字串內容已驗收 |
| 6.3.2.9.2 | Unmarshal Tests：WithDueDate／LegacyWithoutDueDate，子測試名稱修正已驗收 |
| 6.3.2.9.3 | `TestJSONRepository_DueDateRoundTrip`，並重用既有 Legacy JSON Test，已驗收 |
| 6.3.2.9.4.1 | Load Invalid DueDate：第三筆 Todo（Index 2）新增非法日期與預期錯誤，已驗收 |
| 6.3.2.9.4.2 | Save Invalid DueDate：ExistingFile／MissingFile 兩種情境，保留檔案安全斷言，已驗收 |
| 6.3.2.10 | Due Date 建立介面設計：已於 2026-12-30 結案，詳上節 |

- `todo/todo.go`：`Date.IsValid()` 使用 `time.Parse("2006-01-02", string(d))`，回傳 `err == nil`；`Todo.Validate()` 使用短路求值 `if todo.DueDate != "" && !todo.DueDate.IsValid()`，沿用既有 `fieldErrors` 聚合流程。當時 `NewTodo()` 簽章不變，仍設 CreatedAt、PriorityLow，DueDate 預設空字串；Task 6.3.2.10 已遷移為顯式日期參數。
- `todo/todo_test.go`：`TestDate_Validation` 涵蓋合法日期、空值、非法月份／日期、合法與非法閏日、斜線格式；`TestTodo_Validate` 原 12 筆之外新增 EmptyDueDate、ValidDueDate、InvalidDueDate、PastDueDateAllowed（`2000-02-20`）。非法案例值為 `Date("2027-02-29")`。保留完整 Error Contract 與 Non-Mutation Assertions。
- `todo/sorting.go`：2027-01-02 最新獨立提交：定義 `SortField`、`SortOrder`、`SortFieldPriority`、`SortOrderAsc`、`SortOrderDesc`；`SortTodos()` 目前只支援 Priority，先驗證欄位及方向，再 Clone 輸入 Slice 並以 Stable Sort 排序；DueDate／CreatedAt 尚未實作。
- `todo/sorting_test.go`：2027-01-02 最新獨立提交：涵蓋 Priority ASC／DESC、穩定順序、輸入 Slice 不變及無效參數；下一步新增 DueDate 測試。
- `TestTodo_MarshalJSON` 使用 `map[string]json.RawMessage` 驗證 Key Presence，對有值案例再解碼為 string 比對 `2027-01-10`；`TestTodo_UnmarshalJSON` 用獨立 JSON Fixture 與新的零值 `Todo`，比較 `Date` 值。
- `storage/JSONRepository_test.go`：`TestJSONRepository_DueDateRoundTrip` 使用 `t.TempDir()`、`filepath.Join()`、Save／Load、`slices.Equal()` 比對完整 Todo；`TestJSONRepository_LoadLegacyJSON` 原有完整 Struct 比較同時保護 DueDate／CreatedAt Zero Value。
- `TestJSONRepository_LoadInvalidTodos`、`TestJSONRepository_SaveInvalidTodos_ExistingFile`、`TestJSONRepository_SaveInvalidTodos_MissingFile`：皆新增 Index 2 的 `due_date` FieldError，Value 為 `todo.Date("2027-02-29")`，保留 Index 1／3 的既有錯誤。每個集合預期 3 筆 Indexed Errors、5 筆 Field Errors。重用 `assertCollectionValidationError()`，保留 ExistingFile 的 `bytes.Equal()` 與 MissingFile 的 `os.Stat()`／`errors.Is(err, os.ErrNotExist)`。
- 本階段不需要自訂 `MarshalJSON()`／`UnmarshalJSON()`，亦無須修改 `JSONRepository.go` 或 `validation.go`。Repository 透過 `ValidateTodoCollection()` 重用 `Todo.Validate()`；單獨 `json.Unmarshal()` 不會自動執行 Domain Validation。

**已學概念：** Defined Type、Underlying Type、Optionality、Zero Value、Short-circuit Evaluation、TDD Red／Green、JSON Key Presence 與 Value Assertion、Backward Compatibility、Round Trip、Single Source of Truth、Separation of Concerns、DRY、Validation Before Side Effects。Save 驗證失敗不改寫既有檔案、不建立新檔案，不等於 Atomic Write 或 I/O failure atomicity。

**歷史文件更新的實際驗收（2026-12-28）：** 以原 `go-todo-cli.zip` 為基準，覆蓋最新獨立提交的 `todo/todo.go`、`todo/todo_test.go`、`storage/JSONRepository_test.go`，於獨立暫存副本使用 Go 1.23.2（僅副本 `go.mod` 改為 `go 1.23.0`）。

- `go test -count=1 ./...`：`todo-cli` 0.023s、`todo-cli/storage` 0.006s、`todo-cli/todo` 0.005s，全部 PASS。
- `go vet ./...`：通過，無診斷輸出。
- `gofmt -l todo/todo.go todo/todo_test.go storage/JSONRepository_test.go`：無輸出，三個本階段修改檔案格式通過。
- `gofmt -l .`：列出既有 `todo/repository.go`、`todo/stats.go`、`todo/stats_test.go` 三個未修改檔案；全專案格式尚非完全通過，屬非阻擋項目，未順手修改。
- 原始 ZIP、Go 原始碼、原始 `go.mod` 均未修改，Go 1.25.5 未執行驗收；本次僅輸出更新版 `course.md`。

**歷史結案邊界：** Due Date 的 Domain、Serialization、Persistence 已於 2026-12-28 結案；CLI 建立介面已於 2026-12-30 的 Task 6.3.2.10 結案。更新日期命令未實作，不重做已驗收測試。

### Task 6.2.11 — Integration & Regression Tests（已結案）

| 子任務 | 主題 | 狀態 |
|---|---|---|
| 6.2.11.1 | Repository Compatibility Tests | 已結案（5/5） |
| 6.2.11.2.1 | Invalid Persisted Data — Read Operations | 已結案 |
| 6.2.11.2.2 | Invalid Persisted Data — Write Operations | 已結案 |
| 6.2.11.2.3 | Valid Data — Successful Operations | 已結案 |
| 6.2.11.3 | Final Regression Review | 已結案（Go 1.23.2） |

#### Task 6.2.11.3 — Final Regression Review（已完成；2026-12-27）

**目標與驗收：** 在同一份最新專案狀態下，確認 Repository Compatibility、Invalid Persisted Data、Valid Data Integration Tests 及既有測試均可通過。使用者明確同意以 Go 1.23.2 作為後續課程驗收 Toolchain。

**實際驗收基準：** 原始 `go.zip` 加上本次及前次最新獨立上傳的 `todo.go`、`todo_test.go`、`service_test.go`、`main_test.go`；最新獨立檔案覆蓋 ZIP 內對應舊版。測試在獨立暫存副本執行，副本的 `go.mod` 宣告調整為 `go 1.23.0`；原始 ZIP 與原始 `go.mod` 未修改。

**驗收結果：**

- `gofmt -l .`：無輸出，所有 Go 檔案格式檢查通過。
- `go test -count=1 ./...`：`todo-cli`、`todo-cli/storage`、`todo-cli/todo` 三個 Package 全部 PASS。
- `go vet ./...`：通過，無診斷輸出。
- 測試覆蓋核對：Repository Compatibility、Invalid Persisted Data（Read／Write）、Valid Data（Done／Delete），以及既有 List／Add／Search Integration Tests 均已存在。

Task 6.2.11.3 正式結案；不重做前述 Integration Tests，也不因 Go 1.25.5 無法下載而阻擋後續課程。

### Task 6.3.1 — CreatedAt Implementation（已完成；2026-12-27）

#### 已定案的設計決策（不得重問）

學員選擇方案 A：使用 `time.Time` 的 Zero Value 保留舊資料「沒有建立時間紀錄」的狀態，成本最低，不進行 Migration，也不替舊資料偽造現在時間。學員接受舊資料重新 Save 時，因 JSON Tag 沒有 `omitempty`，零值會序列化為 `0001-01-01T00:00:00Z`。

- 新增 Todo：`NewTodo()` 使用 `time.Now()` 設定 `CreatedAt`。
- 舊 JSON 缺少 `created_at`：Unmarshal 後保留 `time.Time{}`。
- 手動建立 Todo 未指定時間：保留 Zero Value。
- `Todo.Validate()`：不驗證 `CreatedAt`。
- 不執行 Data Migration；舊資料的 Zero Value 代表沒有時間紀錄，不是真實可追溯的建立時間。學員希望未來排序時將這類資料視為最早項目，實際排序規則留待 Sorting 任務定義。

#### 已完成實作與測試

- `todo/todo.go`：新增 `CreatedAt time.Time`，JSON Tag 為 `json:"created_at"`；`NewTodo()` 設定 `CreatedAt: time.Now()`。其他 Validation 規則不變。
- `todo/todo_test.go`：新增 `TestNewTodo_CreatedAt`，以 `before`／`after` 時間區間驗證；`TestNewTodo_Validation` 對成功案例先確認 CreatedAt 非零，再將比較副本的 CreatedAt 還原為 Zero Value，比對其餘穩定欄位；失敗案例仍驗證回傳 `Todo{}`。
- `todo/service_test.go`：驗證 Service Add／AddAndSave 後 CreatedAt 非零，並確認資料經 Repository 後仍保留時間；`Load()` 錯誤會先檢查再使用資料。
- `main_test.go`：驗證 CLI Add 與 File Isolation 的新增 Todo 有 CreatedAt，並在比較其餘欄位時只正規化新增項目的時間。
- `storage/JSONRepository_test.go` 的 `TestJSONRepository_LoadLegacyJSON` 使用缺少 `created_at` 的舊 JSON Fixture；Expected Todo 未指定 CreatedAt，因此 `slices.Equal()` 亦驗證舊資料解碼後保留 Zero Value。

**Code Review：通過。** 非阻擋改善：在測試中要將 Repository Slice 的 CreatedAt 暫時清零以進行比較時，可先 `slices.Clone()`，避免直接修改 Fake Repository 持有的 Slice。此為測試隔離／Mutation 的品質改善，不是結案阻擋項目，不要求重做已通過測試。

**最終驗收：** Go 1.23.2 暫存副本執行 `gofmt -l .`（無輸出）、`go test -count=1 ./...`（三個 Package 全部 PASS）、`go vet ./...`（通過）。原始 `go.mod` 仍為 `go 1.25.5`，未修改；後續課程依學員決定使用 Go 1.23.2。

### Task 6.2.9 — Service Validation（已完成；設計、實作與初始化邊界測試均結案）

#### 已回答的三題設計決策（不得重問）

**思考題 1 — Service Constructor Contract：選 A，Trust Caller。**

- `NewService(initial []Todo) *Service` 保留原函式簽章；GoDoc 已註明 `initial must contain only valid Todos.`，由 Caller 保證初始集合合法。
- 此選擇只適用於 `NewService()` 的直接呼叫契約；因 Todo 欄位仍是 Exported Fields，這是文件化的前置條件，不是 Go 型別系統強制的保證。
- `NewServiceWithRepository()` 的資料來自 `repo.Load()`，不能假設外部 Repository 已驗證，因此由 Service 在載入後驗證。
- 不採靜默過濾非法資料，以免造成資料遺失或讓使用者誤以為資料完整。

**思考題 2 — Collection Validation：選 B，Collect All Errors。**

- 完整遍歷集合，收集所有非法 Todo，保留原始 Slice Index 與每筆 Todo 的全部 FieldErrors。
- 對正常的 `*ValidationError` 持續收集；只有違反 `Todo.Validate()` 回傳契約的非預期錯誤才 Fail Fast。

**思考題 3 — Error Context：選 C，使用精簡的自訂聚合型別。**

- `IndexedTodoValidationError{Index int, Err *ValidationError}` 保留原始 0-based Index 與單筆錯誤。
- `CollectionValidationError{Errors []IndexedTodoValidationError}` 聚合多筆 Todo 的驗證錯誤。
- `Error()` 產生包含 Index 的可讀訊息；`Unwrap() []error` 保留所有底層錯誤，使 `errors.Is()`／`errors.As()` 可沿 Error Tree 查找。
- 不建立通用 Error Framework，不重複實作 Domain 欄位規則。

#### 已完成的實作與 Code Review

1. **`NewService()` 契約確認**：保留 `func NewService(initial []Todo) *Service`，GoDoc 註明 Caller 必須提供合法 Todo。已檢查目前正式程式初始化路徑，正式程式使用 `NewServiceWithRepository()`；既有 `NewService()` 呼叫位於測試。
2. **`CollectionValidationError`**：已新增上述兩個型別，完成 `Error()` 與 `Unwrap() []error`。錯誤訊息明確使用 `index N`，避免與 Todo ID 混淆；空 Errors 時 `Unwrap()` 回傳 nil。建構契約要求每個 `Err` 非 nil。
3. **`validateTodoCollection(todos []Todo) error`**：逐筆呼叫 `Todo.Validate()`，收集所有 `*ValidationError` 並保留原始 Index；無錯誤時回傳真正的 nil。若錯誤無法轉成 `*ValidationError`，以 Index 與 `%w` 回傳非預期錯誤；若 `errors.As()` 得到 nil `*ValidationError`，回傳明確錯誤，避免靜默吞錯。
4. **`NewServiceWithRepository()`**：依序檢查 nil Repository、呼叫 `Load()`、執行 `validateTodoCollection()`、驗證成功後才 `slices.Clone()` 並建立 Service。驗證錯誤以 `fmt.Errorf("validate repository todos: %w", err)` 加入上下文並保留 Error Chain；失敗時回傳 `nil, err`，不建立部分 Service。
5. **Code Review**：上述型別、Error Chain、Collect All Errors、錯誤順序、Typed Nil 防護、Validation-before-Clone 與 Constructor 整合均已 Review 通過。最新 `service.go` 已上傳並整合至更新版 ZIP。

#### 已完成的測試與 Review

`TestNewServiceWithRepository_MultipleInvalidTodos` 已新增並通過 Code Review，涵蓋：

- Repository 載入含兩筆非法 Todo 的集合，Constructor 回傳 nil Service 與錯誤。
- `errors.Is(err, ErrInvalidTodo)` 成立。
- `errors.As(err, &collectionValidationError)` 可取得 `*CollectionValidationError`。
- 收集兩筆錯誤，保留 Index 1、3 與原始順序。
- Index 1 的 Todo 同時包含 ID 與 Title 兩個 FieldErrors；Index 3 包含 ID FieldError。
- 確認每筆 `IndexedTodoValidationError.Err` 非 nil，並比對完整 FieldErrors。

最新 `service_test.go` 已整合至本次上傳的專案 ZIP。所有 Service 初始化邊界測試均已完成 Code Review；Go 1.23.2 暫存副本的完整測試、`go vet` 與 `gofmt` 結果記錄於本節最終驗收及第四節最近一次驗收。原專案 Go 1.25.5 尚未驗收。

#### Task 6.2.9 最終驗收與結案

以下初始化邊界測試均已完成並通過 Code Review：

1. **`TestNewServiceWithRepository_EmptyTodos`**：使用空的非 nil Slice，驗證 Constructor 成功、Service 非 nil，且 `service.List()` 長度為 0。
2. **`TestTodoService_WithRepoLoadFailed`**：驗證 Load 失敗時 Service 為 nil，且 `errors.Is(err, loadErr)` 可辨識原始錯誤。
3. **`TestNewServiceWithRepository_Ownership`**：Constructor 成功後修改 Repository 原始 Slice，Service 內資料仍保持不變。此測試與 `TestTodoService_ModifyLoadedTodos` 不同；後者測試的是 `List()` 回傳副本與 Service 內部資料的隔離。
4. **`TestNewServiceWithRepository_MultipleInvalidTodos`**：驗證多筆非法資料的完整錯誤集合、原始 Index、FieldErrors、`errors.Is`／`errors.As`，並確認 `fakeRepo.saveCalls == 0`。

**最終驗收結果（2026-12-20）**：在 Go 1.23.2 暫存副本執行 `go test -count=1 ./...`，`todo-cli`、`todo-cli/storage`、`todo-cli/todo` 三個 Package 全部通過；`go vet ./...` 通過；全專案 `gofmt -l` 無輸出。暫存副本僅將 `go.mod` 的 Go 版本調整為 1.23.2；原始專案仍宣告 Go 1.25.5，尚未以 Go 1.25.5 Toolchain 驗收。

Task 6.2.9 正式結案；後續 Task 6.2.10 與 Task 6.2.11.1–6.2.11.3 亦已全部完成。現已完成 Task 6.3.2.1–6.3.2.11，續課 Task 6.4.12 DueDate Sorting；不得提前跳到 SQLite／REST API。

### Task 6.2.10 — Repository Validation（已完成；2026-12-22 結案）

#### 本階段的責任邊界

- `Todo.Validate()` 是 Domain 規則的單一來源；Repository 不得重新複製 ID、Title、Priority 等欄位規則。
- `Service.NewServiceWithRepository()` 已驗證 Repository 載入資料，但 JSONRepository 本身仍是持久化邊界。Repository 也可能被其他呼叫端直接使用，因此不能只依賴 Service 的驗證。
- `JSONRepository.Load()` 應先完成 JSON Decode，再驗證解碼後的 Todo 集合；必須區分 JSON 語法錯誤與 JSON 語法正確、但 Domain 資料非法的錯誤。
- `JSONRepository.Save()` 應在 Marshal／WriteFile 前驗證整個 Todo 集合；非法資料不得寫入或覆蓋既有檔案。
- 維持既有相容性：檔案不存在時 `Load()` 回傳空集合與 nil error；JSON Parse Error 保留原本錯誤鏈；舊 JSON 缺少 `priority` 欄位時，解碼後的 Zero Value `PriorityLow`（0）仍須視為合法，不做不必要的 Migration。

#### Task 6.2.10.1 — Load Validation（已完成；2026-12-21 結案）

**Red Test 與 Code Review**：已完成 `TestJSONRepository_LoadInvalidTodos`，使用 `t.TempDir()`、`filepath.Join()`、`os.WriteFile()` 建立語法合法但 Domain 資料非法的 JSON，直接呼叫 `Load()`。測試確認 `errors.Is(err, todo.ErrInvalidTodo)`、`errors.As()` 取得非 nil `*todo.CollectionValidationError`、兩筆錯誤原始 Index 1、3，以及完整 FieldErrors（Index 1：ID 0、Title 三個空格、`todo.Priority(99)`；Index 3：ID -1）。已修正 Fixture 寫入錯誤處理、Fatal Assertion 防止 nil 解參照、三個 Expected Value 錯誤與 Dynamic Type；目前 `slices.Equal()` 適用於這些可比較的 Value 型別。Red 階段曾回報因 `Load()` 回傳 nil error 而預期失敗。

**設計決策（不得重問）**：學員選方案 B，Export 集合驗證函式並移至 `todo/validation.go`，理由為職責分離及 Repository／Service 重用。已討論 Package 而非 File 是可見性邊界、Imports 屬於 File Block、規則／流程／執行時機分離、DRY 與 Defense in Depth。

**Green 與重構**：將 `IndexedTodoValidationError`、`CollectionValidationError`、`Error()`、`Unwrap() []error`、原 `validateTodoCollection()` 搬至 `todo/validation.go`，Export 為 `ValidateTodoCollection(todos []Todo) error` 並補 GoDoc；保留 Collect All Errors、原始 Index、Typed Nil 防護及非預期錯誤 Fail Fast。單筆 Todo 的驗證及錯誤型別仍在 `todo.go`。`NewServiceWithRepository()` 改用新函式且保留原有驗證。`JSONRepository.Load()` 於 JSON Unmarshal 成功後呼叫 `todo.ValidateTodoCollection(todos)`，失敗回傳 `nil, fmt.Errorf("validate %s failed: %w", r.path, err)`，保留 Error Chain 與檔案路徑。缺檔、Parse Error 與 Priority Zero Value 行為不變；當時 `Save()` 尚未修改，已於後續 Task 6.2.10.2 完成。

**已回答思考題（不得重問）**：

- 學員正確辨識錯誤 Expected Value 是 Test Bug；已補充 Test Oracle Independence 與 Correctness 是不同條件。
- 學員指出非法 Todo 能被偵測；已補充現有測試未斷言 Error Context，所以缺少路徑仍可能通過。測試通過不代表所有行為契約均已覆蓋。
- 學員選完整錯誤字串比對以確認資訊正確；已討論 Test Coupling，若只要求操作及路徑，使用 `strings.Contains()`／`strings.HasPrefix()` 較合適，語意與型別仍使用 `errors.Is()`／`errors.As()`；完整字串比對適用於文字本身就是契約的情境。Error Context 額外 Assertion 為知識點，不是結案條件。

**結案驗收**：最新獨立提交已確認 GoDoc 與 `r.path` 修正。前次課堂回報 Go 1.23.2 暫存副本的指定測試、三個 Package Regression Tests、`go vet ./...` 與本階段檔案 `gofmt` 通過；原始 Go 1.25.5 尚未驗收。本次更新文件未重跑測試。Task 6.2.10.1 已結案，不再要求重做。

#### Task 6.2.10.2 — Save Validation（已完成；2026-12-22 結案）

**目標與契約**：Validation Before Side Effects、Persistence Integrity、驗證失敗情境的 Failure Atomicity、State Verification、Semantic vs. Byte Comparison。當 `Save()` 因 Domain Validation 失敗，既有檔案原始內容必須不變；原本缺檔則不得建立新檔。這不是完整 Atomic Write 保證，I/O 中途失敗、崩潰、斷電、交易與原子寫檔留待後續。

**Red Tests 與 Code Review（已完成）**：

- `TestJSONRepository_SaveInvalidTodos_ExistingFile` 使用 `t.TempDir()`、合法且有縮排的原始 JSON（ID 10、Title `Existing todo`、Done true、Priority 2），直接呼叫 `Save()` 儲存非法集合。確認 `ErrInvalidTodo`、`CollectionValidationError`、原始 Index 1、3、完整 FieldErrors 與順序；重新讀檔，以 `bytes.Equal()` 比對原始位元組。
- `TestJSONRepository_SaveInvalidTodos_MissingFile` 使用獨立暫存路徑及相同非法集合，確認完整 Error Contract，並以 `os.Stat()` 及 `errors.Is(err, os.ErrNotExist)` 驗證檔案未建立。
- 非法 Fixture：`{ID: 1, Title: "Learn Go"}`、`{ID: 0, Title: "   ", Priority: todo.Priority(99)}`、`{ID: 3, Title: "Write tests"}`、`{ID: -1, Title: "Read documentation"}`。預期 Index 1 有 ID／Title／Priority 三筆錯誤，Index 3 有 ID 錯誤。
- 首次 Review 發現 `errors.As()`／nil guard 使用 Non-fatal Assertion 可能導致 nil dereference；第二次提交已改 nil guard 為 `t.Fatal()`，通過 Review，並使用 `%q` 改善 Byte Comparison 診斷。Red 階段課堂回報兩筆因 `Save()` 回傳 nil error 而預期失敗；Fatal Assertion 使後續狀態檢查未執行，需在 Green 驗收。

**Green（已完成）**：最新 `storage/JSONRepository.go` 的 `Save()` 於 `json.Marshal()` 前呼叫 `todo.ValidateTodoCollection(todos)`，失敗立即 `return fmt.Errorf("validate %s failed: %w", r.path, err)`；保留原 Marshal／WriteFile Error Handling，不新增 Domain 規則。與 Load 共用集合驗證，保留 Error Chain、路徑 Context、Collect All Errors 與合法資料行為。

**Refactor（已完成）**：學員選方案 B，建立參數化 `assertCollectionValidationError(t *testing.T, err error, want []todo.IndexedTodoValidationError)`。使用 `t.Helper()`、`errors.Is()`、`errors.As()`、Fatal nil／長度 guard、迴圈逐筆比較 Index 與 `slices.Equal()` 比對內部 FieldErrors。三個 Load／Save 測試各自定義獨立 Expected Values，保留檔案內容與存在性 Assertions。最新提交已修正 `errors.As()` 失敗時使用 `t.Fatalf()`。未額外抽取 Fixture，未修改正式程式碼。

**已回答思考題（不得重問）**：

- Red Q1／Q2：先寫檔再驗證不符合 Failure Contract；即使錯誤正確，非法資料仍可能寫入。學員指出狀態 Assertion 可偵測；已補充既有檔案使用 `bytes.Equal()`、缺檔使用 `errors.Is(statErr, os.ErrNotExist)`。Byte Comparison 只能證明最終內容相同，不能單獨證明期間從未寫入。
- Green Q1：先 Marshal 再 Validate、最後 WriteFile，現有測試仍可能通過；學員指出先驗證可避免無效序列化成本，已補充 Error Precedence。
- Green Q2：Service／Repository 各自驗證邊界不違反 DRY；規則集中，驗證時機分散（Defense in Depth）。
- Refactor Q1：選 B，以參數傳入 `want`，封裝完整 Collection Error Assertions；已討論重用性、可讀性、Over-abstraction、Pointer Identity vs. Data Equality。
- Refactor Q2：選 B，`t.Fatal()` 中止目前測試；已更正其機制不是錯誤向外傳遞，而是 `t.FailNow()` 呼叫 `runtime.Goexit()`，結束當前測試 Goroutine 並執行 defer；`t.Helper()` 只影響錯誤位置回報。

**非阻擋改善（不得作為續課前置條件）**：將各 Test Function 的 `err == nil` 檢查移入 Helper、增加 `wantIndexedErr.Err` nil guard、在迴圈診斷訊息加入 Index。現有呼叫端的 Expected Values 均非 nil，Final Code Review 已通過。

**結案驗收（歷史課堂回報）**：Go 1.23.2 暫存副本中，三個指定 Load／Save 測試、`go test -count=1 ./...` 三個 Package、`go vet ./...` 與兩個相關 Repository 檔案的 `gofmt` 檢查均回報通過。本次文件更新已核對最新獨立提交，未重新執行上述測試；原始 Go 1.25.5 尚未驗收。Task 6.2.10 正式結案，依學員指定下次進入 Task 6.2.11。

### Task 6.2.8 — Constructor Validation Design（已完成；歷史決策與驗收紀錄）

#### 設計思考題（已作答，不重問）

- Constructor Responsibility：學員選 B（Validated Constructor），由 Todo 負責驗證，Caller 決定錯誤處理；非法輸入是可預期失敗，不採 panic。已補充 panic 可被 defer/recover 處理，不是必然終止整個程序。
- Return Type：學員確認 B1 `NewTodo(id int, title string) (Todo, error)`；保留 `[]Todo` 與值語意，減少 Pointer Aliasing。失敗回傳 `Todo{}, err`（方案 A），不交付非法候選物件；忽略 error 仍可能誤用 Zero Value。
- Invariant Enforcement：學員指出 Constructor 無法保障物件全生命週期合法，提出 private fields 與方法控制修改。已討論 Go package-level visibility、Zero Value、JSON 對 unexported fields 的限制；本階段保留 Exported Fields，後續以 Service／Repository 信任邊界防護。
- Change Impact Analysis：`AddTodo()` 失敗回傳原始 `todos, err`，與 `DeleteTodo()` 契約一致。學員選擇先 Validation 再 Clone（避免無效輸入造成 O(n) 複製）、Service 使用 `%w` 增加操作上下文並保留 Error Chain；直接傳遞原始 error 也能使用 Is／As。Spy 的 `saveCalls++` 放在 Save 入口，包含失敗呼叫，不能只記錄成功。

#### 已完成的實作契約（Task 6.2.8 當時簽章；最新 API 以 Task 6.3.2.10 為準）

```go
func NewTodo(id int, title string) (Todo, error)
func AddTodo(todos []Todo, title string, id int) ([]Todo, error)
func (s *Service) Add(title string) (Todo, error)
func (s *Service) AddAndSave(title string) (Todo, error)
```

- `NewTodo()` 建立候選值，預設 Done=false、PriorityLow，呼叫 `Validate()`；失敗回傳 `Todo{}, err`，成功回傳原始 Title 與合法 Todo，不做 Normalization。
- `AddTodo()` 成功才 append；失敗保留原始集合及原始 error。`Service.Add()` 成功才修改 `s.todos`，失敗以 `fmt.Errorf("create todo failed: %w", err)` 傳遞，不呼叫 Repository。
- `AddAndSave()` 依序檢查 Repository、GetNextID、NewTodo 驗證、Clone、Append、Save(Clone(candidate))、Commit；驗證失敗不 Clone、不 Save、不更新狀態；Save 失敗回傳 `Todo{}`、以 `%w` 保留錯誤、不提交 Service。維持 Repository Ownership Protection。
- `main.go` 互動模式已遷移 `AddTodo()`；失敗輸出 `fmt.Println("新增失敗:", err)`，不增加 nextID、不 Save、不顯示成功，continue。`runCLI()` 原本已有 Error Handling，無需改簽章或重構。
- **當時狀態（Task 6.2.8 結束時）**：`NewService()` 與 `NewServiceWithRepository()` 的集合驗證尚未實作，留待 Task 6.2.9；真實 JSON Repository 的驗證與持久化保障尚未實作於本階段。Service 集合驗證已於後續 Task 6.2.9 完成，Repository 驗證亦已於後續 Task 6.2.10 完成。

#### 已完成的測試與 Review

| 測試 | 驗收內容 |
|---|---|
| `TestNewTodo_Validation`（7 筆） | 合法值、保留 Title 空白、非法 ID／Title、多欄錯誤、Zero Value、Is／As、完整 FieldErrors |
| `TestAddTodo_Validation`（4 筆） | 非法 ID、空／空白 Title、多欄錯誤；兩筆初始 Todo、獨立 Clone Snapshot，比對回傳 Slice 與原始 Slice |
| `TestTodoService_Add_Validation`（2 筆） | 空／空白 Title、Zero Value、Error Chain、FieldErrors、獨立 Service Snapshot、t.Run；使用 NewService，不依賴 Repository |
| `TestTodoService_AddAndSave_Validation`（2 筆） | 同上，另驗證 Repository Snapshot 不變及 saveCalls=0 |
| `TestTodoService_AddAndSave` | 獨立 wantedTodo（ID=3、Title="cccc"、Done=false、PriorityLow），驗證 error、回傳值、Service／Repository 內容、saveCalls=1 |
| `TestTodoService_AddAndSaveFailed` | 獨立 saveError、Is 命中且非 ErrInvalidTodo、Zero Value、beforeService／beforeRepo Snapshot、saveCalls=1；最後聊天貼文已補齊 |

既有 Constructor、AddTodo、Service.Add 測試已遷移雙回傳值，保留 Assertions。已學 State Verification 與 Behavior Verification 的差異、Fake／Spy、Test Isolation、Test Oracle Independence、Mutation Testing、診斷訊息。`fakeRepository.Save()` 入口計數，保留既有直接保存 Slice 的行為以測 Ownership。

前次課堂回報：Go 1.23.2 暫存副本的專屬測試、全三個 Package 回歸測試、go vet、gofmt 均通過；突變實驗中錯誤 ID=999、`%w` 改 `%v`、提前 Commit 三項皆被修正版測試偵測；另對 Test Double 注入 Save 失敗時修改 Repository 原始資料，最後 Snapshot 修正版能偵測。這些為歷史課堂回報，不代表完整 Mutation Coverage；原專案 Go 1.25.5 尚待本機驗證。

非阻擋改善（不再追加作業）：共用重複 Todo 比對、`errors.As()` 成功後的 nil 防護、統一 Subtest 名稱、移除重複狀態比對。Task 6.2.8 正式完成，不再重做。

### Task 6.2.7 — Domain Validation Unit Tests（已完成；歷史規格供查閱）

本階段已於 2026-12-15 完成，12 筆測試及兩輪 Review 已結案。以下保留原始教學規格供查閱，不是下次作業。

學習重點：Boundary Value Analysis、Equivalence Partitioning、Error Contract Testing、Side Effect Testing、Test Oracle、Regression Testing。

修改範圍：`todo/todo_test.go`。新增 `TestTodo_Validate(t *testing.T)`，採 Table-driven Tests 與 `t.Run()`。建議 Skeleton：

```go
tests := []struct {
    name       string
    todo       Todo
    wantErrors []FieldError
}{
    // TODO
}
```

#### 測試案例（12 筆）

| # | Test Case | ID | Title | Priority | 預期錯誤欄位 |
|---|---|---|---|---|---|
| 1 | Valid Low | 1 | `"Go"` | Low | 無 |
| 2 | Valid Medium | 1 | `"Go"` | Medium | 無 |
| 3 | Valid High | 1 | `"Go"` | High | 無 |
| 4 | Valid Padded Title | 1 | `" Go "` | Low | 無 |
| 5 | Zero ID | 0 | `"Go"` | Low | id |
| 6 | Negative ID | -1 | `"Go"` | Low | id |
| 7 | Empty Title | 1 | `""` | Low | title |
| 8 | Blank Title | 1 | `"   "` | Low | title |
| 9 | Whitespace Title | 1 | `"\t\n"` | Low | title |
| 10 | Below Min Priority | 1 | `"Go"` | -1 | priority |
| 11 | Above Max Priority | 1 | `"Go"` | 3 | priority |
| 12 | Multiple Errors | -1 | `"   "` | 999 | id、title、priority |

Done 欄位分別安排 `true`／`false`，兩者皆合法。Priority 的合法邊界為 0、2；非法相鄰值為 -1、3。ID 邊界為 -1、0、1。Title 需涵蓋空字串、全空白及帶前後空白的合法內容。

#### Assertion 與驗收契約

- 合法 Todo：明確驗證 `err == nil`。
- 非法 Todo：驗證 `err != nil`、`errors.Is(err, ErrInvalidTodo)`、`errors.As(err, &validationErr)`，再比對 Errors Length、Field、Value、Reason、Order；Value 必須保留原始值及 Dynamic Type（`int`／`string`／`Priority`）。可用 `reflect.DeepEqual()` 比對獨立建立的完整 `[]FieldError`。前置條件失敗時應避免繼續解參照 nil。
- 所有案例（合法與非法）皆需驗證 Non-Mutation Contract：呼叫前保存 `before := tt.todo`，呼叫後檢查整個 Todo 不變。現有四欄皆可比較，可直接比較 Struct。不要漏掉合法但 Title 有前後空白的案例。
- Task 6.2.5 已有 `Error()`／`Unwrap()` 專屬測試，本階段不必重複建立整套 Error Message 測試。
- 學員已自行完成並提交 `todo_test.go`，第二次 Code Review 驗收通過；下一階段為 Task 6.2.8。

#### 思考題（已作答及檢討；不重問）

假設未來有人把 Title 驗證改為：

```go
todo.Title = strings.TrimSpace(todo.Title)
if todo.Title == "" {
    // append FieldError
}
```

原始輸入：

```go
Todo{
    ID:       1,
    Title:    " Learn Go ",
    Priority: PriorityLow,
}
```

1. 如果測試只驗證 `err == nil`，這筆測試會 PASS 還是 FAIL？
2. 這個修改違反了哪一個 Domain Contract？
3. 應該增加什麼 Assertion，才能偵測到這個問題？

學員回答：題 1 結論 PASS 正確，但「TrimSpace 後永遠不為空」不正確，已補充空字串及全空白反例；題 2 正確指出違反 Non-Mutation Contract；題 3 正確提出保存值副本並以 `==`／`!=` 比較整個 Todo。已檢討 Pointer Receiver 的能力與方法契約之差異、Struct Comparability 與 False Positive。

初稿 Review 發現所有 Done 都是 false、`errors.As()` 失敗使用 `t.Errorf()` 後仍解參照 pointer，並指出 Typed Nil、Expected／Actual 顛倒、Variable Shadowing 及 `FieldError.Value any` 比較風險。最終版已全部修正：合法案例 Done true／false 各 2 筆，非法案例 true 3 筆、false 5 筆；`errors.As()` 失敗時 `t.Fatalf()`、獨立 nil 防護、`reflect.DeepEqual()` 比較完整 Errors。所有案例先驗證 Non-Mutation，再驗證 Error Contract。

本階段未修改 Constructor、Service、Parser 或 Repository，也未新增時間欄位。

### Task 6.2.6 — Todo.Validate() Implementation（已完成；歷史規格供查閱）

修改範圍為 `todo/todo.go`。以下是已驗收的實作契約，不再要求學員重做。

```go
func (t *Todo) Validate() error {
    // TODO: collect all field errors
}
```

| 欄位 | 非法條件 | Field | Reason |
|---|---|---|---|
| ID | 小於或等於 0 | `id` | `must be positive` |
| Title | 空字串或全空白字串 | `title` | `cannot be blank` |
| Done | 不需額外驗證，true／false 皆合法 | — | — |
| Priority | `Priority.IsValid()` 回傳 false | `priority` | `invalid priority` |

- 採 Pointer Receiver，理由為與 `MarkDone()`／`Matches()` 保持一致、避免複製；`Validate()` 的契約為唯讀，不修改任何欄位。Go 不會因 Pointer Receiver 自動限制 Mutation。
- 採 Collect All Errors；依 ID、Title、Priority 順序獨立驗證，不使用會略過其他欄位的 `else if` 或提前回傳單一欄位錯誤。
- Title 可用 `strings.TrimSpace()` 判斷空白，但不得將結果寫回原始 Title（Validation ≠ Normalization）。
- 保留 `FieldError.Value` 原始值與 Dynamic Type：ID 為 `int`、Title 為 `string`、Priority 為 `Priority`，不能轉成 `int` 或使用 TrimSpace 後的字串。
- 使用既有 `FieldError`／`ValidationError` 聚合；無錯誤時明確 `return nil`，有錯誤時回傳 `*ValidationError`。避免將 nil `*ValidationError` 直接轉為 `error` 而產生 Typed Nil。
- 保持 `errors.Is(err, ErrInvalidTodo)` 與 `errors.As(err, &validationErr)` 契約；不輸出原始 Value 至 `Error()` 訊息。
- 暫不定義 nil Receiver 規則、不新增 Constructor 驗證、不修改 Service、Parser、Repository，不加入時間欄位。

合法範例：`Todo{ID: 1, Title: "Learn Go", Priority: PriorityLow}`，預期 `err == nil`。多欄位非法範例：`Todo{ID: -1, Title: "   ", Priority: Priority(999)}`，預期三個 FieldError（原始值依序為 `-1`、`"   "`、`Priority(999)`），訊息為：

```text
invalid todo: id: must be positive; title: cannot be blank; priority: invalid priority
```

驗收：檢查上述行為、非 Mutation、Typed Nil、既有 Error Contract 與回歸測試。學員已提交 `todo.go` 並結案；正式 Validate 專屬單元測試已於 Task 6.2.7 完成。

### Task 6.2–6.4 進度與後續順序

| Task | 主題 | 狀態 |
|---|---|---|
| 6.2.6 | Todo.Validate() Implementation | 已完成；Code Review 通過 |
| 6.2.7 | Domain Validation Unit Tests | 已完成；12 筆測試及第二次 Code Review 驗收通過 |
| 6.2.8 | Constructor Validation Design | 已完成；設計、實作、遷移、測試與最終 Review 結案 |
| 6.2.9 | Service Validation | 已完成；設計、實作、初始化邊界測試及 Go 1.23.2 暫存副本驗收通過 |
| 6.2.10 | Repository Validation | 已完成；Load、Save、Test Helper 與 Final Review 結案 |
| 6.2.11 | Integration & Regression Tests | 全部子任務（6.2.11.1–6.2.11.3）已結案 |
| 6.3.1 | CreatedAt Implementation | 已完成；Code Review 與全專案驗收通過 |
| 6.3.2.1–6.3.2.9 | Due Date Domain & Persistence | 已完成；設計、實作、JSON 與 Repository 驗收結案 |
| 6.3.2.10 | Due Date 建立介面設計 | 已完成；CLI、Domain、Service、Integration、Help 與 Regression 結案 |
| 6.3.2.11 | Due Date Display Design | 已完成；Suffix Display、TDD、Integration 與 Regression 結案 |
| 6.4 | Sorting Design | **下次起點；6.4.1 思考題 1 尚未回答** |

`NewTodo()`、`AddTodo()`、`Service.Add()`、`AddAndSave()` 與 Service 初始化集合驗證均已完成。Task 6.2.10 已完成 JSON Repository 的 Load／Save 驗證；Parser 只負責輸入格式及命令契約，不能取代 Domain 驗證；舊 JSON 缺少 Priority 仍須相容為 Low。Task 6.2.9 → 6.2.10 → 6.2.11 已依序結案；Task 6.3.1 CreatedAt 與 Task 6.3.2.1–6.3.2.11 Due Date Domain／Persistence／建立介面／Display 皆已結案，Task 6.4 Sorting Design 與 Priority Sorting 已完成，下一步為 Task 6.4.12 DueDate Sorting。

### 第 6 堂整體範圍

本堂仍涵蓋 Custom Type、`const`／`iota`、Priority、`time.Time`、Due Date、Created Time、Domain Validation、Sorting 與 Filtering。Task 6.1 已完成；後續依序處理驗證，再依專案需求逐步加入時間欄位、排序與篩選。暫不跳到 SQLite 或 REST API，不順手改寫互動模式。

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

| Test Name            | args                                 | FilePath                    | Help  | 剩餘參數                      |
|----------------------|--------------------------------------|-----------------------------|-------|-------------------------------|
| Default path         | `list`                               | `test.json`                 | false | `list`                        |
| Custom file          | `--file work.json list`              | `work.json`                 | false | `list`                        |
| Equals syntax        | `--file=work.json list`              | `work.json`                 | false | `list`                        |
| Preserve arguments   | `--file work.json add "Learn Go"`    | `work.json`                 | false | `add`, `Learn Go`             |
| Preserve path        | `--file=" work.json " list`          | `work.json`（前後空白保留） | false | `list`                        |
| Help only            | `--help`                             | `test.json`                 | true  | 無                            |
| Explicit false help  | `--help=false list`                  | `test.json`                 | false | `list`                        |
| File with false help | `--file work.json --help=false list` | `work.json`                 | false | `list`                        |
| Flag after command   | `list --file work.json`              | `test.json`                 | false | `list`, `--file`, `work.json` |
| Missing command      | `--file work.json`                   | `work.json`                 | false | 無                            |

最後兩筆屬 Parser 成功、Application 後續 Command Validation 失敗的案例，不能混淆兩層職責。

#### Error Cases（10 筆）

| Test Name                 | args                           | 預期錯誤訊息                                |
|---------------------------|--------------------------------|---------------------------------------------|
| Empty file                | `--file="" list`               | `file path cannot be empty`                 |
| Blank file                | `--file="   " list`            | `file path cannot be empty`                 |
| Missing flag value        | `--file`                       | `flag needs an argument: -file`             |
| Unknown flag              | `--unknown list`               | `flag provided but not defined: -unknown`   |
| File and help conflict    | `--file work.json --help`      | `--file and --help cannot be used together` |
| Reverse flag conflict     | `--help --file work.json`      | `--file and --help cannot be used together` |
| Explicit default conflict | `--file test.json --help`      | `--file and --help cannot be used together` |
| Help with arguments       | `--help list`                  | `too many arguments`                        |
| Unsupported short help    | `-h`                           | `unknown command`                           |
| Invalid default path      | `list`（defaultPath 為空字串） | `file path cannot be empty`                 |

#### 驗收與延伸思考（已結案）

- 20 筆正式測試（10 Success／10 Error）全數通過；已修正 Shell 引號誤入 Go String Literal 的三筆案例：`Preserve path` 使用 `[]string{"--file= work.json ", "list"}`，`Empty file` 使用 `[]string{"--file=", "list"}`，`Blank file` 使用 `[]string{"--file= ", "list"}`。單元測試模擬解析後的 `os.Args[1:]`，不是 Shell 原始命令。
- 學員已採 Struct 直接比較、`slices.Equal()`、Error Case 驗證後 return、非預期 Error 使用 `t.Fatalf()`；`%q` 為診斷字串的可選改善。
- 三題 Error Contract 已回答並檢討：學員指出 Parser 不負責 Exit Code 與錯誤輸出；已補充只驗證 Error 是因為其他回傳值未被契約保證，而非僅因職責分離。學員認為改回傳 Zero Value 不應使測試失敗；已澄清部分 options 和 `[]string{}` 不一定是 Zero Value，測試不失敗是因未約束非契約行為。學員正確指出部分結果若仍有後續用途才需驗證；已用 `io.Reader.Read()` 同時回傳有效 `n` 和 `io.EOF` 說明。不得重問或要求為此重構 Parser。
- 本次更新已搭配 ZIP 中的 `main.go` 與最新獨立提交的 `main_test.go`，在 Go 1.23.2 暫存副本重新執行 `go test -count=1 -run '^TestParseAppOptions$' -v`（20/20 PASS）及 `go test -count=1 ./...`（三個 Package 全部通過）。僅在副本調整 `go.mod`，未修改原始專案；Go 1.25.5 仍需本機確認。

------------------------------------------------------------------------

## 三、目前專案現況（第 6 堂 Task 6.4.12 — DueDate Sorting 待續課）

### 檔案與模組

- Module：`todo-cli`。原專案 `go.mod` 宣告 `go 1.25.5`；先前測試環境為 Go 1.23.2，僅在**暫存副本**調整版本以執行驗證，未修改原始 `go.mod`。
- `main.go`：2026-12-31 最新獨立提交：CLICommand、Parser、runCLI 與 Help 已支援 `--due`；互動模式傳空日期，`printTodos()` 已支援有日期時行尾顯示，Done 狀態不影響日期顯示。`main_test.go` 已含既有測試、7 筆 `TestPrintTodos` Subtests 與新增 List／Search DueDate Integration Tests，皆已驗收。尚未接入 Sorting CLI；Domain Priority Sorting 已完成，DueDate Sorting 待續。
- `todo/todo.go`：2026-12-30 最新獨立提交：Todo 欄位為 ID、Title、Done、Priority、CreatedAt、DueDate。Low=0、Medium=1、High=2；CreatedAt 為 `time.Time`（`json:"created_at"`），DueDate 為 `Date`（`json:"due_date,omitempty"`）。`NewTodo(id, title, dueDate)` 初始化日期與 `time.Now()`，`AddTodo(todos, title, id, dueDate)` 傳遞日期；`Date.IsValid()` 使用 time.Parse，Validate 只驗證非空 DueDate、不驗證 CreatedAt。舊 JSON 缺欄位時保留 Zero Value。
- `todo/todo_test.go`：2026-12-30 最新獨立提交：保留 Date／Todo Validation、CreatedAt、JSON Marshal／Unmarshal 測試，遷移 Constructor 與 AddTodo 呼叫，補非空合法日期及非法日期 Error Contract 測試。
- `todo/service.go`：2026-12-30 最新獨立提交：`Add(title, dueDate)`／`AddAndSave(title, dueDate)` 均傳遞日期至 NewTodo；保留驗證、錯誤鏈與 Commit After Save。`NewService()` Caller Responsibility、`NewServiceWithRepository()` Load 後驗證再 Clone 的契約不變。
- `todo/validation.go`：2026-12-21 新增並完成 Review；包含 `IndexedTodoValidationError`、`CollectionValidationError`、`Error()`、`Unwrap() []error`、`ValidateTodoCollection()` 與 GoDoc，由 Service 及 JSONRepository 共用。
- `todo/service_test.go`：2026-12-30 最新獨立提交：完成 API 遷移、`TestTodoService_Add_WithDueDate`、AddAndSave 非空日期成功測試、非法日期驗證與無副作用斷言；保留原有 CreatedAt、Service／Repository Ownership 與初始化測試。
- `storage/JSONRepository.go`：2026-12-22 最新獨立提交；`Load()` 在 Unmarshal 後、`Save()` 在 Marshal 前皆呼叫 `todo.ValidateTodoCollection()`，驗證失敗以 `fmt.Errorf("validate %s failed: %w", r.path, err)` 保留路徑及 Error Chain。Save 驗證失敗無寫檔副作用；舊 JSON 缺少 Priority 仍為 `PriorityLow`（0）。
- `storage/JSONRepository_test.go`：原 ZIP 已含 2026-12-28 驗收版本：DueDate Round Trip、Legacy JSON、Load／Save Invalid DueDate、Malformed／Missing File 與 assertCollectionValidationError 等測試；本階段無修改。
- `todo/repository.go`、`todo/stats.go`、`todo/stats_test.go`：介面與統計服務。
- `storage/JSONRepository.go`、對應測試及 `storage.go`：JSON 持久化。

### CLI 實作狀態

| 命令          | CLI 子命令狀態 | 備註                                                                    |
|---------------|----------------|-------------------------------------------------------------------------|
| `list`        | 已完成         | `printTodos(io.Writer, ...)` 輸出，選填 DueDate 行尾顯示                  |
| `add "Title"` | 已完成         | `Service.AddAndSave()`；可省略日期 |
| `add "Title" --due 2027-01-10` | 已完成 | Command-specific Flag；日期由 Domain 驗證、JSON 保存 |
| `done 1`      | 已完成         | `Service.CompleteAndSave()`                                             |
| `delete 1`    | 已完成         | `Service.DeleteAndSave()`                                               |
| `search "Go"` | **已完成**     | Task 31.1–31.3：解析、`Service.Search()`、`printTodos()`、JSON 整合測試；DueDate 行尾顯示已驗收 |
| `--help`      | **已完成**     | Global Flag；Early Return，不載入 Repository；舊 Command 入口已移除     |
| `--file`      | **已完成**     | 使用 `options.FilePath` 建立 JSONRepository；支援預設及自訂路徑         |

核心型別與函式（以最新 `main.go` 為準）：

``` go
type CLICommand struct {
    Name    string
    Args    []string
    ID      int
    DueDate todo.Date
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
- `done`／`delete` 仍共用 `parsePositiveID()` 的轉換與正整數驗證，並在 Service 中執行相應的 \*AndSave 方法。
- `runInteractive()` 仍採 Scanner／Domain／storage 的舊路徑；Task 6.2.8 僅遷移 `AddTodo()` 的 error 回傳，非法新增顯示具體錯誤、不消耗 nextID、不 Save。**互動模式與 `os.Args` 子命令是不同流程**；除非任務需要，不要順手改動。

### 最新測試涵蓋範圍

- Task 6.3.2.11：`TestPrintTodos` 共七筆 Subtests；新增 `TestRunAppWithPath_List_WithDueDate`／`TestRunAppWithPath_Search_WithDueDate` 驗證真實 JSON 至 stdout、Exit Code、stderr 與 Byte-level Integrity，詳第二節。

- Task 6.3.2.10 新增 Parser DueDate 成功／失敗、Constructor／AddTodo／Service 日期遷移、CLI Success／Failure Integration Tests 與 Help 更新；已完整驗收，詳第二節。

- Task 6.2.8 新增 15 筆 Validation 案例（Constructor 7、AddTodo 4、Service.Add 2、Service.AddAndSave 2）；成功及 Save 失敗測試補足獨立 Expected Result、State Snapshot、Error Chain 與 Save 次數，詳見第二節已完成紀錄。

- `CreatedAt` 測試：`TestNewTodo_CreatedAt` 以 `before`／`after` 區間驗證 Constructor 時間；Service／Repository 與 CLI Add／File Isolation 測試驗證新資料時間非零且持久化後仍存在。Legacy JSON Fixture 缺少 `created_at`，Expected Value 以 Zero Value 驗證相容性。

- `TestTodo_Validate`：最新獨立提交已完成 16 筆 Table-driven Tests（原 12 筆加上 4 筆 DueDate 案例），涵蓋 ID／Title／Priority 邊界、Done true／false、`errors.Is`／`errors.As`、Typed Nil 防護、完整 FieldError 值／型別／順序，以及所有案例的 Non-Mutation Contract。Task 6.2.7 與 Task 6.3.2.8 已結案。

- DueDate 測試涵蓋 Date Validation 7 筆、Todo Optional／合法／非法／過去日期 4 筆、Marshal／Unmarshal 各 2 筆、Repository Round Trip、Legacy JSON、Load／Save Invalid DueDate；詳第二節。

- `TestValidationError_Error`：nil Slice、空 Slice、單一／多個欄位錯誤，共四筆；完整比對訊息。
- `TestValidationError_Is`：直接及 `%w` 包裝後的 ValidationError，分別驗證 `ErrInvalidTodo`（true）、`ErrTodoNotFound`（false），共四筆。
- `TestValidationError_As`：直接與包裝後的錯誤，共兩筆；使用 `t.Fatal()` 防止前置條件失敗後解參照 nil，並以 `reflect.DeepEqual` 比對獨立的完整欄位資料及順序。學員已確認修正反向 Assertion；本任務已結案，不再提醒或要求重修。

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
- `TestRunAppWithPath_InvalidPersistedData_List`：Read Operations Integration Test；驗證非法 Todo Collection 導致 Exit Code `1`、stdout 空、stderr 包含 Validation Context，並以 `bytes.Equal()` 確認原始 JSON 不變。
- `TestRunAppWithPath_InvalidPersistedData_WriteOperations`：Table-Driven Test 覆蓋 `add`／`done`／`delete`；每個 Subtest 共用 Fixture Bytes 但使用獨立 TempDir，驗證 Exit Code `1`、stdout 空、stderr Validation Context 與 Byte-Level Integrity。
- `TestRunAppWithPath_Done`：真實 JSON Repository Integration Test；執行 `done 2`，驗證 Exit Code、精確 stdout／空 stderr，以及持久化後完整 Todo Slice。
- `TestRunAppWithPath_Delete`：真實 JSON Repository Integration Test；刪除中間項目 ID 2，驗證非目標資料保留、順序不變、精確 stdout／空 stderr及完整持久化 Slice。

- **可選小改善**：以 `bytes.Equal(before, after)` 比較搜尋前後原始檔案，從「內容不變」加強到「檔案位元組不變」；此前列為非阻擋，不得要求重做 Task 31。

### 既有 Service／Repository 契約

``` go
type TodoRepository interface {
    Load() ([]Todo, error)
    Save(todos []Todo) error
}
```

- `Service` 包含 `todos []Todo` 與 `repo TodoRepository`；具有 `NewService`、`NewServiceWithRepository`、`Add`、`List`、`Complete`、`Delete`、`Search`、`Save`、`AddAndSave`、`CompleteAndSave`、`DeleteAndSave`。
- `AddAndSave()` 先檢查 Repository、取得 ID、建立及驗證 Todo，再 Clone／Append／Save 複製資料／成功後 Commit；`CompleteAndSave()`／`DeleteAndSave()` 維持候選狀態模式。驗證失敗不 Save，存檔失敗不更新 `s.todos`，並以 `%w` 保留錯誤鏈。
- `CompleteAndSave()`／`DeleteAndSave()` 找不到 ID 時保留 `TodoNotFoundError{ID:id}` 的錯誤鏈；其 `Unwrap()` 連到 `ErrTodoNotFound`，讓 `errors.Is()` 與 `errors.As()` 都能使用。
- Service 在 Load、List、Save 和變更候選值時利用 `slices.Clone()` 隔離 Slice 底層陣列。**`slices.Clone` 是淺複製**：目前 `Todo` 只有 `int`、`string`、`bool` 等值型別欄位，足以滿足目前的元素隔離需求；未來如加入 Map、Slice、Pointer 欄位須重新評估。
- `DeleteTodo()` 仍允許修改輸入 Slice 的底層陣列；需要保留原始資料的呼叫端自行 Clone。`SearchTodos("")` 的既定規格是回傳全部 Todo。
- `fakeRepository.Load()` 直接回傳 `r.todos`，`Save()` 成功時直接保存傳入 Slice；這是為了刻意檢查 Service 的 Ownership 防護，不必擅自改成 Clone。Save 入口先 `saveCalls++`，包含失敗呼叫。Fake 的記憶體狀態測試**不是**真正的磁碟持久化測試。

### 最近一次驗收（歷史紀錄；新提交需重新驗證）

- **2026-12-31，Task 6.3.2.11 與 Task 6.3.2 結案**：原始 ZIP 搭配最新獨立 `main.go`、`main_test.go`，Go 1.23.2 暫存副本實際執行指定測試（7 Subtests＋2 Integration Tests）、`go test -count=1 ./...`、`go vet ./...`、兩檔 `gofmt -l` 均通過；保留三個歷史格式問題。下次 Task 6.4 Sorting Design，詳第二節。

- **2026-12-30，Task 6.3.2.10 結案**：本次文件更新以最新六個獨立檔案覆蓋原 ZIP，在 Go 1.23.2 暫存副本實際執行 `go test -count=1 ./...`、`go vet ./...`、六檔 `gofmt -l` 均通過；全專案仍有三個歷史格式問題。詳第二節。當時下次 Task 6.3.2.11 Due Date Display Design（已結案）。

- **2026-12-28，Task 6.3.2.9 結案**：本次更新文件重新整合最新三個獨立 Go 檔案，以 Go 1.23.2 執行全專案測試與 `go vet` 均通過；三個修改檔案 `gofmt` 無輸出，全專案尚有三個歷史格式檔案。詳第二節。當時下次 Task 6.3.2.10（現已結案）。

- **2026-12-24，Task 6.2.11.2.2 結案**：學員選擇 Table-Driven Test，完成 Add／Done／Delete 三個非法持久化資料 Subtests；共用 Fixture Bytes、獨立 TempDir，驗證 Exit Code、stdout、stderr 與 Byte-Level Integrity。指定測試三個 Subtests 全部 PASS，Code Review 通過。
- **2026-12-24，Task 6.2.11.2.3 結案**：只補測缺少真實 JSON Repository Integration Coverage 的 Done／Delete；List／Add／Search 沿用既有 Integration Tests。Done／Delete Code Review 通過。Go 1.23.2 暫存副本的指定測試 `TestRunAppWithPath_(InvalidPersistedData_WriteOperations|Done|Delete)` PASS，`gofmt -d main_test.go` 無輸出。當時完整 Regression Review 尚待執行，已於 2026-12-27 的 Task 6.2.11.3 完成；後續依學員決定固定使用 Go 1.23.2。

- **2026-12-24，Task 6.2.11.1 結案**：兩道思考題與三個 Compatibility Tests 均已驗收。課堂回報 Go 1.23.2 暫存副本的三個指定測試、Storage Package Regression Tests 與 `gofmt` 通過；Go 1.25.5 尚未驗證。最新獨立提交已包含 Malformed JSON 診斷修正。
- **2026-12-24，Task 6.2.11.2.1 結案**：Read Operations 的 Q1–Q3 已回答及檢討；新增 `TestRunAppWithPath_InvalidPersistedData_List`，Code Review 通過。課堂回報 Go 1.23.2 暫存副本 `go test ./...` 三個 Package PASS；原始 Go 1.25.5 尚未驗收。本次 course.md 更新未重新執行測試。
- **Task 6.2.11.3 狀態更新（2026-12-27）**：Final Regression Review 已完成；最新驗收結果與 Go 1.23.2 環境設定見第二節。

- **2026-12-22，Task 6.2.10.2 與 Task 6.2.10 結案**：完成 Save Red／Green／Refactor、兩個持久化狀態測試與三個測試共用的 Test Helper。Final Code Review 通過；課堂回報 Go 1.23.2 暫存副本指定測試 3/3、Regression Packages 3/3、`go vet` 及兩個相關 Repository 檔案 `gofmt` 檢查通過。本次更新文件已核對最新 `JSONRepository.go`、`JSONRepository_test.go`，未重跑測試，Go 1.25.5 尚未驗收。當時續課 Task 6.2.11（6.2.11.1 現已結案）。

- **2026-12-21，Task 6.2.10.1 結案**：完成 Load Red Test、集合驗證重構與 Export、Service／Repository 重用、GoDoc 和錯誤路徑修正。前次課堂回報 Go 1.23.2 暫存副本的指定測試、完整 Regression Tests、`go vet` 與本階段 `gofmt` 通過；本次文件更新未重新執行，原專案 Go 1.25.5 尚未驗收。當時續課 Task 6.2.10.2 — Save Validation Red 階段（已於 2026-12-22 結案）。

- **2026-12-20，Task 6.2.9 結案與最終驗收**：已完成並 Review 通過 `TestNewServiceWithRepository_EmptyTodos`、`TestTodoService_WithRepoLoadFailed`、`TestNewServiceWithRepository_Ownership`，並在 `TestNewServiceWithRepository_MultipleInvalidTodos` 加入 `saveCalls == 0`。本次以 Go 1.23.2 暫存副本重新執行 `go test -count=1 ./...`，三個 Package 全部通過；`go vet ./...` 通過；全專案 `gofmt -l` 無輸出。暫存副本僅調整 `go.mod` 的版本宣告，原專案仍為 Go 1.25.5，尚未使用 Go 1.25.5 Toolchain 驗收。當時續課 Task 6.2.10 — Repository Validation（現已結案）。

- **2026-12-19，Task 6.2.9 設計與初步實作紀錄（歷史狀態，已由 2026-12-20 結案紀錄更新）**：三題設計決策已完成（Q1 選 A Trust Caller；Q2 選 B Collect All Errors；Q3 選 C CollectionValidationError）；`CollectionValidationError`、`validateTodoCollection()` 與 `NewServiceWithRepository()` 驗證整合，以及 `MultipleInvalidTodos` 初版測試已通過 Code Review。當時下一個待辦是 Empty Todos、Load Error Preservation、Repository Ownership、Invalid Data No Save；以上已於 2026-12-20 完成並驗收。

- **2026-12-16，Task 6.2.8 結案**：最終聊天提交 `TestTodoService_AddAndSaveFailed()` 已補兩份獨立 Snapshot、精確 Error Assertion；課堂宣告 Code Review 結案，回報 Go 1.23.2 暫存副本回歸測試及突變實驗通過（詳第二節）。該次文件更新未重新執行測試。原專案 Go 1.25.5 尚未驗證。當時續課 Task 6.2.9；該任務已於 2026-12-20 完成結案。

- **2026-12-15，Task 6.2.7 結案**：本次文件更新已核對最終提交的 `todo_test.go`，前次六項 Review 修正均已完成。前次課堂回覆記錄在 Go 1.23.2 暫存副本執行專屬測試 12/12、全三個 Package 回歸測試、`go vet`、`gofmt` 均通過；Mutation Testing 記錄為強制 `Done=false` 使 5 筆 FAIL，僅回傳 `ErrInvalidTodo` 使 8 筆 FAIL 且無 Panic。原專案 Go 1.25.5 未驗證。上述執行結果為前次課堂回報，本次只核對原始碼及更新文件，未重新執行測試或 Mutation Testing，未修改 Go 檔案或 ZIP。當時續課 Task 6.2.8（現已結案）。

- **2026-12-11，Task 6.2.6 結案**：最新獨立提交 `todo.go` 原始碼規格驗收 11/11，兩處 Go Idiomatic 建議為非阻擋改善。前次課堂回覆記錄在 Go 1.23.2 暫存副本使用最新 `todo.go`，10 筆額外驗收測試、`go test -count=1 ./...`、`go vet ./...` 及 `gofmt` 均通過；原專案 Go 1.25.5 未驗證，額外測試未加入正式專案。當時只更新課程文件，未重新執行測試、修改 Go 原始碼或打包 ZIP。當時續課 Task 6.2.7（現已結案）。

- **2026-12-08，Task 6.2.4–6.2.5**：Error Contract 實作審查通過。測試修正版已補 Direct Error、`t.Fatal()`、正確 Value 型別、獨立 Expected Value；兩個 As Subtest 因條件判斷反向而會失敗。前次課堂回覆記錄在 Go 1.23.2 暫存副本加入 `!` 後全三個 Package 的測試、`go vet`、`gofmt` 通過。學員其後確認已修正該 Assertion，Task 6.2.5 已結案。本次僅更新文件，未取得修正後原始碼、重新執行測試或修改原始碼。原專案 Go 1.25.5 尚未重新驗證。當時依學員指定直接續課 Task 6.2.6（現已結案），不再提醒該修正。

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

------------------------------------------------------------------------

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

### 第 6 堂｜擴充 Todo Domain（Task 6.1）【已完成】

- **Priority Domain Modeling**：學員選擇 `type Priority int`，理由是 JSON 數字表示較精簡；使用 Typed Constants 與 `iota`，固定 `PriorityLow=0`、`PriorityMedium=1`、`PriorityHigh=2`。已提醒數值對應屬於持久化契約，未來不可任意重排或插入造成舊資料解讀改變。
- **Zero Value 與預設值**：學員決定 `0` 代表 Low；未指定 Priority 的 Todo 預設 Low。舊 JSON 缺少 `priority` 欄位時，`json.Unmarshal` 會留下 `Priority` 的 Zero Value，因此相容為 Low，不需 Migration。現有 JSON Tag 為 `json:"priority"`，沒有 `omitempty`，重新儲存時會輸出 `priority: 0`。
- **Domain 實作**：`Todo` 新增 `Priority Priority`；`NewTodo(id, title)` 保留既有簽章並明確設定 `PriorityLow`；新增 `Priority.IsValid()`，以 Low 至 High 的範圍判斷合法值。
- **Validation 責任討論**：學員提出可能在 Validator／`parseCommand()` 驗證。Review 已釐清 Parser 負責 CLI 輸入解析，Domain 負責定義合法值；只在 Parser 驗證不足以保護由 Struct Literal、其他 Package 或 JSON 載入的資料。實際強制驗證應放在哪些入口，留待 Task 6.2 討論，不預先決定。
- **測試與 Review**：`TestPriority_IsValid` 覆蓋 0、1、2 為合法及 -1、3、999 為非法；`TestNewTodo_DefaultPriority` 驗證 Constructor 預設 Low。Review 通過；`t.Run`／`wantValid` 命名是非阻擋改善；`TestTodo_ZeroValuePriority` 已於後續提交補齊，不是下次前置作業。
- **驗收紀錄**：前次 Review 回報在 Go 1.23.2 暫存副本（僅調整副本 `go.mod` 版本宣告）執行三個 Package 測試全部通過；原專案 `go.mod` 仍宣告 Go 1.25.5。本次更新課程文件未重新執行測試，這是前次 Review 的驗收紀錄。

### 第 6 堂｜Domain Validation 與 Repository 邊界（Task 6.2.1–6.2.11）【已完成】

- **Task 6.2.1 — Domain Validation Design**：學員選 C，集中提供 `Todo.Validate() error`，而非各 Service／Repository 重複欄位驗證或只回傳 bool；保留 `Priority.IsValid()` 供組合。已學 Domain Invariant、Parsing vs. Validation、Single Source of Truth、Composition、定義與執行驗證的責任分離。
- **Task 6.2.2 — Validation Error Design**：學員選 C，Custom Error Type + Sentinel Error，便於 `errors.Is` 分類及 `errors.As` 取得結構化資料；Domain 不依賴 HTTP，未來 Handler 才映射 HTTP Status Code。選 Collect All Errors（B），減少使用者反覆修正與 API 往返。已討論 Fail Fast 適用於相依檢查、身分與權限等；`errors.Join()` 可聚合錯誤但 `errors.As()` 只取得第一個匹配項。Receiver 初答 Pointer，經說明 Mutation、Method Set 與複製成本後於下一階段定案。
- **Task 6.2.3 — Error Aggregation Design**：學員維持 Pointer Receiver（方法一致性、無須複製，唯讀契約由實作維護）；選自訂聚合型別 B，方便未來 REST API 結構化 Response，不必遍歷 Error Tree。ID 必須正整數、Title 不得為空或全空白且不修改原始字串、Done 不需驗證、Priority 使用 `IsValid()`。已學 CQS、Validation vs. Normalization、Pointer／Value Method Set 差異。這些決策均已定案，不重問。
- **Task 6.2.4 — Validation Error Implementation**：學員已實作 `ErrInvalidTodo = errors.New("invalid todo")`、`FieldError{Field string, Value any, Reason string}`、`ValidationError{Errors []FieldError}`，以及 Pointer Receiver 的 `Error() string`／`Unwrap() error`。單一錯誤格式 `invalid todo: priority: invalid priority`，多錯誤依 Slice 順序使用 `; ` 連接，nil／空 Errors Slice 皆輸出 `invalid todo`；Value 不輸出至訊息，`Unwrap()` 回傳 Sentinel。Code Review 通過。`ErrInvalidTodo.Error()` 取代重複字串、Slice Preallocation 為選配改善，不得阻擋續課。`FieldError` 不需實作 error Interface。
- **Task 6.2.5 — Validation Error Unit Tests**：初稿缺 Direct Error、`t.Error()` 後可能解參照 nil、Expected Value 與 Actual 共享資料。修正版已加入 Direct／Wrapped table-driven tests、`t.Fatal()`、獨立 Expected Value、`Priority(-1)`／`""` 等正確型別、簡化 Is Assertion。學員已確認完成 `if !reflect.DeepEqual(...)` 修正，本任務已結案，不再列為下次作業。已討論 Test Oracle Independence、Pointer Identity vs. Data Equality、`t.Error` vs. `t.Fatal`。
- **Struct Comparability 思考題（已解說，不再要求作答）**：學員表示不知道，要求教師直接解答。對兩個相同 FieldError（Value 為 `[]string{"go", "cli"}`），`a == b` 和 `slices.Equal([]FieldError{a}, []FieldError{b})` 皆可編譯但會 Runtime Panic；`reflect.DeepEqual(a, b)` 回傳 true。已解說 Static／Dynamic Type、Go 1.20 起 comparable constraint 的例外、Struct 可比較但不嚴格可比較、Reflection 深度比較。`slices.Equal` 在 Go 1.21 起為標準函式庫。未將教師解答記成學員自行答對。
- **Task 6.2.6 — Todo.Validate() Implementation**：2026-12-11 學員已提交並通過 Code Review。實作 Pointer Receiver、Collect All Errors、固定 ID → Title → Priority 順序、保留原值與 Dynamic Type、Validation ≠ Normalization、明確回傳 nil 避免 Typed Nil，並維持 Error Contract。已說明 Variable Shadowing、Nil Slice 可 append 及直接比較空字串的 Go 慣例，均不要求重新提交。其後已完成 Task 6.2.7。
- **Task 6.2.7 — Domain Validation Unit Tests**：2026-12-15 完成三題思考及兩輪 Review。已學 Boundary Value Analysis、Equivalence Partitioning、Error Contract／Side Effect Testing、Test Oracle Independence、Fatal／Non-Fatal Assertion、Typed Nil 與 Mutation Testing。該階段提交包含 12 筆案例（其後擴充 DueDate 4 筆）、Done 雙向覆蓋、Struct 值副本比對及完整 FieldErrors 深度比較；六項修正均已驗收，不再重做。
- **Task 6.2.8 — Constructor Validation Design（已完成）**：選 Validated Constructor、Value Return `(Todo, error)`、失敗回傳 Zero Value，保留 Exported Fields。完成 API Migration、Validation Before Clone、Error Wrapping、15 筆新增 Validation 案例、Fake Spy、獨立 Snapshot／Expected Result、成功及 Save 失敗契約與最終 Review。已學 Valid by Construction、Fail Fast、Behavior Verification、Mutation Testing；詳第二節，不重做。
- **Task 6.2.9 — Service Validation（已完成）**：三題設計已定案；`CollectionValidationError`、`validateTodoCollection()`、`NewServiceWithRepository()` 驗證整合及 Empty Todos、Load Error Preservation、Repository Ownership、Invalid Data No Save 測試均已完成並通過 Code Review。Go 1.23.2 暫存副本的全專案測試、`go vet`、`gofmt` 均通過；原專案 Go 1.25.5 尚未驗收。詳第二節，不重問設計題或重做已完成實作。
- **Task 6.2.10.1 — Load Validation（已完成）**：完成 Red／Green、跨 Package 共用驗證（學員選方案 B，移至 `validation.go` 並 Export）、GoDoc、Error Context、完整 Error Chain 與原始 Index 測試；已檢討 Test Oracle Independence、Error Contract 與 Test Coupling，詳第二節，不重做。
- **Task 6.2.10.2 — Save Validation（已完成）**：完成兩個 Red Tests、Fatal Assertion 修正、Save Green、參數化 Test Helper 重構及 Final Review。已學 Validation Before Side Effects、Failure Atomicity（限驗證失敗）、Byte Comparison、Error Precedence、Defense in Depth、`t.Helper()` 與 `runtime.Goexit()`；六道思考題均已回答及檢討。詳第二節，不重做。
- **Task 6.2.11.1 — Repository Compatibility Tests（已完成）**：兩道思考題已回答及檢討，三個 Regression Tests 已提交、Review 及課堂驗收。理解 Zero Value、錯誤分類、`errors.Is/As`、Nil／Empty Slice、Side Effect Testing、Regression Test Backfill；Malformed JSON 診斷修正已完成，Missing File 診斷為非阻擋改善。詳第二節，不重做。
- **Task 6.2.11.2.1 — Invalid Persisted Data: Read Operations（已結案）**：Q1–Q3 已回答及檢討；`TestRunAppWithPath_InvalidPersistedData_List` 已提交並通過 Code Review。詳第二節。
- **Task 6.2.11.2.2 — Invalid Persisted Data: Write Operations（已結案）**：Q1 選方案 B；Add／Done／Delete Table-Driven Integration Tests、共用 Fixture Bytes／獨立 TempDir、四項 Assertions 均已完成並通過 Review。
- **Task 6.2.11.2.3 — Valid Data: Successful Operations（已結案）**：依既有覆蓋缺口只新增真實 JSON Repository 的 Done／Delete Integration Tests；精確驗證 Exit Code、stdout、stderr 與完整持久化 Slice。Code Review 通過。

- **Task 6.2.11.3 — Final Regression Review（已完成；2026-12-27）**：以最新獨立上傳的 `todo.go`、`todo_test.go`、`service_test.go`、`main_test.go` 覆蓋原 ZIP 對應檔案，在 Go 1.23.2 暫存副本執行 `gofmt -l .`（無輸出）、`go test -count=1 ./...`（三個 Package 全部 PASS）及 `go vet ./...`（通過）。原始 `go.mod` 未修改；副本的 Go directive 調整為 1.23.0。學員已同意後續固定使用 Go 1.23.2。

### 第 6 堂｜時間欄位（Task 6.3.1）【已完成】

- **Task 6.3.1 — CreatedAt Implementation（已完成；2026-12-27）**：學員選方案 A，採用 `time.Time` Zero Value 表示舊資料沒有建立時間紀錄，不做 Migration、不偽造時間。接受沒有 `omitempty` 時零值 JSON 會輸出 `0001-01-01T00:00:00Z`。`Todo` 新增 `CreatedAt time.Time`／`json:"created_at"`；`NewTodo()` 使用 `time.Now()`；`Todo.Validate()` 不驗證 CreatedAt。測試涵蓋 Constructor 時間區間、Constructor 成功案例動態欄位排除、Service／Repository 持久化、CLI Add／File Isolation，以及缺少 `created_at` 的 Legacy JSON Zero Value。Code Review 與 Go 1.23.2 全專案驗收通過。已學動態時間測試、Test Oracle 正規化、Backward Compatibility、Zero Value 與 JSON 序列化行為。非阻擋改善：正規化 Fake Repository 資料前先 `slices.Clone()`，避免測試直接修改 Repository Slice。


### 第 6 堂｜Due Date Domain 與 Persistence（Task 6.3.2.1–6.3.2.9）【已完成】

- 2026-12-28：學員定案 Optional Date Only、`Date` Defined Type、空字串 Zero Value、允許過去日期、`due_date,omitempty`、不做 Migration；完成 `Date.IsValid()`、`Todo.Validate()` 整合、JSON Marshal／Unmarshal、Legacy JSON、Repository Round Trip 與 Load／Save Validation。最新提交已重新驗收，詳第二節。當時 Task 6.3.2.10 尚待討論，現已結案。

### 第 6 堂｜Due Date 建立介面（Task 6.3.2.10）【已完成】

- 2026-12-30：學員選 A（建立時選填、Title 在前）、A1（直接日期參數）、S1（兩個 Service API 一致），拒絕明確空日期；完成 Parser、Domain、Service、CLI Integration Tests、Help、Regression。詳第二節。當時 Task 6.3.2.11 待開始，現已結案。

### 第 6 堂｜Due Date Display（Task 6.3.2.11）【已完成】

- 2026-12-31：學員選 A（行尾顯示，簡單易用）與 A（完成項目亦顯示日期），完成 Display Contract、TDD Red／Green、Integration Tests、Final Regression Review；本次文件更新實際測試通過，Task 6.3.2 整體結案。下次 Task 6.4 Sorting Design，尚未回答 View-only／Persistent Sorting 設計題。詳第二節。

### 第 6 堂｜Sorting Design 與 Priority Sorting（Task 6.4、6.4.11）【設計及 Priority 已完成】

- 2027-01-02：完成 Sorting Design 決策；採 View-only Query、Priority／DueDate／CreatedAt、ASC／DESC、Stable Sort、DueDate NULLS LAST、CreatedAt Zero Value 視為最早、預設不排序，以及 CLI／Service／Domain／Storage 責任分層。Task 6.4.11 Priority Sorting 完成 TDD Red／Green／Refactor；新增 `todo/sorting.go` 與 `todo/sorting_test.go`，支援 Priority ASC／DESC、Stable Sort、輸入 Slice 保護及無效參數 Fail Fast。下一步 Task 6.4.12 DueDate Sorting（TDD Red）。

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

------------------------------------------------------------------------

## 五、教學與 Code Review 約定

1.  **真實專案導向**：每堂課直接延續當前 Todo 程式碼；不另做無關的玩具範例，也不為了教概念而硬塞設計。
2.  **循序漸進**：一次一個小階段、先讓學員嘗試；思考題先收集理由，再討論不同設計的取捨，不預設唯一答案。
3.  **優先標準函式庫**：CLI 以 `os.Args`／`flag` 為主；日後 API 先用 `net/http`，資料庫先用 `database/sql`；不急著引入 Cobra、Gin、Echo、GORM 等 Framework。
4.  **Go 慣例**：若程式可執行但不夠 idiomatic，指出具體差異及原因，不只說「比較好」。
5.  **Review 重點**：Correctness、Error Handling、Ownership／Mutation、Pointer／Method Set、Package Responsibility、命名、Testability、Go Idioms、錯誤契約與測試是否存在 False Positive。
6.  **測試習慣**：Table-driven tests、`t.Run`、`errors.Is`／`errors.As`、必要時 `t.Fatalf`、狀態與持久化結果分開斷言；確認 Save 失敗時不出現成功訊息。
7.  **避免過度推進**：Concurrency、原子寫檔、資料庫 Transaction、複雜 CLI Framework 等主題留到專案自然需要時再深入。
8.  **每次驗收依據最新檔案**：歷史「測試通過」只是紀錄；如要宣稱本次測試通過，需實際執行。若 Go toolchain 不符，明確揭露暫存副本的處理方式。

## 六、後續長期學習路線

| 階段 | 主題                        | 重點                                                                                                                        | 狀態                                     |
|------|-----------------------------|-----------------------------------------------------------------------------------------------------------------------------|------------------------------------------|
| 1    | Testing 與 Slice            | `testing`、table-driven tests、`len/cap`、Backing Array、Mutation                                                           | 完成                                     |
| 2    | Error Handling              | `%w`、`errors.Is/As`、Sentinel／Custom Error、I/O 錯誤                                                                      | 完成                                     |
| 3    | Struct 與 Method            | Pointer／Value Receiver、Constructor、Service                                                                               | 完成                                     |
| 4    | Interface 與 DI             | Small Interface、Repository Pattern、JSONRepository                                                                         | 完成                                     |
| 5    | CLI Application             | `os.Args`、`flag/FlagSet`、stdout／stderr、Exit Code、`add/list/done/delete/search`、Help Command                           | **結案（剩餘補測延後）**                 |
| 6    | 擴充 Todo Domain            | `time.Time`、Custom Type、`const/iota`、驗證、排序、Priority、Due Date、Created Time、Filter                                | **進行中；Task 6.4 Design 與 Priority Sorting 已完成，下次 Task 6.4.12 DueDate Sorting** |
| 7    | SQLite                      | `database/sql`、Query／QueryRow／Exec／Scan、SQLiteRepository                                                               | 未開始                                   |
| 8    | SQL Transaction 與 Relation | Migration、Foreign Key、Transaction、1:N／N:M、Tags                                                                         | 未開始                                   |
| 9    | REST API                    | `net/http`、Handler／ServeMux、JSON、HTTP Method／Status Code                                                               | 未開始                                   |
| 10   | HTTP Testing 與 Middleware  | `httptest`、Logging、Request ID、Recovery、API Error Handling                                                               | 未開始                                   |
| 11   | Goroutine／Channel          | Goroutine、Channel、Select、WaitGroup、Mutex、Context、Cancellation、Graceful Shutdown                                      | 未開始                                   |
| 12   | 工程化                      | `cmd/`、`internal/`、Package Design、fmt／vet／test／race、Config、Structured Logging、Makefile、Dockerfile、GitHub Actions | 未開始                                   |

------------------------------------------------------------------------

## 七、跨次續課的重要提醒

- **唯一續課起點**：第 6 堂 — **Task 6.4.12 — DueDate Sorting（TDD Red）**。Task 6.4 Sorting Design 與 Task 6.4.11 Priority Sorting 已完成；不得重問 View-only／Persistent Sorting、排序欄位、方向、Stable Sort、空 DueDate、CreatedAt Zero Value、預設行為、CLI Contract 或責任分層。下一步先新增 `TestSortTodos_DueDate`，詳第二節。Task 6.2.1–6.2.11.3、Task 6.3.1、Task 6.3.2.1–6.3.2.11 均已結案。後續固定使用 Go 1.23.2。
- **歷史決策不要重問**：Task 29 Command Struct 的取捨、Task 30 `parsePositiveID`／Clone／錯誤傳遞、Task 31 Shell 參數契約、`printTodos()` 共用、CQS、`t.TempDir()`、Wrapper；Task 32.1 Help 初始化順序、保留 `--help` 名稱、`io.Writer` 注入、Raw String Literal、獨立 Test Oracle、損壞 JSON 回歸測試、`t.Fatal`／`t.Error`；Task 33.1 AppOptions、旗標順序、Help Strict Validation、Flag Value／Presence、`flag.ErrHelp` 均已討論。
- **CLI 契約已整合**：`search`、`--help`、`--file`、`add "Title" [--due <date>]` 皆可用；Help 是 Global Flag 而非 Command，不需 Repository／Service，不支援 `help`／`-h` 別名。
- **非阻擋改善不得變成新關卡**：搜尋前後 JSON 原始位元組比對、Help 測試端共用預期文字、`errors.Is`、`%q`、早期 NotFound stdout 補充斷言、Parser 變數命名及 Early Return 等。除非新提交實際發現問題，不得要求重做已驗收工作。
- **教學節奏**：下次直接從 Task 6.4.12 DueDate Sorting 的 TDD Red 開始；先 Review 測試，再進 Green。每次以最新檔案實際執行 `gofmt`、`go test -count=1 ./...`、`go vet ./...`；僅暫存副本調整 Go 版本。不得重寫已驗收測試、不順手修改互動模式、不跳往 SQLite／REST API；第 5 堂剩餘補測與歷史非阻擋改善均非前置作業。
