package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type RepoInfo struct {
	Path     string `json:"path"`
	Branch   string `json:"branch"`
	HasDiff  bool   `json:"has_diff"`
	Ahead    int    `json:"ahead"`
	Behind   int    `json:"behind"`
	Root     string `json:"root"`
}

type DiffFile struct {
	Path    string `json:"path"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Content string `json:"content"`
}

type CommitInfo struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

func FindRoot(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = abs
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not a git repository: %s", path)
	}
	return strings.TrimSpace(string(out)), nil
}

func Info(repoPath string) (*RepoInfo, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return nil, err
	}

	info := &RepoInfo{Root: root, Path: repoPath}

	if branch, err := gitOutput(root, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		info.Branch = strings.TrimSpace(branch)
	}

	if diff, err := gitOutput(root, "diff", "--stat"); err == nil && strings.TrimSpace(diff) != "" {
		info.HasDiff = true
	} else if staged, err := gitOutput(root, "diff", "--cached", "--stat"); err == nil && strings.TrimSpace(staged) != "" {
		info.HasDiff = true
	}

	if info.Branch != "" && info.Branch != "HEAD" {
		if aheadBehind, err := gitOutput(root, "rev-list", "--left-right", "--count", fmt.Sprintf("origin/%s...HEAD", info.Branch)); err == nil {
			parts := strings.Fields(aheadBehind)
			if len(parts) == 2 {
				fmt.Sscanf(parts[0], "%d", &info.Behind)
				fmt.Sscanf(parts[1], "%d", &info.Ahead)
			}
		}
	}

	return info, nil
}

func Diff(repoPath string, staged bool) ([]DiffFile, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return nil, err
	}

	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--unified=10")

	raw, err := gitOutput(root, args...)
	if err != nil {
		return nil, err
	}

	files := parseDiff(raw)
	return files, nil
}

func parseDiff(raw string) []DiffFile {
	var files []DiffFile
	var current *DiffFile
	var buf bytes.Buffer

	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "diff --git") {
			if current != nil {
				current.Content = buf.String()
				files = append(files, *current)
			}
			buf.Reset()
			parts := strings.Split(line, " ")
			if len(parts) >= 4 {
				path := strings.TrimPrefix(parts[3], "b/")
				current = &DiffFile{Path: path}
			}
		} else if strings.HasPrefix(line, "@@") && current != nil {
			var add, rem int
			fmt.Sscanf(line, "@@ -%d,%d +%d,%d @@", &rem, &rem, &add, &add)
			current.Added = add
			current.Removed = rem
		}

		if current != nil {
			buf.WriteString(line + "\n")
		}
	}

	if current != nil {
		current.Content = buf.String()
		files = append(files, *current)
	}

	return files
}

func Log(repoPath string, n int) ([]CommitInfo, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return nil, err
	}

	if n <= 0 {
		n = 10
	}

	raw, err := gitOutput(root, "log", fmt.Sprintf("-%d", n), "--format=%H||%s||%an||%ai")
	if err != nil {
		return nil, err
	}

	var commits []CommitInfo
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		parts := strings.SplitN(line, "||", 4)
		if len(parts) == 4 {
			commits = append(commits, CommitInfo{
				Hash: parts[0], Message: parts[1], Author: parts[2], Date: parts[3],
			})
		}
	}
	return commits, nil
}

func FileTree(repoPath string) ([]string, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return nil, err
	}

	raw, err := gitOutput(root, "ls-files")
	if err != nil {
		return nil, err
	}

	files := strings.Split(strings.TrimSpace(raw), "\n")
	if len(files) == 1 && files[0] == "" {
		files = nil
	}
	return files, nil
}

func FileContent(repoPath, file string) (string, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return "", err
	}
	return gitOutput(root, "show", fmt.Sprintf("HEAD:%s", file))
}

func Status(repoPath string) (string, error) {
	root, err := FindRoot(repoPath)
	if err != nil {
		return "", err
	}
	return gitOutput(root, "status", "--short")
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}
