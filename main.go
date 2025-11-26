package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/playwright-community/playwright-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("❌ Error during headless download: %v", err)
	}
}

func run() error {
	// --- Playwright Setup ---
	pw, err := playwright.Run()
	if err != nil {
		return err
	}
	defer pw.Stop()

	// STEALTH CONFIGURATION: Launch browser with options to avoid bot detection
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(false), // Run with visible browser (helps bypass detection)
		Args: []string{
			"--disable-blink-features=AutomationControlled", // Remove automation indicators
		},
	})
	if err != nil {
		return err
	}
	defer browser.Close()

	// CONTEXT CONFIGURATION: Set up a browser context with realistic settings
	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		// USER AGENT SPOOFING: Pretend to be a real Chrome browser on Windows
		UserAgent: playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),

		// VIEWPORT: Set a common screen resolution
		Viewport: &playwright.Size{
			Width:  1920,
			Height: 1080,
		},

		// LOCALE AND TIMEZONE: Appear as a user from a specific location
		Locale:     playwright.String("en-US"),
		TimezoneId: playwright.String("America/New_York"),

		// PERMISSIONS: Grant necessary permissions
		Permissions: []string{"geolocation"},

		// EXTRA HTTP HEADERS: Add headers that real browsers send
		ExtraHttpHeaders: map[string]string{
			"Accept-Language": "en-US,en;q=0.9",
		},
	})
	if err != nil {
		return err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return err
	}

	// JAVASCRIPT INJECTION: Override properties that reveal automation
	// This uses the Page.AddInitScript() method to execute code before page loads
	if err := page.AddInitScript(playwright.Script{
		Content: playwright.String(`
			// Remove webdriver property
			Object.defineProperty(navigator, 'webdriver', {
				get: () => undefined
			});
			
			// Override the plugins length
			Object.defineProperty(navigator, 'plugins', {
				get: () => [1, 2, 3, 4, 5]
			});
			
			// Override languages
			Object.defineProperty(navigator, 'languages', {
				get: () => ['en-US', 'en']
			});
		`),
	}); err != nil {
		return err
	}

	// --- Constants & Setup ---
	const targetURL = "https://www.freepik.com/free-vector/hand-drawn-children-book-illustration_72637533.htm#from_element=cross_selling__vector"

	const downloadButtonSelector = `button:has-text("Download")`

	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "." // Fallback to current directory
	}
	downloadPath := filepath.Join(homeDir, "freepik_downloads")

	if err := os.MkdirAll(downloadPath, os.ModePerm); err != nil {
		return err
	}
	log.Printf("➡️ Downloads will be saved to: %s", downloadPath)

	// --- Automation Steps ---
	log.Printf("🌐 Navigating to %s...", targetURL)
	if _, err := page.Goto(targetURL, playwright.PageGotoOptions{
		Timeout:   playwright.Float(60000),
		WaitUntil: playwright.WaitUntilStateNetworkidle, // Wait for network to be idle
	}); err != nil {
		return err
	}

	// Get and print the page title
	title, err := page.Title()
	if err != nil {
		return err
	}
	log.Printf("📄 Page Title: %s", title)

	// Check if we got blocked
	if title == "Access Denied" || title == "Just a moment..." {
		log.Println("⚠️ Page blocked by anti-bot protection. The browser window will stay open.")
		log.Println("💡 Try: Run with headless=false, or implement additional bypass techniques.")
		// Keep browser open to see what's happening
		select {} // Block forever so you can inspect
	}

	log.Println("🖱️ Clicking the 'Download' button...")
	download, err := page.ExpectDownload(func() error {
		return page.Click(downloadButtonSelector, playwright.PageClickOptions{
			Timeout: playwright.Float(10000),
		})
	})
	if err != nil {
		return err
	}

	log.Println("⏳ Download initiated, saving file...")

	filename := download.SuggestedFilename()
	saveFileTo := filepath.Join(downloadPath, filename)
	if err := download.SaveAs(saveFileTo); err != nil {
		return err
	}

	if err := download.Failure(); err != nil {
		log.Printf("⚠️ Download failed during transfer: %v", err)
		return err
	}

	log.Printf("✅ Success! File saved as: %s", saveFileTo)
	return nil
}
