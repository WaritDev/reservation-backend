package display

import (
	"database/sql"
	"fmt"
	"strings"

	"reservation-backend/internal/config"

	"github.com/gofiber/fiber/v2"
)

// ANSI Color Codes
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Red     = "\033[31m"
	BgGreen = "\033[42m\033[30m\033[1m"
	BgRed   = "\033[41m\033[37m\033[1m"
)

// PrintBanner outputs an aesthetic, formatted terminal & Docker dashboard
func PrintBanner(app *fiber.App, cfg *config.Config, db *sql.DB) {
	// 1. Health & Database Check
	isHealthy := true
	dbStatusBadge := "● UP"
	dbMsg := "Connected & Ready"

	if db == nil {
		isHealthy = false
		dbStatusBadge = "● DOWN"
		dbMsg = "Database connection is nil"
	} else if err := db.Ping(); err != nil {
		isHealthy = false
		dbStatusBadge = "● DOWN"
		dbMsg = "Connection unreachable: " + err.Error()
	}

	systemStatusBadge := fmt.Sprintf("%s HEALTHY %s", BgGreen, Reset)
	if !isHealthy {
		systemStatusBadge = fmt.Sprintf("%s DEGRADED %s", BgRed, Reset)
	}

	// 2. Compute Handlers & Routes
	handlersCount := app.HandlersCount()
	rawRoutes := app.GetRoutes(true)

	type RouteItem struct {
		Method   string
		Path     string
		Handlers int
	}

	var activeRoutes []RouteItem
	seen := make(map[string]bool)

	for _, r := range rawRoutes {
		if r.Path == "" || r.Method == "HEAD" || r.Path == "/favicon.ico" {
			continue
		}
		key := fmt.Sprintf("%s %s", r.Method, r.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		activeRoutes = append(activeRoutes, RouteItem{
			Method:   r.Method,
			Path:     r.Path,
			Handlers: len(r.Handlers),
		})
	}

	// 3. Render Terminal Dashboard
	boxWidth := 70
	divider := strings.Repeat("─", boxWidth)

	fmt.Println()
	fmt.Printf("%s┌%s┐%s\n", Cyan, divider, Reset)
	fmt.Printf("%s│%s%s%s│%s\n", Cyan, Bold+White, centerText("ROOM RESERVATION BACKEND ENGINE", boxWidth), Cyan, Reset)
	fmt.Printf("%s│%s%s%s│%s\n", Cyan, Dim+White, centerText("Clean Architecture • Go Fiber v2 • Raw PostgreSQL", boxWidth), Cyan, Reset)
	fmt.Printf("%s├%s┤%s\n", Cyan, divider, Reset)

	// Info Rows
	fmt.Printf("%s│%s  %-18s : %s%-47s%s│%s\n", Cyan, Reset, "Application", Bold+White, cfg.App.Name+" (v"+cfg.App.Version+")", Cyan, Reset)
	fmt.Printf("%s│%s  %-18s : %s%-47s%s│%s\n", Cyan, Reset, "Environment", Yellow, cfg.App.Env, Cyan, Reset)
	fmt.Printf("%s│%s  %-18s : %s%-47s%s│%s\n", Cyan, Reset, "Server Port", Bold+Cyan, "http://localhost:"+cfg.App.Port, Cyan, Reset)
	fmt.Printf("%s│%s  %-18s : %s%-47s%s│%s\n", Cyan, Reset, "Timezone", White, "Asia/Bangkok (UTC+7)", Cyan, Reset)
	fmt.Printf("%s├%s┤%s\n", Cyan, divider, Reset)

	// Health & Engine Status
	dbColor := Green
	if !isHealthy {
		dbColor = Red
	}
	dbLine := fmt.Sprintf("%s%s%s (%s - %s)", dbColor, dbStatusBadge, Reset, strings.ToUpper(cfg.Database.Driver), dbMsg)

	fmt.Printf("%s│%s  %-18s : %-56s%s│%s\n", Cyan, Reset, "System Health", systemStatusBadge, Cyan, Reset)
	fmt.Printf("%s│%s  %-18s : %-56s%s│%s\n", Cyan, Reset, "Database Engine", dbLine, Cyan, Reset)
	fmt.Printf("%s│%s  %-18s : %s%-47s%s│%s\n", Cyan, Reset, "Health Endpoint", Green, "http://localhost:"+cfg.App.Port+"/health", Cyan, Reset)
	fmt.Printf("%s├%s┤%s\n", Cyan, divider, Reset)

	// Metrics Summary
	metrics := fmt.Sprintf("Total Handlers: %s%d%s  │  Active Routes: %s%d%s", Bold+Green, handlersCount, Reset, Bold+Green, len(activeRoutes), Reset)
	fmt.Printf("%s│%s  %-77s%s│%s\n", Cyan, Reset, metrics, Cyan, Reset)

	// Route Table Header (8 + 48 + 10 = 66 + 4 separators = 70)
	c1 := 8
	c2 := 48
	c3 := 10
	fmt.Printf("%s├%s┬%s┬%s┤%s\n", Cyan, strings.Repeat("─", c1), strings.Repeat("─", c2), strings.Repeat("─", c3), Reset)
	fmt.Printf("%s│%s %-6s %s│%s %-46s %s│%s %-8s %s│%s\n",
		Cyan, Bold+White, "METHOD",
		Cyan, Bold+White, "ROUTE PATH",
		Cyan, Bold+White, "HANDLERS",
		Cyan, Reset)
	fmt.Printf("%s├%s┼%s┼%s┤%s\n", Cyan, strings.Repeat("─", c1), strings.Repeat("─", c2), strings.Repeat("─", c3), Reset)

	// Route Table Rows
	for _, rt := range activeRoutes {
		methodColor := colorMethod(rt.Method)
		fmt.Printf("%s│%s %s%-6s%s %s│%s %-46s %s│%s    %-5d %s│%s\n",
			Cyan, Reset,
			methodColor+Bold, rt.Method, Reset,
			Cyan, Reset,
			rt.Path,
			Cyan, Reset,
			rt.Handlers,
			Cyan, Reset)
	}

	fmt.Printf("%s└%s┴%s┴%s┘%s\n", Cyan, strings.Repeat("─", c1), strings.Repeat("─", c2), strings.Repeat("─", c3), Reset)
	fmt.Printf(" %s🚀 Server is listening and ready for requests. Press Ctrl+C to terminate.%s\n\n", Dim+White, Reset)
}

func colorMethod(method string) string {
	switch method {
	case "GET":
		return Green
	case "POST":
		return Cyan
	case "PUT":
		return Yellow
	case "DELETE":
		return Red
	case "PATCH":
		return Magenta
	default:
		return White
	}
}

func centerText(s string, width int) string {
	if len(s) >= width {
		return s
	}
	leftPad := (width - len(s)) / 2
	rightPad := width - len(s) - leftPad
	return strings.Repeat(" ", leftPad) + s + strings.Repeat(" ", rightPad)
}
