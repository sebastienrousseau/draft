// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

// treeFiles maps every file under root to its content, by relative path.
func treeFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(root, p)
		files[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func assertSameTree(t *testing.T, before, after map[string]string) {
	t.Helper()
	for name, content := range before {
		if got, ok := after[name]; !ok || got != content {
			t.Errorf("%s was lost or changed (still there: %v)", name, ok)
		}
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			t.Errorf("%s was left behind", name)
		}
	}
}

func mustVerify(t *testing.T, path string) {
	t.Helper()
	var out, errb strings.Builder
	if code := run([]string{"--verify", path}, &out, &errb); code != 0 {
		t.Errorf("%s no longer verifies (%d):\n%s%s", filepath.Base(path), code, out.String(), errb.String())
	}
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// swap replaces a seam for the length of a test.
func swap[T any](t *testing.T, seam *T, with T) {
	t.Helper()
	old := *seam
	*seam = with
	t.Cleanup(func() { *seam = old })
}

// Rescheduling one article used to delete the whole day, every other article
// in it included (F124). The second set's name starts with the first's, as the
// "-2" of a repeated title does, so a bare prefix match would take it as well.
func TestRescheduleLeavesEverythingElseOfTheDay(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	first := makeRealSet(t, drafts, "")
	second := makeRealSet(t, drafts, "")
	day := filepath.Dir(filepath.Dir(first))
	firstStem := strings.TrimSuffix(filepath.Base(first), "-final.md")
	secondStem := strings.TrimSuffix(filepath.Base(second), "-final.md")
	if !strings.HasPrefix(secondStem, firstStem) {
		t.Fatalf("the sets should share a prefix: %s, %s", firstStem, secondStem)
	}
	put(t, filepath.Join(day, "images", "figure.png"), "png")
	put(t, filepath.Join(day, "notes.txt"), "mine")
	put(t, filepath.Join(day, "final", "extra.txt"), "mine too")
	before := treeFiles(t, day)

	var out, errb strings.Builder
	if code := run([]string{"reschedule", first, "--to", "2031-01-05"}, &out, &errb); code != 0 {
		t.Fatalf("reschedule failed (%d): %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "left in "+day) {
		t.Errorf("the files that stay are not mentioned: %q", errb.String())
	}
	moved := strings.TrimSpace(out.String())
	for name := range before {
		base := filepath.Base(name)
		if strings.HasPrefix(base, firstStem) && !strings.HasPrefix(base, secondStem) {
			delete(before, name)
		}
	}
	// The first set's ledger is named by its run, and goes with its manifest.
	newDay := filepath.Dir(filepath.Dir(moved))
	ledgers := 0
	for name := range treeFiles(t, newDay) {
		if strings.HasSuffix(name, pipeline.LedgerJSONSuffix) || strings.HasSuffix(name, pipeline.LedgerSuffix) {
			delete(before, name)
			ledgers++
		}
	}
	if ledgers != 2 {
		t.Errorf("%d ledger files moved with the set, want its JSON and its text view", ledgers)
	}
	assertSameTree(t, before, treeFiles(t, day))
	mustVerify(t, moved)
	mustVerify(t, second)
	if info, err := os.Stat(newDay); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o755) {
		t.Errorf("the new day should be an ordinary folder: %v, %v", info, err)
	}
}

// A corrected article's manifest names its correction log, so the log keeps
// its name, its text and its privacy, on a second move as on the first.
func TestRescheduleKeepsACorrectionLogWithItsArticle(t *testing.T) {
	day, stem := writeSet(t, "corrected", false)
	put(t, filepath.Join(day, "yaml", stem+"-frontmatter.yaml"), "---\ntitle: \"T\"\n---\n")
	log := `{"changes":[]}`
	sum := sha256.Sum256([]byte(log))
	name := stem + "-factcheck-1.json"
	logPath := filepath.Join(day, "provenance", name)
	put(t, logPath, log)
	if err := os.Chmod(logPath, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(provenance.NewManifest(provenance.ManifestInput{
		Body: "corrected\n", CorrectionLog: &provenance.Source{Path: name, SHA256: hex.EncodeToString(sum[:])},
	}))
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(day, "provenance", stem+"-c2pa.json"), string(manifest))

	set := filepath.Join(day, "final", stem+"-final.md")
	for _, to := range []string{"2031-01-05", "2031-01-06"} {
		var out, errb strings.Builder
		if code := run([]string{"reschedule", set, "--to", to}, &out, &errb); code != 0 {
			t.Fatalf("to %s = %d, %s", to, code, errb.String())
		}
		set = strings.TrimSpace(out.String())
		mustVerify(t, set)
		info, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(set)), "provenance", name))
		if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
			t.Fatalf("to %s: correction log %v, %v", to, info, err)
		}
	}
}

