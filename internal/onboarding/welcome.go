// Package onboarding provides tier-aware welcome flows and feature discovery
// for new and upgrading Azath users.
package onboarding

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/azathsh/azath/internal/features"
	"github.com/azathsh/azath/internal/license"
	"github.com/azathsh/azath/internal/tier"
)

// WelcomeFlow handles the initial user experience
type WelcomeFlow struct {
	tier    tier.Tier
	isNew   bool
	isTrial bool
}

// NewWelcomeFlow creates a welcome flow for the current tier
func NewWelcomeFlow() *WelcomeFlow {
	return &WelcomeFlow{
		tier:  license.GetCurrentTier(),
		isNew: isFirstRun(),
	}
}

// ShowWelcome displays the appropriate welcome message
func (w *WelcomeFlow) ShowWelcome() {
	if w.isNew {
		w.showFirstRunWelcome()
	} else {
		w.showReturningWelcome()
	}
}

// showFirstRunWelcome displays the initial onboarding experience
func (w *WelcomeFlow) showFirstRunWelcome() {
	printBanner()

	switch w.tier {
	case tier.CoreTier:
		w.showCoreWelcome()
	case tier.ProTier:
		w.showProWelcome()
	case tier.EnterpriseTier:
		w.showEnterpriseWelcome()
	}

	markFirstRunComplete()
}

// showReturningWelcome displays a shorter welcome for returning users
func (w *WelcomeFlow) showReturningWelcome() {
	// Only show if tier changed or significant update
	if hasTierChanged() {
		w.showTierChangeWelcome()
	}
}

// showCoreWelcome welcomes new free tier users
func (w *WelcomeFlow) showCoreWelcome() {
	fmt.Println()
	fmt.Printf("  Welcome to %s! You're on the %s tier.\n",
		"🏰 Azath",
		"CORE (Free)")
	fmt.Println()

	fmt.Println("  🚀 Quick Start:")
	fmt.Println()
	fmt.Println("    1. Initialize in your repository:")
	fmt.Printf("       azath init\n")
	fmt.Println()
	fmt.Println("    2. Scan your code for secrets:")
	fmt.Printf("       azath scan-all .\n")
	fmt.Println()
	fmt.Println("    3. Watch files during development:")
	fmt.Printf("       azath watch")
	fmt.Println()

	fmt.Println("  ✨ Available features:")
	fmt.Println("    • 100+ built-in secret detection patterns")
	fmt.Println("    • Git pre-commit hooks")
	fmt.Println("    • Real-time file watching")
	fmt.Println("    • Claude Desktop integration (MCP)")
	fmt.Println()

	// Feature discovery prompt
	w.showProTeaser()
}

// showProWelcome welcomes new Pro tier users
func (w *WelcomeFlow) showProWelcome() {
	fmt.Println()
	fmt.Printf("  🎉 Welcome to %s!\n", "🏰 Azath PRO")
	fmt.Println()

	if w.isTrial {
		fmt.Println("  You're on a 14-day free trial of PRO features.")
		fmt.Println()
	}

	fmt.Println("  🚀 Pro Quick Start:")
	fmt.Println()
	fmt.Println("    1. Login to cloud dashboard:")
	fmt.Printf("       azath login\n")
	fmt.Println()
	fmt.Println("    2. Scan and push to cloud:")
	fmt.Printf("       azath scan-all . && azath push\n")
	fmt.Println()
	fmt.Println("    3. Add custom patterns:")
	fmt.Printf("       azath patterns add \"Internal Key\" --regex \"...\"\n")
	fmt.Println()

	fmt.Println("  ✨ Your PRO features:")
	fmt.Println("    ✓ Cloud dashboard with scan history")
	fmt.Println("    ✓ AI-powered false positive reduction")
	fmt.Println("    ✓ Custom detection patterns")
	fmt.Println("    ✓ Team policy sharing")
	fmt.Println("    ✓ Priority email support")
	fmt.Println()

	fmt.Printf("  View dashboard: https://dashboard.azath.sh\n")
	fmt.Println()
}

