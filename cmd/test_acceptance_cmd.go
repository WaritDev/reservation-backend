package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorGray   = "\033[90m"
)

type TestEvent struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test"`
	Elapsed float64   `json:"Elapsed"`
	Output  string    `json:"Output"`
}

type ScenarioMeta struct {
	Domain     string
	ScenarioID string
	Title      string
	Order      int
}

var scenarioRegistry = map[string]ScenarioMeta{
	// Issue 1: The Shelf & Front Desk (Phase 1 MVP)
	"TestTS1_TheShelfAnswers": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1",
		Title:      "The Shelf Answers: All 23 Phase 1 front-desk routes verified",
		Order:      10,
	},
	"TestOperatingDay_SlotsComputeCorrectly": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.1",
		Title:      "Operating Day Calculation: Strict 1-hour slot boundaries (Bangkok time)",
		Order:      11,
	},
	"TestResponseEncoder_RefusesFloatForAmounts": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.2",
		Title:      "Financial Precision: Refuses float amounts, enforces integer Satang",
		Order:      12,
	},
	"TestFixtures_ObviouslyInvented": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.3",
		Title:      "Seed Data Isolation: Fixtures visibly non-dialable and isolated",
		Order:      13,
	},
	"TestRouting_MethodNotAllowedReturns405": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.4",
		Title:      "Routing Compliance: 405 Method Not Allowed with standard envelope",
		Order:      14,
	},
	"TestRouting_404FallbackReturnsEnvelope": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.5",
		Title:      "Routing Fallback: 404 Not Found returns structured envelope",
		Order:      15,
	},
	"TestRouting_RefusesShopIdentifier": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.6",
		Title:      "Tenant Guard: Rejects shop_id / shop in query parameters & body",
		Order:      16,
	},
	"TestAvailability_WholeHoursBetweenOpensAndClosesAt": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-1.7",
		Title:      "Operating Slots: Strict whole hours between opens_at and closes_at",
		Order:      17,
	},
	"TestTS2_ACustomerSeesNoInternalState": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-2",
		Title:      "Customer Privacy: Zero internal room UUIDs or turnaround leaked",
		Order:      20,
	},
	"TestCancelReservation_ReturnsCancelledStatusAndNoLeakedState": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-2.1",
		Title:      "Cancellation Masking: Safe cancellation envelope with hidden internal state",
		Order:      21,
	},
	"TestCustomerEndpoints_LeakNoInternalState": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-2.2",
		Title:      "Customer API Surface: Rigorous leak verification across customer endpoints",
		Order:      22,
	},
	"TestTS3_WrongSessionWrongDoor": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-3",
		Title:      "RBAC Session Isolation: Strict role enforcement (Customer vs Staff vs Admin)",
		Order:      30,
	},
	"TestTS4_NoSessionAtAll": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-4",
		Title:      "Unauthenticated Protection: 401 Unauthorized envelope for guests with no cookie",
		Order:      40,
	},
	"TestRateLimiter_BurstReturns429WithRetryAfter": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-4.1",
		Title:      "Rate Limiter: Burst protection returns 429 Too Many Requests with Retry-After",
		Order:      41,
	},
	"TestTS5_TheGuardHolds": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		ScenarioID: "TS-5",
		Title:      "Release Build Guard: Stub registry accurately accounts for Phase 1 routes",
		Order:      50,
	},

	// Issue 3: Immutable Audit Log Engine
	"TestAC_TheSinglePathCodebaseSearch": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "AC-1",
		Title:      "Single Write Path: Audit writes strictly funnel through single helper",
		Order:      100,
	},
	"TestAC_TheEntryProperties": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "AC-2",
		Title:      "Audit Schema: Mandatory tenant, actor, action, and JSON snapshot",
		Order:      101,
	},
	"TestAC_HelperRequiresMandatoryFields": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "AC-3",
		Title:      "Write Validation: Helper validates shop_id, actor, and action presence",
		Order:      102,
	},
	"TestTS1_TheDatabaseRefuses": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-1",
		Title:      "Database Trigger: SQLSTATE 42501 refuses any UPDATE, DELETE, or TRUNCATE",
		Order:      110,
	},
	"TestTS1_AppRoleRevoke": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-1.1",
		Title:      "Privilege Revocation: DB user app_user restricted to append-only INSERT/SELECT",
		Order:      111,
	},
	"TestTS2_ARolledBackWriteLogsNothing": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-2.1",
		Title:      "Transaction Rollback: Aborted booking operations record zero audit entries",
		Order:      120,
	},
	"TestTS2_ACommittedWritePersists": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-2.2",
		Title:      "Transaction Commit: Atomic commit writes reservation and audit together",
		Order:      121,
	},
	"TestTS3_TheLogOutlivesTheRecord": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-3.1",
		Title:      "Audit Immutability: Audit log entries survive entity record deletion",
		Order:      130,
	},
	"TestTS3_NoForeignKeysToEntities": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		ScenarioID: "TS-3.2",
		Title:      "Schema Resilience: Immutable audit log has no foreign keys to entities",
		Order:      131,
	},

	// API Documentation & Collaboration
	"TestSwaggerUI_Endpoints": {
		Domain:     "API DOCUMENTATION & TEAM COLLABORATION",
		ScenarioID: "DOC-1",
		Title:      "OpenAPI 2.0 / 3.0 Specs: Live Swagger UI, JSON, and YAML specs operational",
		Order:      200,
	},
	"TestSwaggerUI_GiscusEmbedded": {
		Domain:     "API DOCUMENTATION & TEAM COLLABORATION",
		ScenarioID: "DOC-2",
		Title:      "Interactive Feedback: Giscus GitHub Discussions embedded into Swagger UI",
		Order:      201,
	},
}