// Before 0.0.53 a manifest recorded the ledger's digest and not its name.
func TestRescheduleFindsAnUnnamedLedgerByDigest(t *testing.T) {
	day := t.TempDir()
	sum := sha256.Sum256([]byte("mine"))
	manifest, err := json.Marshal(provenance.NewManifest(provenance.ManifestInput{Body: "b\n", LedgerSHA256: hex.EncodeToString(sum[:])}))
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(day, "provenance", "a-c2pa.json"), string(manifest))
	put(t, filepath.Join(day, "one"+pipeline.LedgerSuffix), "mine")
	put(t, filepath.Join(day, "two"+pipeline.LedgerSuffix), "another run's")
	moves := setMoves(reschedulePlan{oldDay: day, oldStem: "a", newStem: "b"})
	if len(moves) != 2 || moves["one"+pipeline.LedgerSuffix] == "" {
		t.Errorf("moves = %v, want the manifest and the first ledger", moves)
	}
}

func TestRescheduleReportsAStagingWriteFailure(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "")
	before := treeFiles(t, drafts)
	// A staging folder that is a file cannot be written into.
	blocked := filepath.Join(t.TempDir(), "file")
	put(t, blocked, "")
	swap(t, &rescheduleTempDir, func(string, string) (string, error) { return blocked, nil })
	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 1 || errb.Len() == 0 {
		t.Errorf("reschedule = %d, %q", code, errb.String())
	}
	assertSameTree(t, before, treeFiles(t, drafts))
}

// Finder leaves a .DS_Store in every folder it opens; it does not keep a day.
func TestRescheduleRemovesTheDayItEmpties(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "")
	day := filepath.Dir(filepath.Dir(set))
	put(t, filepath.Join(day, ".DS_Store"), "x")
	put(t, filepath.Join(day, "final", ".DS_Store"), "x")
	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("reschedule = %d, %q", code, errb.String())
	}
	if _, err := os.Stat(day); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the emptied day is still there: %v", treeFiles(t, day))
	}
}

// A move that failed was reported as done, with the original and the copy
// both deleted (F125). Until the new day is in place nothing may be removed.
func TestRescheduleFailureKeepsTheOriginal(t *testing.T) {
	broken := errors.New("disk says no")
	for name, arrange := range map[string]func(t *testing.T){
		"staging folder": func(t *testing.T) {
			swap(t, &rescheduleTempDir, func(string, string) (string, error) { return "", broken })
		},
		"publishing": func(t *testing.T) {
			swap(t, &rescheduleRename, func(string, string) error { return broken })
		},
		"clearing the target day": func(t *testing.T) {
			swap(t, &rescheduleRemove, func(string) error { return broken })
		},
	} {
		t.Run(name, func(t *testing.T) {
			drafts := filepath.Join(t.TempDir(), "drafts")
			set := makeRealSet(t, drafts, "")
			if err := os.MkdirAll(filepath.Join(drafts, "2031-01-05"), 0o755); err != nil {
				t.Fatal(err)
			}
			before := treeFiles(t, drafts)
			arrange(t)
			var out, errb strings.Builder
			if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 1 || out.Len() != 0 {
				t.Errorf("reschedule = %d, printed %q; want 1 and no path", code, out.String())
			}
			if !strings.Contains(errb.String(), broken.Error()) {
				t.Errorf("the cause is not reported: %q", errb.String())
			}
			assertSameTree(t, before, treeFiles(t, drafts))
		})
	}
}

// Once the new day is in place, an old file that will not go is reported with
// both places named: the article exists twice, and nothing is lost.
func TestRescheduleReportsAnOriginalItCannotRemove(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "")
	swap(t, &rescheduleRemove, func(p string) error {
		if p == set {
			return errors.New("in use")
		}
		return os.Remove(p)
	})
	var out, errb strings.Builder
	code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb)
	if code != 1 || !strings.Contains(errb.String(), "in use") || !strings.Contains(errb.String(), "2031-01-05") {
		t.Fatalf("reschedule = %d, %q", code, errb.String())
	}
	if _, err := os.Stat(set); err != nil {
		t.Error(err)
	}
	finals, _ := filepath.Glob(filepath.Join(drafts, "2031-01-05", "final", "*-final.md"))
	if len(finals) != 1 {
		t.Fatalf("new day holds %v", finals)
	}
	mustVerify(t, finals[0])
}