// showEnterpriseWelcome welcomes new Enterprise users
func (w *WelcomeFlow) showEnterpriseWelcome() {
	fmt.Println()
	fmt.Printf("  🏢 Welcome to %s!\n", "🏰 Azath Enterprise")
	fmt.Println()

	fmt.Println("  Your organization has access to the complete Azath platform.")
	fmt.Println()

	fmt.Println("  🚀 Enterprise Quick Start:")
	fmt.Println()
	fmt.Println("    1. Setup organization policies:")
	fmt.Printf("       azath policy apply\n")
	fmt.Println()
	fmt.Println("    2. Configure CI/CD integration:")
	fmt.Printf("       See: %s\n", theme.Info("https://docs.azath.sh/cicd"))
	fmt.Println()
	fmt.Println("    3. Review audit logs:")
	fmt.Printf("       azath audit view\n")
	fmt.Println()

	fmt.Println("  ✨ Your Enterprise features:")
	fmt.Println("    ✓ Organization-wide security policies")
	fmt.Println("    ✓ CI/CD integration (GitHub, GitLab, Jenkins)")
	fmt.Println("    ✓ Audit logs & compliance reports")
	fmt.Println("    ✓ SSO/SAML authentication")
	fmt.Println("    ✓ Secret remediation workflows")
	fmt.Println("    ✓ Self-hosted deployment option")
	fmt.Println("    ✓ Dedicated support")
	fmt.Println()

	fmt.Printf("  Admin dashboard: https://admin.azath.sh\n")
	fmt.Println()
}

// showProTeaser shows upgrade teaser for Core users
func (w *WelcomeFlow) showProTeaser() {
	fmt.Println()
	fmt.Println("  ╭─────────────────────────────────────────────────────────╮")
	fmt.Println("  │  ✨ Unlock more with Azath PRO                          │")
	fmt.Println("  ├─────────────────────────────────────────────────────────┤")
	fmt.Println("  │                                                         │")
	fmt.Println("  │  • Cloud dashboard with scan history & trends           │")
	fmt.Println("  │  • AI-powered detection (80% fewer false positives)     │")
	fmt.Println("  │  • Custom patterns for your organization's secrets      │")
	fmt.Println("  │  • Team policies and shared configurations              │")
	fmt.Println("  │  • Priority email support                               │")
	fmt.Println("  │                                                         │")
	fmt.Println("  │  Starting at $10/month • 14-day free trial              │")
	fmt.Println("  │                                                         │")
	fmt.Println("  │  Learn more: https://azath.sh/pro                       │")
	fmt.Println("  ╰─────────────────────────────────────────────────────────╯")
	fmt.Println()
}

// showTierChangeWelcome handles tier upgrade/downgrade
func (w *WelcomeFlow) showTierChangeWelcome() {
	previousTier := getPreviousTier()
	currentTier := w.tier

	if currentTier > previousTier {
		// Upgrade
		fmt.Println()
		fmt.Printf("  🎉 Congratulations! You've upgraded to %s!\n",
			currentTier.String())
		fmt.Println()

		switch currentTier {
		case tier.ProTier:
			fmt.Println("  New features now available:")
			fmt.Println("    • azath login   - Connect to cloud dashboard")
			fmt.Println("    • azath push    - Sync findings to cloud")
			fmt.Println("    • azath history - View scan history")
			fmt.Println("    • azath patterns - Manage custom patterns")
		case tier.EnterpriseTier:
			fmt.Println("  New features now available:")
			fmt.Println("    • azath policy  - Organization policies")
			fmt.Println("    • azath audit   - Compliance & audit logs")
			fmt.Println("    • azath remediate - Secret remediation")
		}
		fmt.Println()
	}
}

