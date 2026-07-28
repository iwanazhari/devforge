package git

import (
	"fmt"
	"os"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type GitClient struct {
	repo *git.Repository
}

func NewClient(path string) (*GitClient, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open git repository: %w", err)
	}

	return &GitClient{repo: repo}, nil
}

func Init(path string) error {
	_, err := git.PlainInit(path, false)
	if err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}
	return nil
}

func (c *GitClient) Status() (map[string]string, error) {
	worktree, err := c.repo.Worktree()
	if err != nil {
		return nil, fmt.Errorf("failed to get worktree: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return nil, fmt.Errorf("failed to get status: %w", err)
	}

	result := make(map[string]string)
	for file, fileStatus := range status {
		result[string(file)] = fmt.Sprintf("%d", fileStatus.Worktree)
	}

	return result, nil
}

func (c *GitClient) Commit(message string, files []string) (string, error) {
	worktree, err := c.repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("failed to get worktree: %w", err)
	}

	for _, file := range files {
		_, err := worktree.Add(file)
		if err != nil {
			return "", fmt.Errorf("failed to add file %s: %w", file, err)
		}
	}

	commit, err := worktree.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "DevForge",
			Email: "devforge@devforge.local",
			When:  time.Now(),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to commit: %w", err)
	}

	return commit.String(), nil
}

func (c *GitClient) Diff() (string, error) {
	worktree, err := c.repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("failed to get worktree: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return "", fmt.Errorf("failed to get status: %w", err)
	}

	var diff string
	for file, fileStatus := range status {
		if fileStatus.Worktree != git.Unmodified {
			diff += fmt.Sprintf("%s: %d\n", file, fileStatus.Worktree)
		}
	}

	return diff, nil
}

func (c *GitClient) Log(limit int) ([]CommitInfo, error) {
	commits, err := c.repo.Log(&git.LogOptions{
		All: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get log: %w", err)
	}

	var result []CommitInfo
	count := 0
	err = commits.ForEach(func(commit *object.Commit) error {
		if count >= limit {
			return nil
		}

		result = append(result, CommitInfo{
			Hash:      commit.Hash.String(),
			Message:   commit.Message,
			Author:    commit.Author.Name,
			Email:     commit.Author.Email,
			Timestamp: commit.Author.When,
		})
		count++
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to iterate commits: %w", err)
	}

	return result, nil
}

type CommitInfo struct {
	Hash      string
	Message   string
	Author    string
	Email     string
	Timestamp time.Time
}

func (c *GitClient) CreateBranch(name string) error {
	_HEAD, err := c.repo.Head()
	if err != nil {
		return fmt.Errorf("failed to get HEAD: %w", err)
	}

	branchRef := plumbing.NewHashReference(
		plumbing.ReferenceName(fmt.Sprintf("refs/heads/%s", name)),
		_HEAD.Hash(),
	)

	err = c.repo.Storer.SetReference(branchRef)
	if err != nil {
		return fmt.Errorf("failed to create branch: %w", err)
	}

	return nil
}

func (c *GitClient) Checkout(branch string) error {
	worktree, err := c.repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	err = worktree.Checkout(&git.CheckoutOptions{
		Branch: plumbing.ReferenceName(fmt.Sprintf("refs/heads/%s", branch)),
	})
	if err != nil {
		return fmt.Errorf("failed to checkout branch: %w", err)
	}

	return nil
}

func PathExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
