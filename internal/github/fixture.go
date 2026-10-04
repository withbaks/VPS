package github

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cloudwithbaks/baks/internal/paths"
)

const FixtureOwner = "dev"
const FixtureRepoName = "hello"
const FixtureFullName = FixtureOwner + "/" + FixtureRepoName

// EnsureFixtureRepo creates (or refreshes) a local bare git repo for demos
// when real GitHub credentials are unavailable. Source defaults to examples/hello.
func EnsureFixtureRepo(dataDir, sourceDir string) (barePath string, err error) {
	if dataDir == "" {
		dataDir = paths.DefaultAPIDataDir()
	}
	if sourceDir == "" {
		sourceDir = FindHelloExample()
	}
	if sourceDir == "" {
		return "", fmt.Errorf("could not find examples/hello — set BAKS_FIXTURE_SRC")
	}
	absSrc, err := filepath.Abs(sourceDir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(absSrc, "Dockerfile")); err != nil {
		return "", fmt.Errorf("fixture source missing Dockerfile: %s", absSrc)
	}

	fixtures := filepath.Join(dataDir, "fixtures")
	work := filepath.Join(fixtures, "hello-work")
	bare := filepath.Join(fixtures, "hello.git")
	if err := os.MkdirAll(fixtures, 0o755); err != nil {
		return "", err
	}

	// Always rebuild work tree so Dockerfile changes are picked up.
	_ = os.RemoveAll(work)
	if err := copyTree(absSrc, work); err != nil {
		return "", err
	}
	if err := runGit(work, "init", "-b", "main"); err != nil {
		return "", err
	}
	_ = runGit(work, "config", "user.email", "dev@cloudwithbaks.local")
	_ = runGit(work, "config", "user.name", "Cloud with Baks Dev")
	if err := runGit(work, "add", "."); err != nil {
		return "", err
	}
	// Commit may fail if nothing changed; ignore when tree already committed.
	_ = runGit(work, "commit", "-m", "fixture: hello sample for GitHub-less demos")

	_ = os.RemoveAll(bare)
	if err := runGit(fixtures, "clone", "--bare", work, bare); err != nil {
		return "", err
	}
	return bare, nil
}

func FixtureRepos(barePath string) []Repo {
	clone := barePath
	if !strings.HasPrefix(clone, "file://") {
		clone = "file://" + barePath
	}
	return []Repo{{
		ID:            1,
		FullName:      FixtureFullName,
		Name:          FixtureRepoName,
		Private:       false,
		DefaultBranch: "main",
		HTMLURL:       "fixture://" + FixtureFullName,
		CloneURL:      clone,
		Description:   "Local fixture repo (examples/hello) for demos without GitHub credentials",
		Fixture:       true,
	}}
}

// FindHelloExample locates the bundled examples/hello sample on disk.
// Honors BAKS_FIXTURE_SRC / BAKS_EXAMPLE_HELLO when set.
func FindHelloExample() string {
	candidates := []string{
		os.Getenv("BAKS_EXAMPLE_HELLO"),
		os.Getenv("BAKS_FIXTURE_SRC"),
		"examples/hello",
		filepath.Join("..", "examples", "hello"),
		filepath.Join("..", "..", "examples", "hello"),
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(wd, "examples", "hello"),
			filepath.Join(wd, "..", "examples", "hello"),
		)
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(filepath.Join(c, "Dockerfile")); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}