// FeatureDiscovery prompts users to discover new features
func (w *WelcomeFlow) FeatureDiscovery(feature tier.Feature) {
	if !w.tierMgr.HasFeature(feature) {
		return
	}

	// Only show discovery prompt once per feature
	if hasSeenFeature(feature) {
		return
	}

	meta, ok := tier.FeatureRegistry[feature]
	if !ok {
		return
	}

	fmt.Println()
	fmt.Printf("  💡 %s\n", theme.Header("New Feature Discovered!"))
	fmt.Printf("  You've unlocked: %s\n", theme.Emphasis(meta.Name))
	fmt.Printf("  %s\n", meta.Description)
	fmt.Println()
	fmt.Println("  Try it now:")

	// Show usage hint based on feature
	switch feature {
	case tier.FeatureCloudSync:
		fmt.Printf("    %s\n", theme.Info("azath push"))
	case tier.FeatureCustomPatterns:
		fmt.Printf("    azath patterns list\n")
	case tier.FeatureHistoryTracking:
		fmt.Printf("    azath history\n")
	case tier.FeatureTeamPolicies:
		fmt.Printf("    azath policy status\n")
	}

	fmt.Println()
	markFeatureSeen(feature)
}

// ShowFeatureComparison displays a tier comparison table
func ShowFeatureComparison() {
	fmt.Println()
	fmt.Println("🏰 Azath Feature Comparison")
	fmt.Println()

	// Core tier
	fmt.Printf("  🟢 CORE (Free)\n")
	fmt.Println("  " + strings.Repeat("─", 50))
	fmt.Println("    ✓ Basic secret scanning (100+ patterns)")
	fmt.Println("    ✓ Git pre-commit hooks")
	fmt.Println("    ✓ File watching")
	fmt.Println("    ✓ MCP server for Claude")
	fmt.Println("    ✓ Community support")
	fmt.Println()

	// Pro tier
	fmt.Printf("  🔵 PRO ($10/user/month)\n")
	fmt.Println("  " + strings.Repeat("─", 50))
	fmt.Println("    ✓ Everything in Core, plus:")
	fmt.Println("    ✓ Cloud dashboard & sync")
	fmt.Println("    ✓ AI-powered detection")
	fmt.Println("    ✓ Custom patterns")
	fmt.Println("    ✓ Scan history & trends")
	fmt.Println("    ✓ Team policies")
	fmt.Println("    ✓ Priority support")
	fmt.Println()

	// Enterprise tier
	fmt.Printf("  🟣 ENTERPRISE ($49/user/month)\n")
	fmt.Println("  " + strings.Repeat("─", 50))
	fmt.Println("    ✓ Everything in Pro, plus:")
	fmt.Println("    ✓ CI/CD integrations")
	fmt.Println("    ✓ Organization policies")
	fmt.Println("    ✓ Audit logs & compliance")
	fmt.Println("    ✓ SSO/SAML")
	fmt.Println("    ✓ Secret remediation")
	fmt.Println("    ✓ Self-hosted option")
	fmt.Println("    ✓ Dedicated support")
	fmt.Println()

	fmt.Printf("  Upgrade: https://azath.sh/upgrade\n")
	fmt.Println()
}

// PromptUpgrade asks user if they want to upgrade (interactive)
func PromptUpgrade(targetTier tier.Tier) bool {
	fmt.Println()

	var prompt string
	switch targetTier {
	case tier.ProTier:
		prompt = "Would you like to start a free trial of Azath PRO? (y/n): "
	case tier.EnterpriseTier:
		prompt = "Would you like to contact sales about Enterprise? (y/n): "
	}

	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	return response == "y" || response == "yes"
}