type TestResult struct {
	Name    string
	Passed  bool
	Elapsed float64
	Output  []string
	Meta    ScenarioMeta
}

var rawMode bool

var testAcceptanceCmd = &cobra.Command{
	Use:   "test-acceptance",
	Short: "Run acceptance test suite with presentation dashboard",
	Run: func(cmd *cobra.Command, args []string) {
		if rawMode {
			c := exec.Command("go", "test", "-v", "./test/...")
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			_ = c.Run()
			return
		}

		runPresentationAcceptanceTests()
	},
}

func init() {
	testAcceptanceCmd.Flags().BoolVarP(&rawMode, "raw", "r", false, "Display raw go test output")
}

func runPresentationAcceptanceTests() {
	startTime := time.Now()

	fmt.Print("\033[H\033[2J") // Clear terminal screen
	printBanner()

	fmt.Printf("%s[1/3] Compiling and running acceptance test suites...%s\n", colorCyan, colorReset)

	cmd := exec.Command("go", "test", "-json", "-count=1", "./test/...")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Printf("%sError creating stdout pipe: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		fmt.Printf("%sError starting go test: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	results := make(map[string]*TestResult)
	failureOutputs := make(map[string][]string)

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		var event TestEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue
		}

		if event.Test == "" {
			continue
		}

		// Track top-level tests (skip subtest slash names for primary scenario cards)
		if strings.Contains(event.Test, "/") {
			continue
		}

		testName := event.Test
		if _, exists := results[testName]; !exists {
			meta, hasMeta := scenarioRegistry[testName]
			if !hasMeta {
				meta = ScenarioMeta{
					Domain:     "OTHER VERIFICATIONS",
					ScenarioID: "TEST",
					Title:      testName,
					Order:      999,
				}
			}
			results[testName] = &TestResult{
				Name: testName,
				Meta: meta,
			}
		}

		if event.Action == "output" {
			failureOutputs[testName] = append(failureOutputs[testName], event.Output)
		} else if event.Action == "pass" {
			results[testName].Passed = true
			results[testName].Elapsed = event.Elapsed
		} else if event.Action == "fail" {
			results[testName].Passed = false
			results[testName].Elapsed = event.Elapsed
			results[testName].Output = failureOutputs[testName]
		}
	}

	_ = cmd.Wait()
	totalElapsed := time.Since(startTime)

	// Group by domain
	domainGroups := make(map[string][]*TestResult)
	for _, res := range results {
		domain := res.Meta.Domain
		domainGroups[domain] = append(domainGroups[domain], res)
	}

	// Sort domains in logical presentation order
	domainOrder := []string{
		"ISSUE-1: THE SHELF & FRONT DESK OPERATIONS",
		"ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		"API DOCUMENTATION & TEAM COLLABORATION",
		"OTHER VERIFICATIONS",
	}

	totalCount := len(results)
	passedCount := 0
	failedCount := 0

	fmt.Println()
	for _, domain := range domainOrder {
		tests, ok := domainGroups[domain]
		if !ok || len(tests) == 0 {
			continue
		}

		// Sort tests by scenario Order
		sort.Slice(tests, func(i, j int) bool {
			return tests[i].Meta.Order < tests[j].Meta.Order
		})

		fmt.Printf("%s%s📦 DOMAIN: %s%s\n", colorBold, colorPurple, domain, colorReset)
		fmt.Println(strings.Repeat("─", 94))

		for _, t := range tests {
			elapsedStr := fmt.Sprintf("%.2fms", t.Elapsed*1000)
			if t.Elapsed < 0.001 {
				elapsedStr = "< 1ms"
			}

			if t.Passed {
				passedCount++
				fmt.Printf("  %s✔ [PASS]%s  %s%-7s%s  %-68s %s[%s]%s\n",
					colorGreen, colorReset,
					colorBold, t.Meta.ScenarioID, colorReset,
					truncateString(t.Meta.Title, 68),
					colorGray, elapsedStr, colorReset,
				)
			} else {
				failedCount++
				fmt.Printf("  %s✖ [FAIL]%s  %s%-7s%s  %-68s %s[%s]%s\n",
					colorRed, colorReset,
					colorBold, t.Meta.ScenarioID, colorReset,
					truncateString(t.Meta.Title, 68),
					colorRed, elapsedStr, colorReset,
				)
				if len(t.Output) > 0 {
					fmt.Printf("      %sDetails:%s\n", colorRed, colorReset)
					for _, line := range t.Output {
						cleanLine := strings.TrimRight(line, "\r\n")
						if cleanLine != "" {
							fmt.Printf("      %s| %s%s\n", colorGray, cleanLine, colorReset)
						}
					}
				}
			}
		}
		fmt.Println()
	}

	printSummary(passedCount, failedCount, totalCount, totalElapsed)
}

