package cli

import "fmt"

// ANSI color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[37m"
	ColorBold   = "\033[1m"
)

// Helper functions for colored output
func colorize(color, text string) string {
	return color + text + ColorReset
}

// Success message (green)
func Success(text string) {
	fmt.Println(colorize(ColorGreen, "[OK] "+text))
}

// Error message (red)
func Error(text string) {
	fmt.Println(colorize(ColorRed, "[ERROR] "+text))
}

// Warning message (yellow)
func Warning(text string) {
	fmt.Println(colorize(ColorYellow, "[WARN] "+text))
}

// Info message (blue)
func Info(text string) {
	fmt.Println(colorize(ColorBlue, "[INFO] "+text))
}

// Action message (cyan)
func Action(text string) {
	fmt.Println(colorize(ColorCyan, "[ACTION] "+text))
}

// Detail message (gray, indented)
func Detail(text string) {
	fmt.Println(colorize(ColorGray, "  "+text))
}

// Title message (bold blue)
func Title(text string) {
	fmt.Println(colorize(ColorBold+ColorBlue, text))
}

// Subtitle with separator
func Subtitle(text string) {
	fmt.Println()
	fmt.Println(colorize(ColorBold, text))
	fmt.Println(colorize(ColorGray, "========================================"))
}

// Command suggestion (cyan with gray description)
func Suggest(command, description string) {
	fmt.Printf("%s %s\n", 
		colorize(ColorCyan, "TIP: "+command),
		colorize(ColorGray, "# "+description))
}

// Progress indicator
func Progress(text string) {
	fmt.Print(colorize(ColorBlue, "[PROGRESS] "+text+"... "))
}

// Complete progress (call after Progress)
func Done() {
	fmt.Println(colorize(ColorGreen, "Done"))
}

// Failed progress (call after Progress)
func Failed() {
	fmt.Println(colorize(ColorRed, "Failed"))
}