// A file of the set that cannot be read used to be skipped, then deleted.
func TestRescheduleRefusesASetItCannotReadInFull(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "")
	link := strings.TrimSuffix(set, ".md") + ".html"
	if err := os.Symlink("nowhere", link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 1 {
		t.Errorf("reschedule = %d, %q", code, errb.String())
	}
	if _, err := os.Lstat(link); err != nil {
		t.Error(err)
	}
	mustVerify(t, set)
}

// translation is a translated article as the site stores one: its own title in
// its name, and the English article's address in its feed links.
func translation(day, slug, english string) string {
	return "---\ndate: \"December 24, 2026\"\nlast_reviewed: \"" + day + "\"\nurl: \"https://example.com/fr/" + day + "-" + slug +
		"\"\nitem_link: \"https://example.com/" + english + "/rss.xml\"\npub_date: \"Thu, 24 Dec 2026 00:00:00 +0000\"\n---\n\nLe " + day + "-01, inchangé.\n"
}

// Translations sit beside the set, one folder per language, and move with the
// article they translate; another article's stay with it.
func TestRescheduleMovesTheArticlesOwnTranslations(t *testing.T) {
	const old, to = "2026-12-24", "2031-01-05"
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, old)
	day := filepath.Dir(filepath.Dir(set))
	stem := strings.TrimSuffix(filepath.Base(set), "-final.md")
	mine := filepath.Join(day, "translations", "fr", old+"-mon-titre.md")
	theirs := filepath.Join(day, "translations", "fr", old+"-autre.md")
	put(t, mine, translation(old, "mon-titre", stem))
	put(t, theirs, translation(old, "autre", stem+"-2"))
	put(t, filepath.Join(day, "translations", "de", old+"-mein-titel.md"), translation(old, "mein-titel", stem))
	put(t, filepath.Join(day, "translations", "notes.md"), stem)

	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", to}, &out, &errb); code != 0 {
		t.Fatalf("reschedule = %d, %s", code, errb.String())
	}
	got := treeFiles(t, filepath.Join(drafts, to, "translations"))
	want := map[string]string{
		"fr/" + to + "-mon-titre.md":  "",
		"de/" + to + "-mein-titel.md": "",
	}
	if len(got) != len(want) {
		t.Errorf("translations on the new day: %v", got)
	}
	fr := got["fr/"+to+"-mon-titre.md"]
	for _, s := range []string{
		`date: "January 5, 2031"`, `last_reviewed: "` + to + `"`, `/fr/` + to + `-mon-titre"`,
		`/` + strings.Replace(stem, old, to, 1) + `/rss.xml"`, `pub_date: "Sun, 05 Jan 2031 00:00:00 +0000"`,
		"Le " + old + "-01, inchangé.", // the text is the translator's
	} {
		if !strings.Contains(fr, s) {
			t.Errorf("the French text lacks %q:\n%s", s, fr)
		}
	}
	left := treeFiles(t, day)
	if len(left) != 2 || left["translations/fr/"+old+"-autre.md"] != translation(old, "autre", stem+"-2") {
		t.Errorf("left on the old day: %v", left)
	}
}

// With every translation moved, the old day goes, language folders included.
func TestRescheduleRemovesEmptiedLanguageFolders(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "2026-12-24")
	day := filepath.Dir(filepath.Dir(set))
	stem := strings.TrimSuffix(filepath.Base(set), "-final.md")
	put(t, filepath.Join(day, "translations", "fr", "2026-12-24-a.md"), translation("2026-12-24", "a", stem))
	put(t, filepath.Join(day, "translations", "fr", ".DS_Store"), "x")
	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("reschedule = %d, %s", code, errb.String())
	}
	if isDirectory(day) {
		t.Errorf("the emptied day is still there: %v", treeFiles(t, day))
	}
}

// Windows reports a folder path that is a file as missing, so the file looked
// like a free day and would have been removed to make room.
func TestRescheduleLeavesAFileInTheTargetDaysPlace(t *testing.T) {
	drafts := filepath.Join(t.TempDir(), "drafts")
	set := makeRealSet(t, drafts, "")
	put(t, filepath.Join(drafts, "2031-01-05"), "mine")
	before := treeFiles(t, drafts)
	var out, errb strings.Builder
	if code := run([]string{"reschedule", set, "--to", "2031-01-05"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "not a folder") {
		t.Errorf("reschedule = %d, %q", code, errb.String())
	}
	assertSameTree(t, before, treeFiles(t, drafts))
}
