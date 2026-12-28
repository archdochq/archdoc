package main

import (
	"archdoc.dev/internal/config"
	"archdoc.dev/internal/template"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The acceptance test for the whole tool: a scaffolded repository passes the
// checks its own generated workflow runs.
func TestInitProducesARepositoryThatPassesItsOwnChecks(t *testing.T) {
	dir := t.TempDir()

	out, code := run(t, dir, "init", "--name", "TheGamePanel")
	if code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	if _, code := run(t, dir, "lint"); code != exitOK {
		got, _ := run(t, dir, "lint")
		t.Errorf("lint on a fresh repository exited %d:\n%s", code, got)
	}
	if got, code := run(t, dir, "index", "--check"); code != exitOK {
		t.Errorf("index --check on a fresh repository exited %d:\n%s", code, got)
	}
}

func TestInitWritesEverythingItPromises(t *testing.T) {
	dir := t.TempDir()

	out, code := run(t, dir, "init", "--name", "TheGamePanel", "--license", "mit")
	if code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	for _, want := range []string{
		"archdoc.json", "README.md", "PROCESS.md", "INDEX.md", "GLOSSARY.md", "LICENSE",
		"rfc/.gitkeep", "adr/.gitkeep", "ref/.gitkeep", "term/.gitkeep",
		".github/workflows/archdoc-lint.yml",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(want))); err != nil {
			t.Errorf("%s was not written: %v", want, err)
		}
		if !strings.Contains(out, want) {
			t.Errorf("%s was written but not reported:\n%s", want, out)
		}
	}

	settings, err := os.ReadFile(filepath.Join(dir, "archdoc.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name": "TheGamePanel"`, `"branch": "main"`, `"strict": true`, `"ref_stale_days": 180`} {
		if !strings.Contains(string(settings), want) {
			t.Errorf("archdoc.json is missing %q:\n%s", want, settings)
		}
	}
	licence, _ := os.ReadFile(filepath.Join(dir, "LICENSE"))
	if !strings.Contains(string(licence), "TheGamePanel") {
		t.Errorf("the licence does not name the project:\n%s", licence)
	}
}

func TestInitDefaultsTheNameFromTheDirectory(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "thegamepanel-spec")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if out, code := run(t, dir, "init"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	settings, _ := os.ReadFile(filepath.Join(dir, "archdoc.json"))
	if !strings.Contains(string(settings), `"name": "thegamepanel"`) {
		t.Errorf("the trailing -spec was not removed:\n%s", settings)
	}
}

func TestInitRefusesToRunTwiceAndWritesNothingOnACollision(t *testing.T) {
	dir := t.TempDir()
	if _, code := run(t, dir, "init", "--name", "X"); code != exitOK {
		t.Fatal("first init failed")
	}
	if out, code := run(t, dir, "init", "--name", "X"); code != exitUsage || !strings.Contains(out, "already exists") {
		t.Errorf("second init exited %d with %q", code, out)
	}

	// A collision on any other file must leave the directory untouched.
	fresh := t.TempDir()
	if err := os.WriteFile(filepath.Join(fresh, "README.md"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := run(t, fresh, "init", "--name", "X")
	if code != exitUsage || !strings.Contains(out, "nothing has been written") {
		t.Errorf("exited %d with %q, want a refusal", code, out)
	}
	if _, err := os.Stat(filepath.Join(fresh, "archdoc.json")); err == nil {
		t.Error("archdoc.json was written despite the refusal")
	}
	if kept, _ := os.ReadFile(filepath.Join(fresh, "README.md")); string(kept) != "mine\n" {
		t.Errorf("the existing README was overwritten: %q", kept)
	}
}

func TestInitWritesTheConfigAtTheRepositoryRoot(t *testing.T) {
	top := t.TempDir()
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.email", "t@e.invalid"}, {"config", "user.name", "T"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = top
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	docs := filepath.Join(top, "docs")
	if err := os.Mkdir(docs, 0o755); err != nil {
		t.Fatal(err)
	}

	if out, code := run(t, docs, "init", "--name", "Nested"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	c, err := config.Load(filepath.Join(top, config.Filename))
	if err != nil {
		t.Fatalf("the configuration is not at the repository root: %v", err)
	}
	if c.Root != "docs" {
		t.Errorf("root = %q, want docs: it has to name the distance back down", c.Root)
	}
	if _, err := os.Stat(filepath.Join(docs, config.Filename)); err == nil {
		t.Error("a second configuration was left in the directory init ran in")
	}
	// The documents still land where init was run, which is what root says.
	if _, err := os.Stat(filepath.Join(docs, "rfc")); err != nil {
		t.Errorf("the document directories are not under root: %v", err)
	}

	// GitHub only runs workflows from the top of the repository.
	workflow, err := os.ReadFile(filepath.Join(top, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatalf("the workflow is not at the git root: %v", err)
	}
	if strings.Contains(string(workflow), "working-directory") {
		t.Errorf("the configuration is at the root, so there is nowhere to change to:\n%s", workflow)
	}
	if _, err := os.Stat(filepath.Join(docs, ".github")); err == nil {
		t.Error("a .github directory was also created under the spec directory")
	}
}

func TestInitPinsTheWorkflowToAVersion(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "X"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	workflow, _ := os.ReadFile(filepath.Join(dir, ".github", "workflows", "archdoc-lint.yml"))
	// A dev build has no release to pin to, so it writes latest rather than a
	// tag that does not exist.
	if !strings.Contains(string(workflow), "version: latest") {
		t.Errorf("a dev build should pin latest:\n%s", workflow)
	}
	for _, want := range []string{"archdochq/lint@v1", "archdoc index --check"} {
		if !strings.Contains(string(workflow), want) {
			t.Errorf("the workflow is missing %q:\n%s", want, workflow)
		}
	}
}

func TestInitRefusesAnExistingGeneratedFile(t *testing.T) {
	// INDEX.md and GLOSSARY.md are generated after the collision loop, so they
	// were the scaffolded files init would replace without asking.
	for _, name := range []string{"INDEX.md", "GLOSSARY.md"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, name), []byte("mine\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			out, code := run(t, dir, "init", "--name", "X")
			if code != exitUsage || !strings.Contains(out, name+" already exists") {
				t.Errorf("exited %d with %q, want a refusal", code, out)
			}
			if kept, _ := os.ReadFile(filepath.Join(dir, name)); string(kept) != "mine\n" {
				t.Errorf("the existing %s was overwritten: %q", name, kept)
			}
			if _, err := os.Stat(filepath.Join(dir, "archdoc.json")); err == nil {
				t.Error("archdoc.json was written despite the refusal")
			}
		})
	}
}

func TestInitRefusesASymlinkAtTheGlossaryBeforeWritingAnything(t *testing.T) {
	// The write refused the link, but only after the rest of the scaffold was
	// on disk, and the archdoc.json among it made init refuse to run again.
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "elsewhere.md"), filepath.Join(dir, "GLOSSARY.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	out, code := run(t, dir, "init", "--name", "X")
	if code != exitUsage || !strings.Contains(out, "GLOSSARY.md already exists") {
		t.Errorf("exited %d with %q, want GLOSSARY.md refused", code, out)
	}
	for _, name := range []string{"README.md", "archdoc.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("init wrote %s before refusing", name)
		}
	}
}

func TestInitAndUpdatePrintPathsFromTheWorkingDirectory(t *testing.T) {
	// init printed the generated files from the configuration's directory and
	// update printed each file from the directory it is resolved against, so
	// run anywhere but there the printed paths named nothing.
	top := t.TempDir()
	if out, err := exec.Command("git", "-C", top, "init").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	docs := filepath.Join(top, "docs")
	if err := os.Mkdir(docs, 0o755); err != nil {
		t.Fatal(err)
	}

	// check runs archdoc in dir and asserts that each of the last n lines it
	// printed, or every line where n is 0, names a file from there, once:
	// relative inside dir and absolute outside it. stdout alone, because the notices on
	// stderr are not paths.
	check := func(dir string, n int, args ...string) {
		t.Helper()
		t.Chdir(dir)
		var stdout bytes.Buffer
		root := newRoot(&stdout, io.Discard)
		root.SetArgs(append([]string{"--no-interaction"}, args...))
		if err := root.Execute(); err != nil {
			t.Fatalf("%s: %v\n%s", args[0], err, stdout.String())
		}
		lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
		if len(lines) < n {
			t.Fatalf("%s printed %d lines, want at least %d:\n%s", args[0], len(lines), n, stdout.String())
		}
		if n > 0 {
			lines = lines[len(lines)-n:]
		}
		// Resolved, because the temporary directory is reached through a
		// symbolic link on macOS and git reports the resolved path.
		base, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, line := range lines {
			if seen[line] {
				t.Errorf("%s printed %q twice", args[0], line)
			}
			seen[line] = true
			abs, err := filepath.Abs(line)
			if err != nil {
				t.Fatal(err)
			}
			target, err := filepath.EvalSymlinks(abs)
			if err != nil {
				t.Errorf("%s printed %q, which names nothing from %s", args[0], line, dir)
				continue
			}
			within, err := filepath.Rel(base, target)
			inside := err == nil && !strings.HasPrefix(within, "..")
			if filepath.IsAbs(line) == inside {
				t.Errorf("%s printed %q, want a file inside %s relative to it and any other absolute", args[0], line, dir)
			}
		}
	}

	// A root below the working directory, so that neither the directory
	// holding archdoc.json nor root is where init runs.
	check(docs, 0, "init", "--name", "Nested", "--root", "spec")

	for _, stale := range []string{filepath.Join(docs, "spec", "PROCESS.md"), filepath.Join(top, workflowPath)} {
		if err := os.WriteFile(stale, []byte("from an older archdoc\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// From docs, PROCESS.md is inside the working directory and the workflow
	// outside it, and neither is resolved against docs. The diff comes first,
	// and the two files written last.
	check(docs, 2, "update", "--yes")
}

func TestInitOmitsTheWorkingDirectoryAtTheRoot(t *testing.T) {
	// spec/spec/commands.md: working-directory is "omitted when the two are the same".
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "X"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	workflow, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(workflow), "working-directory: .") {
		t.Errorf("the key should be omitted when archdoc.json is at the root:\n%s", workflow)
	}
	if !strings.Contains(string(workflow), "archdochq/lint@v1") {
		t.Errorf("the workflow lost its steps:\n%s", workflow)
	}
}

func TestInitRunsTheMergeRulesOnAPullRequestIntoTheBranch(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "X", "--branch", "it's-trunk"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	workflow, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatal(err)
	}
	const onPullRequest = "github.event_name == 'pull_request' && github.base_ref == 'it''s-trunk'"
	for _, want := range []string{
		"merge: ${{ " + onPullRequest + " }}",
		"if: ${{ !cancelled() && " + onPullRequest + " }}",
		`run: archdoc changes >> "$GITHUB_STEP_SUMMARY"`,
	} {
		if !strings.Contains(string(workflow), want) {
			t.Errorf("the workflow lacks %q:\n%s", want, workflow)
		}
	}
}

func TestInitCanBeRetriedAfterAFailedWrite(t *testing.T) {
	// A write that fails part-way leaves what came before it. If archdoc.json is
	// among those, every later attempt refuses and the user has to clean up by
	// hand, which is the end state the plan-then-write design exists to avoid.
	dir := t.TempDir()
	blocked := filepath.Join(dir, ".github", "workflows")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(blocked, 0o755) })

	if _, code := run(t, dir, "init", "--name", "X"); code == exitOK {
		t.Skip("the write was not blocked on this filesystem")
	}
	if _, err := os.Stat(filepath.Join(dir, "archdoc.json")); err == nil {
		t.Error("archdoc.json survives a failed init, so it can never be retried")
	}
}

func TestInitAcceptsNoStrict(t *testing.T) {
	// spec/spec/commands.md documents "--strict / --no-strict". pflag does not synthesise
	// the negative spelling, so it has to be registered.
	dir := t.TempDir()
	out, code := run(t, dir, "init", "--name", "Negative", "--no-strict")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d:\n%s", code, exitOK, out)
	}

	settings, err := os.ReadFile(filepath.Join(dir, "archdoc.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), `"strict": false`) {
		t.Errorf("--no-strict did not turn strict off:\n%s", settings)
	}
}

func TestInitRefusesBothSpellingsAtOnce(t *testing.T) {
	// Whichever won would depend on the order they are read in, which is
	// invisible from the command line.
	dir := t.TempDir()
	out, code := run(t, dir, "init", "--name", "Both", "--strict", "--no-strict")
	if code == exitOK {
		t.Fatalf("exit = %d, want a failure:\n%s", code, out)
	}
	if !strings.Contains(out, "--strict") || !strings.Contains(out, "--no-strict") {
		t.Errorf("the message does not name both flags:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "archdoc.json")); err == nil {
		t.Error("a contradictory invocation still scaffolded the repository")
	}
}

func TestInitSaysWhenItCannotPinTheWorkflow(t *testing.T) {
	// The generated file carries "Pinned to the version that scaffolded this
	// repository... Raise it deliberately" directly above the action's version input, so
	// when a dev build writes "latest" the artefact asserts something untrue and
	// nothing said so. Both the tool specification and docs/DECISIONS.md claimed a warning that
	// did not exist.
	dir := t.TempDir()

	out, code := run(t, dir, "init", "--name", "Unpinned")
	if code != exitOK {
		t.Fatalf("exit = %d: %s", code, out)
	}

	workflow, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(workflowPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(workflow), "version: latest") {
		t.Skip("this build reports a real version, so there is nothing to warn about")
	}
	if !strings.Contains(out, "latest") {
		t.Errorf("init wrote an unpinned workflow and said nothing:\n%s", out)
	}
}

func TestOnlyAPublishedReleaseTagCountsAsPinnable(t *testing.T) {
	// The test was "is the version the string dev", so every other value was
	// taken for a release tag. go install from a branch or a commit reports a
	// pseudo-version, and pinning to one wrote a workflow whose first CI run
	// could only fail, silently.
	for _, tc := range []struct {
		version  string
		pinnable bool
	}{
		{"v1.2.3", true},
		{"1.2.3", true},
		{"v1.2.3-rc.1", true},
		{"dev", false},
		// The three shapes Go gives a pseudo-version, which differ by what
		// tag they build on: none, a release, and a prerelease.
		{"v0.0.0-20260912120000-aaaaaaaaaaaa", false},
		{"v0.2.1-0.20260912120000-aaaaaaaaaaaa", false},
		{"v0.1.0-alpha.7.0.20260912120000-aaaaaaaaaaaa", false},
		{"", false},
		{"main", false},
	} {
		if got := pinnable(tc.version); got != tc.pinnable {
			t.Errorf("pinnable(%q) = %v, want %v", tc.version, got, tc.pinnable)
		}
	}
}

func TestInitDoesNotRecordHEADAsABranch(t *testing.T) {
	// A detached head is what actions/checkout produces for a pull request, and
	// git reports the literal string "HEAD" for it. Recording that is worse than
	// useless: HEAD always resolves, so L11 would compare every frozen document
	// against the current commit rather than against the base branch, and never
	// report anything.
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-b", "main"},
		{"config", "user.email", "test@example.invalid"},
		{"config", "user.name", "Fixture"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "seed.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-m", "seed"}, {"checkout", "--detach", "HEAD"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	if out, code := run(t, dir, "init", "--name", "Detached"); code != exitOK {
		t.Fatalf("exit = %d: %s", code, out)
	}
	settings, err := os.ReadFile(filepath.Join(dir, config.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(settings), `"branch": "HEAD"`) {
		t.Errorf("init recorded HEAD as the branch:\n%s", settings)
	}
}

// TestChdirRunsInAnotherDirectory pins the flag that makes the two-repository
// workflow usable: a spec repository is commonly a sibling of the code it
// documents, so config.Find walking up from the working directory never reaches
// it, and an agent working in the code has no way to run archdoc without it.
func TestChdirRunsInAnotherDirectory(t *testing.T) {
	parent := t.TempDir()
	spec := filepath.Join(parent, "spec")
	code := filepath.Join(parent, "code")
	for _, d := range []string{spec, code} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, code := run(t, spec, "init", "--name", "T"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	// From the sibling, with no archdoc.json above it, lint is only reachable
	// through the flag.
	out, exit := run(t, code, "lint")
	if exit == exitOK {
		t.Fatalf("lint succeeded from a directory with no repository above it:\n%s", out)
	}
	out, exit = run(t, code, "--chdir", spec, "lint")
	if exit != exitOK {
		t.Errorf("lint with --chdir exited %d:\n%s", exit, out)
	}

	out, exit = run(t, code, "-C", "/does/not/exist", "lint")
	if exit == exitOK {
		t.Error("--chdir accepted a directory that does not exist")
	}
	if !strings.Contains(out, "chdir") {
		t.Errorf("the error does not name the flag:\n%s", out)
	}
}

// TestAgentsIsOptAndWritesTheGuides pins both halves of the flag: absent by
// default, so a repository whose owner does not use agents carries nothing it
// ignores, and complete when asked, with AGENTS.md at the top of the tree where
// the convention puts it rather than beside the guides it indexes.
func TestAgentsIsOptAndWritesTheGuides(t *testing.T) {
	t.Run("absent by default", func(t *testing.T) {
		dir := t.TempDir()
		out, code := run(t, dir, "init", "--name", "T")
		if code != exitOK {
			t.Fatalf("init exited %d: %s", code, out)
		}
		for _, unwanted := range []string{"AGENTS.md", "agents"} {
			if _, err := os.Stat(filepath.Join(dir, unwanted)); err == nil {
				t.Errorf("%s was written without --agents", unwanted)
			}
		}
		if strings.Contains(out, "AGENTS.md") {
			t.Errorf("init reported AGENTS.md without --agents:\n%s", out)
		}
	})

	t.Run("written when asked", func(t *testing.T) {
		dir := t.TempDir()
		out, code := run(t, dir, "init", "--name", "T", "--agents")
		if code != exitOK {
			t.Fatalf("init exited %d: %s", code, out)
		}
		// Every embedded guide reaches the repository, so adding one to the
		// templates cannot silently fail to ship.
		entries, err := template.Files.ReadDir("agents")
		if err != nil {
			t.Fatalf("ReadDir(agents): %v", err)
		}
		if len(entries) < 2 {
			t.Fatalf("expected several guides, found %d", len(entries))
		}
		for _, e := range entries {
			want := "agents/" + e.Name()
			if e.Name() == "AGENTS.md" {
				want = "AGENTS.md"
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(want))); err != nil {
				t.Errorf("%s was not written: %v", want, err)
			}
			if !strings.Contains(out, want) {
				t.Errorf("%s was written but not reported:\n%s", want, out)
			}
		}
		// The index is what an agent reads first, so it has to be at the top.
		if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil {
			t.Errorf("AGENTS.md is not at the root of the repository: %v", err)
		}
	})
}

// TestAgentsRefreshesGuidesButNeverTheIndex pins the ownership split. The
// guides ship with the binary and change as ArchDoc does, so re-running must
// replace them; AGENTS.md is where a project writes its own instructions, so
// re-running must not touch it.
func TestAgentsRefreshesGuidesButNeverTheIndex(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "T", "--agents"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	guide := filepath.Join(dir, "agents", "triage.md")
	index := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(guide, []byte("stale, from an older archdoc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const mine = "\nProject rule: every RFC links its discussion thread.\n"
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(index, append(before, mine...), 0o644); err != nil {
		t.Fatal(err)
	}

	out, code := run(t, dir, "agents")
	if code != exitOK {
		t.Fatalf("agents exited %d: %s", code, out)
	}

	got, err := os.ReadFile(guide)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "stale, from an older archdoc") {
		t.Error("agents left a stale guide in place")
	}
	if !strings.Contains(string(got), "archdoc-triage") {
		t.Errorf("the refreshed guide is not the shipped one:\n%s", got)
	}

	kept, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kept), mine) {
		t.Error("agents overwrote AGENTS.md, discarding the project's own instructions")
	}
	if !strings.Contains(out, "kept") {
		t.Errorf("agents did not report keeping AGENTS.md:\n%s", out)
	}
}

// TestAgentsCreatesTheIndexWhenItIsMissing covers the other half: a repository
// scaffolded before --agents existed, or one whose AGENTS.md was deleted, gets
// one rather than being left with guides nothing points at.
func TestAgentsCreatesTheIndexWhenItIsMissing(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "T"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	out, code := run(t, dir, "agents")
	if code != exitOK {
		t.Fatalf("agents exited %d: %s", code, out)
	}
	for _, want := range []string{"AGENTS.md", filepath.Join("agents", "working.md")} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Errorf("%s was not created: %v", want, err)
		}
	}
	if !strings.Contains(out, "written") {
		t.Errorf("agents did not report writing AGENTS.md:\n%s", out)
	}
}

// TestRenumberTakesAPathWithoutManglingIt covers a defect the package tests
// could not: repo.Renumber is called directly there, so the command's own
// argument handling is unexercised. Upper-casing the selector is right for an
// identifier and destroys a path, and a path is the only unambiguous way to
// name a document during the collision this command exists to resolve.
func TestRenumberTakesAPathWithoutManglingIt(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "T"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	if out, code := run(t, dir, "new", "rfc", "Retry policy"); code != exitOK {
		t.Fatalf("new exited %d: %s", code, out)
	}

	out, code := run(t, dir, "renumber", "rfc/0001-retry-policy.md", "RFC-0004")
	if code != exitOK {
		t.Fatalf("renumber by path exited %d: %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "rfc", "0004-retry-policy.md")); err != nil {
		t.Errorf("the document was not renumbered: %v", err)
	}
	if strings.Contains(out, "left unchanged") {
		t.Errorf("nothing shares the identifier, but the output says references were left: %s", out)
	}

	// The identifier form still works, in either case.
	if out, code := run(t, dir, "renumber", "rfc-0004", "RFC-0007"); code != exitOK {
		t.Fatalf("renumber by lower-case identifier exited %d: %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "rfc", "0007-retry-policy.md")); err != nil {
		t.Errorf("the lower-case identifier was not accepted: %v", err)
	}
}

// caseInsensitive reports whether the filesystem under dir treats names
// case-insensitively, which macOS and Windows do by default.
func caseInsensitive(t *testing.T, dir string) bool {
	t.Helper()
	probe := filepath.Join(dir, "CaseProbe")
	if err := os.MkdirAll(probe, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(probe)
	_, err := os.Stat(filepath.Join(dir, "caseprobe"))
	return err == nil
}

// TestTheWorkflowNeverNamesAPathOutsideTheRepository pins the invariant the
// generated workflow depends on. It runs on a GitHub runner, where the only
// meaningful location is relative to the checkout, so a working-directory that
// climbs above the repository root can never resolve and the job dies before
// archdoc runs at all.
//
// The way it used to escape: working-directory was computed as
// filepath.Rel(gitRoot, cwd), git reports the name as it is on disk and Getwd
// reports what the caller typed, and on a case-insensitive filesystem those two
// spellings of the same directory diverge, so Rel walks out and back in.
func TestTheWorkflowNeverNamesAPathOutsideTheRepository(t *testing.T) {
	parent := t.TempDir()
	if !caseInsensitive(t, parent) {
		t.Skip("filesystem is case-sensitive, so the two spellings are different directories")
	}
	real := filepath.Join(parent, "SpecRepo")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", real, "init").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}

	// Enter through a differently-cased spelling of the same directory.
	mixed := filepath.Join(parent, "specrepo")
	out, code := run(t, mixed, "init", "--name", "T")
	if code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}

	workflow, err := os.ReadFile(filepath.Join(real, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatalf("the workflow was not written: %v", err)
	}
	for _, line := range strings.Split(string(workflow), "\n") {
		if !strings.Contains(line, "working-directory:") {
			continue
		}
		value := strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		if strings.Contains(value, "..") || strings.HasPrefix(value, "/") {
			t.Errorf("working-directory names a path outside the checkout: %q", value)
		}
		if strings.Contains(value, parent) {
			t.Errorf("working-directory leaks a local filesystem path: %q", value)
		}
	}
}

// TestTheWorkflowRunsInTheConfigDirectory covers a repository scaffolded
// before init wrote the configuration at the repository root. The
// configuration sits below that root with a root of ".", and update has to
// regenerate a workflow that changes down into it: every command finds its
// configuration by walking up, and the workflow is the one place that cannot.
func TestTheWorkflowRunsInTheConfigDirectory(t *testing.T) {
	// Scaffolded outside a repository, which is the only way to reach this
	// shape now, then a repository put around it.
	top := t.TempDir()
	nested := filepath.Join(top, "spec")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, code := run(t, nested, "init", "--name", "T"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	if out, err := exec.Command("git", "-C", top, "init").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	c, err := config.Load(filepath.Join(nested, config.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if c.Root != "." {
		t.Fatalf("the fixture is not the nested shape: root = %q", c.Root)
	}

	if out, code := run(t, nested, "update", "--yes"); code != exitOK {
		t.Fatalf("update exited %d: %s", code, out)
	}

	workflow, err := os.ReadFile(filepath.Join(top, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatalf("the workflow was not written at the repository root: %v", err)
	}
	if !strings.Contains(string(workflow), "working-directory: spec") {
		t.Errorf("expected working-directory: spec\n%s", workflow)
	}
	// The generated-files step and the summary of changes both run archdoc.
	if n := strings.Count(string(workflow), "working-directory: spec"); n != 2 {
		t.Errorf("working-directory: spec appears %d times, want once per run step\n%s", n, workflow)
	}
}

// TestTheWorkflowOmitsWorkingDirectoryAtTheRoot pins the other half of the
// prefix. When the configuration sits at the repository root there is nowhere
// to change to, and the template drops the key entirely rather than writing an
// empty value, which GitHub rejects.
func TestTheWorkflowOmitsWorkingDirectoryAtTheRoot(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if out, code := run(t, root, "init", "--name", "T"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	workflow, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "archdoc-lint.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(workflow), "working-directory") {
		t.Errorf("the workflow names a working-directory at the repository root:\n%s", workflow)
	}
}

// TestInitRefusesADirectoryLinkedOutOfTheTree: only each file was checked for
// being in the way, so rfc/ linked elsewhere had init create its .gitkeep on
// the other end.
func TestInitRefusesADirectoryLinkedOutOfTheTree(t *testing.T) {
	dir, elsewhere := t.TempDir(), t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(dir, "rfc")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	out, code := run(t, dir, "init", "--name", "T")
	if code == exitOK || !strings.Contains(out, "resolves outside the repository") {
		t.Errorf("exit = %d, want a refusal naming rfc:\n%s", code, out)
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) > 0 {
		t.Errorf("init created %s on the other end of the link", entries[0].Name())
	}
	if _, err := os.Stat(filepath.Join(dir, "archdoc.json")); err == nil {
		t.Error("archdoc.json was written although init was refused")
	}
}

func TestInitWritesNoSchemaKey(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "TheGamePanel"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	written, err := os.ReadFile(filepath.Join(dir, config.Filename))
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(written, &keys); err != nil {
		t.Fatal(err)
	}
	// A release before the one that accepts the key refuses a file holding it.
	if _, ok := keys["$schema"]; ok {
		t.Errorf("init wrote $schema:\n%s", written)
	}
}

func TestAHandAddedSchemaKeyChangesNothing(t *testing.T) {
	dir := t.TempDir()
	if out, code := run(t, dir, "init", "--name", "TheGamePanel"); code != exitOK {
		t.Fatalf("init exited %d: %s", code, out)
	}
	path := filepath.Join(dir, config.Filename)
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	withSchema := func(value string) {
		t.Helper()
		edited := bytes.Replace(written, []byte("{"), []byte(`{"$schema": `+value+`,`), 1)
		if err := os.WriteFile(path, edited, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	withSchema(`"https://archdoc.dev/schema/config/v1.json"`)
	if out, code := run(t, dir, "lint"); code != exitOK {
		t.Errorf("lint exited %d with $schema in archdoc.json:\n%s", code, out)
	}
	if out, code := run(t, dir, "index", "--check"); code != exitOK {
		t.Errorf("index --check exited %d with $schema in archdoc.json:\n%s", code, out)
	}

	withSchema(`1`)
	out, code := run(t, dir, "lint")
	if code != exitUsage || !strings.Contains(out, "$schema") {
		t.Errorf("lint exited %d where $schema is a number, want %d and an error naming the key:\n%s", code, exitUsage, out)
	}
}
