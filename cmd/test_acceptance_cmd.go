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
	Section    string
	ScenarioID string
	Title      string
	Order      int
}

var scenarioRegistry = map[string]ScenarioMeta{
	// =========================================================================
	// ISSUE 1: The Shelf & Front Desk (Phase 1 MVP) - 7 Acceptance Criteria Sections
	// =========================================================================

	// [1] Routing and the base path
	"TestAC1_1_All23RoutesAnswerUnderAPIV1": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Routing and the base path",
		ScenarioID: "AC-1.1",
		Title:      "All twenty-three routes in Contract answer under /api/v1",
		Order:      10,
	},
	"TestAC1_2_NonContractPathReturns404EnvelopeNotHTML": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Routing and the base path",
		ScenarioID: "AC-1.2",
		Title:      "A path not in Contract returns 404 with error envelope, not framework HTML",
		Order:      11,
	},
	"TestAC1_3_EveryResponseCarriesRequestIdHeader": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Routing and the base path",
		ScenarioID: "AC-1.3",
		Title:      "Every response carries request id header, and same id appears in log line",
		Order:      12,
	},
	"TestAC1_4_NoRouteAcceptsShopIdentifierInPathQueryOrBody": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Routing and the base path",
		ScenarioID: "AC-1.4",
		Title:      "No route accepts a shop identifier in its path, query or body",
		Order:      13,
	},

	// [2] Response shapes
	"TestAC2_1_EachRouteContainsExactlyContractFieldsNoExtras": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Response shapes",
		ScenarioID: "AC-2.1",
		Title:      "Each route response contains exactly fields listed in Contract — no extras",
		Order:      20,
	},
	"TestAC2_2_EveryTimestampRFC3339WithOffsetNoBareDateTime": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Response shapes",
		ScenarioID: "AC-2.2",
		Title:      "Every timestamp is RFC 3339 with an offset, and no bare date-time",
		Order:      21,
	},
	"TestAC2_3_EveryAmountIsIntegerSatangNoFloatOrDecimalString": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Response shapes",
		ScenarioID: "AC-2.3",
		Title:      "Every amount is integer Satang, refusing float or decimal string for money",
		Order:      22,
	},
	"TestAC2_4_AvailabilityWholeHoursBetweenOpensAndClosesAt": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Response shapes",
		ScenarioID: "AC-2.4",
		Title:      "GET /availability returns whole hours between operating day opens & closes",
		Order:      23,
	},
	"TestAC2_5_CloseBookingReturnsHoursUsedAndNoOtherField": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Response shapes",
		ScenarioID: "AC-2.5",
		Title:      "POST /staff/bookings/{id}/close returns hours_used and no other field",
		Order:      24,
	},

	// [3] Internal state never reaches the customer
	"TestAC3_1_NoCustomerResponseContainsLockedConfirmedOrComplete": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Internal state never reaches the customer",
		ScenarioID: "AC-3.1",
		Title:      "No customer-facing response contains locked, confirmed or complete",
		Order:      30,
	},
	"TestAC3_2_StatusOnCustomerPayloadStrictlyThreeValues": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Internal state never reaches the customer",
		ScenarioID: "AC-3.2",
		Title:      "Status on customer payload is strictly: upcoming, finished, cancelled",
		Order:      31,
	},
	"TestAC3_3_NoCustomerResponseContainsExpiryCountdownOrRuleId": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Internal state never reaches the customer",
		ScenarioID: "AC-3.3",
		Title:      "No customer response contains expiry, countdown, requirement or rule id",
		Order:      32,
	},
	"TestAC3_4_StaffBookingPayloadDoesCarryState": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Internal state never reaches the customer",
		ScenarioID: "AC-3.4",
		Title:      "A staff booking payload does carry state",
		Order:      33,
	},

	// [4] Sessions and refusals
	"TestAC4_1_CustomerRouteWithNoSessionReturns401Not500": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Sessions and refusals",
		ScenarioID: "AC-4.1",
		Title:      "A customer route called with no session returns 401 with envelope, not 500",
		Order:      40,
	},
	"TestAC4_2_CrossRoleCallsReturn403Forbidden": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Sessions and refusals",
		ScenarioID: "AC-4.2",
		Title:      "Staff route with customer session returns 403, and customer with staff 403",
		Order:      41,
	},
	"TestAC4_3_StaffCallbackNonAllowlistedGoogleAddressReturns403": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Sessions and refusals",
		ScenarioID: "AC-4.3",
		Title:      "GET /auth/staff/callback for Google email absent from allow-list returns 403",
		Order:      42,
	},
	"TestAC4_4_DeleteStaffSessionReturns204AndClearsCookie": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Sessions and refusals",
		ScenarioID: "AC-4.4",
		Title:      "DELETE /staff/session returns 204 and the cookie is cleared",
		Order:      43,
	},
	"TestAC4_5_BurstToCreateReservationRateLimitedWith429AndRetryAfter": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Sessions and refusals",
		ScenarioID: "AC-4.5",
		Title:      "A burst of requests to POST /reservations from one source rate limited 429",
		Order:      44,
	},

	// [5] Errors
	"TestAC5_1_EveryNon2xxResponseBodyMatchesErrorEnvelope": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Errors",
		ScenarioID: "AC-5.1",
		Title:      "Every non-2xx body is {\"error\": {\"code\", \"message\"}}, retry on 429 only",
		Order:      50,
	},
	"TestAC5_2_NoErrorBodyContainsStackTraceSQLOrTableNames": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Errors",
		ScenarioID: "AC-5.2",
		Title:      "No error body contains stack trace, SQL fragment, file path or table name",
		Order:      51,
	},

	// [6] The stub guard
	"TestAC6_1_EveryRouteStillAnsweringFromFixturesCarriesXStubTrue": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "The stub guard",
		ScenarioID: "AC-6.1",
		Title:      "Every route still answering from fixtures carries X-Stub: true",
		Order:      60,
	},
	"TestAC6_2_StubRegistryListsAllTwentyThreeRoutesOnMerge": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "The stub guard",
		ScenarioID: "AC-6.2",
		Title:      "The stub registry lists all twenty-three routes on merge",
		Order:      61,
	},
	"TestAC6_3_ReleaseBuildFailsWhileRegistryNonEmptyNamingRoutes": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "The stub guard",
		ScenarioID: "AC-6.3",
		Title:      "Release build fails while registry non-empty, naming routes still stubbed",
		Order:      62,
	},
	"TestAC6_4_NoFixtureRecordUsesRealPersonDetails": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "The stub guard",
		ScenarioID: "AC-6.4",
		Title:      "No fixture record uses a name, telephone number or email of a real person",
		Order:      63,
	},

	// [7] Conformance — the real done criterion
	"TestAC7_1_ContractShapesReconciledAgainstFrontendMock": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Conformance — the real done criterion",
		ScenarioID: "AC-7.1",
		Title:      "The shapes in Contract reconciled against src/mock/ and ticket amended",
		Order:      70,
	},
	"TestAC7_2_PrototypeRunsWithFetchCallsZeroFrontendChanges": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Conformance — the real done criterion",
		ScenarioID: "AC-7.2",
		Title:      "Prototype runs with fetch against routes and zero src/components changes",
		Order:      71,
	},
	"TestAC7_3_ConformanceFailsWhenRouteStopsMatchingContract": {
		Domain:     "ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		Section:    "Conformance — the real done criterion",
		ScenarioID: "AC-7.3",
		Title:      "A conformance test fails when any route's response stops matching Contract",
		Order:      72,
	},

	// =========================================================================
	// ISSUE 3: Immutable Audit Log Engine - 4 Acceptance Criteria Sections
	// =========================================================================

	// [1] Append-only
	"TestAC1_1_ApplicationRoleUpdateFailsWithPermissionError": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "Append-only",
		ScenarioID: "AC-1.1",
		Title:      "Connecting as app role and running UPDATE fails with permission error",
		Order:      100,
	},
	"TestAC1_2_ApplicationRoleDeleteFailsWithPermissionError": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "Append-only",
		ScenarioID: "AC-1.2",
		Title:      "The same connection running DELETE fails with a permission error",
		Order:      101,
	},
	"TestAC1_3_ApplicationRoleCanInsertAndSelect": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "Append-only",
		ScenarioID: "AC-1.3",
		Title:      "The same connection can INSERT and SELECT",
		Order:      102,
	},

	// [2] The entry
	"TestAC2_1_EntryHasNonNullRecordRecordIDActorActionTimestamp": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The entry",
		ScenarioID: "AC-2.1",
		Title:      "Every entry has non-null record, record id, actor, action & timestamp",
		Order:      110,
	},
	"TestAC2_2_ActorAcceptsSystemAndStoredAsWritten": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The entry",
		ScenarioID: "AC-2.2",
		Title:      "actor accepts system and the value is stored as written",
		Order:      111,
	},
	"TestAC2_3_BeforeNullForCreationAndAfterNullForDeletion": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The entry",
		ScenarioID: "AC-2.3",
		Title:      "before is null for a creation and after is null for a deletion",
		Order:      112,
	},
	"TestAC2_4_SourceCarriesRequestIdAndAppearsInLog": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The entry",
		ScenarioID: "AC-2.4",
		Title:      "source carries request id, and that id appears in application log",
		Order:      113,
	},

	// [3] The single path
	"TestAC3_1_CodebaseSearchFindsExactlyOneInsertInHelper": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The single path",
		ScenarioID: "AC-3.1",
		Title:      "Search of codebase finds exactly one INSERT against audit_logs, in helper",
		Order:      120,
	},
	"TestAC3_2_HelperRunsInCallerTransactionRollbackLeavesNoEntry": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "The single path",
		ScenarioID: "AC-3.2",
		Title:      "Helper runs in caller transaction, so rolled-back write leaves no entry",
		Order:      121,
	},

	// [4] Survival
	"TestAC4_1_DeletingReservationLeavesAuditEntriesInPlace": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "Survival",
		ScenarioID: "AC-4.1",
		Title:      "Deleting a reservations row leaves its audit entries in place",
		Order:      130,
	},
	"TestAC4_2_NoForeignKeysToReservationsPaymentsOrCustomers": {
		Domain:     "ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		Section:    "Survival",
		ScenarioID: "AC-4.2",
		Title:      "audit_logs has no foreign key to reservations, payments or customers",
		Order:      131,
	},

	// =========================================================================
	// ISSUE 4: Platform, Secrets, Seed Data and Retention Fields - 3 Acceptance Criteria Sections
	// =========================================================================

	// [1] Seed
	"TestAC1_1_RunningSeedCreatesInitialRoomRateHoursAndStaffAdmin": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Seed",
		ScenarioID: "AC-1.1",
		Title:      "Running seed creates room type with rate, room, 7 opening hours & staff admin",
		Order:      150,
	},
	"TestAC1_2_EveryOpeningHoursRowHas1800To0000": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Seed",
		ScenarioID: "AC-1.2",
		Title:      "Every opening_hours row has opens = 18:00 and closes = 00:00",
		Order:      151,
	},
	"TestAC1_3_DepositRequiredIsFalse": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Seed",
		ScenarioID: "AC-1.3",
		Title:      "settings.deposit_required is false (Phase 1, no money moves)",
		Order:      152,
	},
	"TestAC1_4_RunningSeedSecondTimeChangesNothingAndExitsNoError": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Seed",
		ScenarioID: "AC-1.4",
		Title:      "TS-1: Running seed second time changes nothing and exits without error (idempotent)",
		Order:      153,
	},
	"TestAC1_5_RunningSeedAgainstExistingStaffAdminDoesNotAddSecond": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Seed",
		ScenarioID: "AC-1.5",
		Title:      "Running seed against database where staff admin exists does not add a second",
		Order:      154,
	},

	// [2] Secrets
	"TestAC2_1_NoSecretValueInRepositoryImageOrLogs": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Secrets",
		ScenarioID: "AC-2.1",
		Title:      "No secret value appears in repository, built image, or log line",
		Order:      160,
	},
	"TestAC2_2_ApplicationReadsSecretsFromEnvAndFailsLoudlyWhenMissing": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Secrets",
		ScenarioID: "AC-2.2",
		Title:      "TS-2: App reads secrets from environment; missing variable fails loudly at boot",
		Order:      161,
	},
	"TestAC2_3_RotatingSecretRequiresRestartAndNoRebuild": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Secrets",
		ScenarioID: "AC-2.3",
		Title:      "Rotating a secret requires a restart and no rebuild",
		Order:      162,
	},

	// [3] Retention and personal data
	"TestAC3_1_ReservationWrittenTodayHasDeleteAfterSetToBookingPlusFiveYears": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Retention and personal data",
		ScenarioID: "AC-3.1",
		Title:      "TS-3: Reservation written today has delete_after set to booking date + 5 years",
		Order:      170,
	},
	"TestAC3_2_EveryPersonalDataFieldExistsInSchema": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Retention and personal data",
		ScenarioID: "AC-3.2",
		Title:      "Every field listed in personal data inventory exists in schema",
		Order:      171,
	},
	"TestAC3_3_NoColumnAnywhereHoldsBankAccountOrCardNumber": {
		Domain:     "ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		Section:    "Retention and personal data",
		ScenarioID: "AC-3.3",
		Title:      "NFR-10: No column anywhere holds a bank account number or a card number",
		Order:      172,
	},

	// =========================================================================
	// API Documentation & Team Collaboration
	// =========================================================================
	"TestSwaggerUI_Endpoints": {
		Domain:     "API DOCUMENTATION & TEAM COLLABORATION",
		Section:    "Interactive OpenAPI & Discussions",
		ScenarioID: "DOC-1",
		Title:      "OpenAPI 2.0 / 3.0 Specs: Live Swagger UI, JSON, and YAML specs operational",
		Order:      200,
	},
	"TestSwaggerUI_GiscusEmbedded": {
		Domain:     "API DOCUMENTATION & TEAM COLLABORATION",
		Section:    "Interactive OpenAPI & Discussions",
		ScenarioID: "DOC-2",
		Title:      "Interactive Feedback: Giscus GitHub Discussions embedded into Swagger UI",
		Order:      201,
	},

	// =========================================================================
	// PostgreSQL Database Schema & Operational Queries
	// =========================================================================
	"TestKaraokeRoomFinalSchemaAndOperations": {
		Domain:     "POSTGRESQL DATABASE & OPERATIONAL QUERIES",
		Section:    "Karaoke Room Core Queries",
		ScenarioID: "DB-1",
		Title:      "Operating Hours, Free Room Check, Booking & Cancellation Workflow",
		Order:      300,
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

	cmd := exec.Command("go", "test", "-json", "-count=1", "-p", "1", "./test/...")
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
					Section:    "General Tests",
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
		"ISSUE-1: THE SHELF & FRONT DESK (PHASE 1 MVP)",
		"ISSUE-3: IMMUTABLE AUDIT LOG ENGINE",
		"ISSUE-4: PLATFORM, SECRETS, SEED DATA AND RETENTION FIELDS",
		"POSTGRESQL DATABASE & OPERATIONAL QUERIES",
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
		fmt.Println(strings.Repeat("─", 104))

		currentSection := ""
		for _, t := range tests {
			if t.Meta.Section != "" && t.Meta.Section != currentSection {
				currentSection = t.Meta.Section
				fmt.Printf("\n  %s%s📋 %s%s\n", colorBold, colorCyan, currentSection, colorReset)
			}

			elapsedStr := fmt.Sprintf("%.2fms", t.Elapsed*1000)
			if t.Elapsed < 0.001 {
				elapsedStr = "< 1ms"
			}

			indent := "  "
			titleWidth := 78
			if t.Meta.Section != "" {
				indent = "    "
				titleWidth = 76
			}

			if t.Passed {
				passedCount++
				fmt.Printf("%s%s✔ [PASS]%s  %s%-7s%s  %-*s %s[%s]%s\n",
					indent,
					colorGreen, colorReset,
					colorBold, t.Meta.ScenarioID, colorReset,
					titleWidth, truncateString(t.Meta.Title, titleWidth),
					colorGray, elapsedStr, colorReset,
				)
			} else {
				failedCount++
				fmt.Printf("%s%s✖ [FAIL]%s  %s%-7s%s  %-*s %s[%s]%s\n",
					indent,
					colorRed, colorReset,
					colorBold, t.Meta.ScenarioID, colorReset,
					titleWidth, truncateString(t.Meta.Title, titleWidth),
					colorRed, elapsedStr, colorReset,
				)
				if len(t.Output) > 0 {
					fmt.Printf("%s      %sDetails:%s\n", indent, colorRed, colorReset)
					for _, line := range t.Output {
						cleanLine := strings.TrimRight(line, "\r\n")
						if cleanLine != "" {
							fmt.Printf("%s      %s| %s%s\n", indent, colorGray, cleanLine, colorReset)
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
	border := strings.Repeat("=", 104)
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println(border)
	fmt.Println("                          🚀 RESERVATION BACKEND ENGINE — ACCEPTANCE TEST REPORT                         ")
	fmt.Println(border)
	fmt.Printf("%s", colorReset)
	fmt.Printf(" %s• Target:%s       Phase 1 MVP (The Shelf, Front Desk, Audit Logging, & Discussions)\n", colorGray, colorReset)
	fmt.Printf(" %s• Multi-Tenancy:%s Database Engine Level (PostgreSQL Row Level Security)\n", colorGray, colorReset)
	fmt.Printf(" %s• Concurrency:%s   Zero Double-Booking Guarantee (PostgreSQL EXCLUDE USING gist)\n", colorGray, colorReset)
	fmt.Printf(" %s• Timezone:%s      Strictly Enforced Asia/Bangkok (UTC+7)\n", colorGray, colorReset)
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println(border)
	fmt.Printf("%s\n", colorReset)
}

func printSummary(passed, failed, total int, elapsed time.Duration) {
	border := strings.Repeat("=", 104)
	fmt.Printf("%s%s", colorBold, colorCyan)
	fmt.Println(border)
	fmt.Println("                                            📊 SUMMARY STATISTICS                                            ")
	fmt.Println(border)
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
	fmt.Println(border)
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
