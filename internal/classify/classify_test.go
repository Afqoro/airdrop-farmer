package classify

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		title string
		want  Level
	}{
		{"Hyperliquid Airdrop Speculation Rises After Progress Map Release", Speculation},
		{"New Airdrop Announced: Register Before Snapshot Date", Actionable},
		{"XYZ Protocol Opens Testnet with Reward Points for Early Users", Actionable},
		{"Bitcoin Price Dips Below 92K Amid Market Uncertainty", Unclear},
		{"Analyst Predicts Major Airdrop Could Come Next Quarter", Speculation},
		{"Claim Your Tokens: Eligibility Check Now Live", Actionable},
		{"Rumor: Secret Token Launch Next Week", Speculation},
		{"Ethereum Network Usage Hits Record Daily Transactions", Unclear},
	}

	for _, c := range cases {
		got, hits := Classify(c.title)
		if got != c.want {
			t.Errorf("Classify(%q) = %q (hits: %v), want %q", c.title, got, hits, c.want)
		}
	}
}

func TestIcon(t *testing.T) {
	if Icon(Actionable) != "✅" {
		t.Error("Actionable icon mismatch")
	}
	if Icon(Speculation) != "⚠️" {
		t.Error("Speculation icon mismatch")
	}
	if Icon(Unclear) != "❔" {
		t.Error("Unclear icon mismatch")
	}
}