func printBanner() {
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println("====================================================================================")
	fmt.Println("             🚀 RESERVATION BACKEND ENGINE — ACCEPTANCE TEST REPORT                ")
	fmt.Println("====================================================================================")
	fmt.Printf("%s", colorReset)
	fmt.Printf(" %s• Target:%s       Phase 1 MVP (The Shelf, Front Desk, Audit Logging, & Discussions)\n", colorGray, colorReset)
	fmt.Printf(" %s• Multi-Tenancy:%s Database Engine Level (PostgreSQL Row Level Security)\n", colorGray, colorReset)
	fmt.Printf(" %s• Concurrency:%s   Zero Double-Booking Guarantee (PostgreSQL EXCLUDE USING gist)\n", colorGray, colorReset)
	fmt.Printf(" %s• Timezone:%s      Strictly Enforced Asia/Bangkok (UTC+7)\n", colorGray, colorReset)
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println("====================================================================================")
	fmt.Printf("%s\n", colorReset)
}

func printSummary(passed, failed, total int, elapsed time.Duration) {
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println("====================================================================================")
	fmt.Println("                               📊 SUMMARY STATISTICS                                ")
	fmt.Println("====================================================================================")
	fmt.Printf("%s", colorReset)

	successRate := 0.0
	if total > 0 {
		successRate = (float64(passed) / float64(total)) * 100.0
	}

	fmt.Printf("  • Total Scenarios:  %s%d%s / %d Passed (%s%.1f%%%s)\n",
		colorBold, passed, colorReset, total,
		colorGreen, successRate, colorReset,
	)
	fmt.Printf("  • Execution Time:   %s%.2fs%s\n", colorYellow, elapsed.Seconds(), colorReset)

	if failed == 0 {
		fmt.Printf("  • Final Verdict:    %s%s🟢 ALL ACCEPTANCE CRITERIA VERIFIED (PRESENTATION READY)%s\n",
			colorBold, colorGreen, colorReset)
	} else {
		fmt.Printf("  • Final Verdict:    %s%s🔴 %d SCENARIO(S) FAILED — REVIEW REQUIRED%s\n",
			colorBold, colorRed, failed, colorReset)
	}

	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println("====================================================================================")
	fmt.Printf("%s\n", colorReset)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Suppress unused imports check
var _ io.Reader
