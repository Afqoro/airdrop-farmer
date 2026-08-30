package classify

import "strings"

// Level adalah hasil klasifikasi kelayakan garap sebuah berita airdrop.
type Level string

const (
	// Actionable = ada sinyal kuat (pengumuman, snapshot, claim, testnet, dll).
	Actionable Level = "actionable"
	// Speculation = mengandung kata spekulasi/rumor/prediksi.
	Speculation Level = "speculation"
	// Unclear = netral; perlu pengecekan manual.
	Unclear Level = "unclear"
)

// Kata sinyal spekulasi. Dipadding spasi agar match kata utuh
// (kecuali prefix seperti "anticipat" yang sengaja menangkap fleksi kata).
var speculationSignals = []string{
	" speculation ", " speculate ", " speculative ",
	" rumor ", " rumors ", " rumour ", " rumored ", " rumoured ",
	" might ", " may ", " could ",
	" expected to ", " anticipat", " predict", " analyst",
	" hints ", " teases ", " possibly ", " eyes ",
}

// Kata sinyal actionable (prefix match: "announce" menangkap "announces/announcement").
var actionSignals = []string{
	" announce", " launch", " snapshot", " claim", " claims",
	" eligible", " eligibility", " testnet", " reward", " rewards",
	" distribute", " distribution", " tge", " token generation",
	" criteria", " confirm", " allocation", " check your",
	" register", " registration", " mint", " quest", " points",
}

// Classify menilai judul berita: actionable, spekulasi, atau belum jelas.
// Sinyal spekulasi dicek DULU — headline "X speculates about airdrop launch"
// harus tetap spekulasi meskipun mengandung kata "airdrop launch".
func Classify(title string) (Level, []string) {
	// Normalisasi: tanda baca -> spasi, lowercase, spasi ganda dirapatkan.
	// Supaya "Rumor:" / "launch!" / "announces," tetap kepatok sebagai kata utuh.
	lower := strings.ToLower(title)
	var b strings.Builder
	for _, c := range lower {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		} else {
			b.WriteRune(' ')
		}
	}
	t := " " + strings.Join(strings.Fields(b.String()), " ") + " "
	var hits []string
	for _, k := range speculationSignals {
		if strings.Contains(t, k) {
			hits = append(hits, strings.TrimSpace(k))
		}
	}
	if len(hits) > 0 {
		return Speculation, hits
	}
	for _, k := range actionSignals {
		if strings.Contains(t, k) {
			hits = append(hits, strings.TrimSpace(k))
		}
	}
	if len(hits) > 0 {
		return Actionable, hits
	}
	return Unclear, nil
}

// Icon mengembalikan emoji penanda untuk level.
func Icon(l Level) string {
	switch l {
	case Actionable:
		return "✅"
	case Speculation:
		return "⚠️"
	default:
		return "❔"
	}
}

// Label deskripsi singkat level.
func Label(l Level) string {
	switch l {
	case Actionable:
		return "actionable"
	case Speculation:
		return "spekulasi"
	default:
		return "belum jelas"
	}
}