// ShowTrialBanner shows trial status banner
func ShowTrialBanner(daysRemaining int) {
	fmt.Println()

	if daysRemaining > 3 {
		fmt.Printf("  %s PRO Trial: %d days remaining %s\n",
			theme.Info("ℹ"),
			daysRemaining,
			theme.Muted("(azath login to continue)"))
	} else {
		fmt.Printf("  %s PRO Trial: %d days remaining! %s\n",
			theme.Warning("⚠"),
			daysRemaining,
			theme.Warning("Subscribe to keep PRO features"))
	}
	fmt.Println()
}

// ShowExpiredTrial shows message when trial expires
func ShowExpiredTrial() {
	fmt.Println()
	fmt.Println(theme.Azath("  ╭─────────────────────────────────────────────────────────╮"))
	fmt.Println(theme.Azath("  │") + "  ⏰ Trial Expired                                        " + theme.Azath("│"))
	fmt.Println(theme.Azath("  ├─────────────────────────────────────────────────────────┤"))
	fmt.Println(theme.Azath("  │") + "  Your PRO trial has ended. You've been reverted to       " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "  the free CORE tier.                                     " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "                                                         " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "  PRO features are now disabled:                          " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "    • Cloud sync paused                                   " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "    • Custom patterns disabled                            " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "    • Scan history not available                          " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "                                                         " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "  Upgrade now to restore access:                         " + theme.Azath("│"))
	fmt.Printf(theme.Azath("  │")+"    %s%-43s"+theme.Azath("│\n"), theme.Info("https://azath.sh/upgrade"), "")
	fmt.Println(theme.Azath("  ╰─────────────────────────────────────────────────────────╯"))
	fmt.Println()
}

// Helper functions

func printBanner() {
	fmt.Println()
	fmt.Println(theme.Azath("  ╭─────────────────────────────────────────────────────────╮"))
	fmt.Println(theme.Azath("  │") + "                                                         " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "     🏰  AZATH  -  Secret Scanner & Protector             " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "                                                         " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "     Protect your API keys, tokens, and credentials       " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "     from leaking into git repositories.                  " + theme.Azath("│"))
	fmt.Println(theme.Azath("  │") + "                                                         " + theme.Azath("│"))
	fmt.Println(theme.Azath("  ╰─────────────────────────────────────────────────────────╯"))
}

func isFirstRun() bool {
	// Check for first run marker file
	markerPath, err := getMarkerPath(".first_run")
	if err != nil {
		return false
	}
	_, err = os.Stat(markerPath)
	return os.IsNotExist(err)
}

func markFirstRunComplete() {
	markerPath, err := getMarkerPath(".first_run")
	if err != nil {
		return
	}
	os.WriteFile(markerPath, []byte("completed"), 0600)
}

func hasTierChanged() bool {
	// Compare current tier with stored tier
	return false // Placeholder
}

func getPreviousTier() features.Tier {
	// Read previous tier from storage
	return features.CoreTier // Placeholder
}

func hasSeenFeature(feature features.Feature) bool {
	markerPath, err := getMarkerPath(fmt.Sprintf(".feature_%s", feature))
	if err != nil {
		return false
	}
	_, err = os.Stat(markerPath)
	return err == nil
}

func markFeatureSeen(feature features.Feature) {
	markerPath, err := getMarkerPath(fmt.Sprintf(".feature_%s", feature))
	if err != nil {
		return
	}
	os.WriteFile(markerPath, []byte("seen"), 0600)
}

func getMarkerPath(filename string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/.config/azath/%s", home, filename), nil
}

// Global welcome flow
var globalWelcome *WelcomeFlow

// Init initializes the global welcome flow
func Init() {
	globalWelcome = NewWelcomeFlow()
}

// Show displays the welcome flow
func Show() {
	if globalWelcome == nil {
		Init()
	}
	globalWelcome.ShowWelcome()
}

// DiscoverFeature shows feature discovery for a feature
func DiscoverFeature(feature features.Feature) {
	if globalWelcome == nil {
		Init()
	}
	globalWelcome.FeatureDiscovery(feature)
}
