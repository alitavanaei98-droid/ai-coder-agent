package syncer

import (
	"log"
	"os"
	"time"

	"github.com/go-git/go-git/v5"
)

// StartGitSyncer runs as a background process to keep a local directory
// in sync with a remote Git repository.
func StartGitSyncer(repoURL, localPath string) {
	var repo *git.Repository

	// Check if the repository is already cloned.
	repo, err := git.PlainOpen(localPath)
	if err != nil {
		// If not, clone it.
		log.Printf("Cloning manifest repository from %s to %s...\n", repoURL, localPath)
		repo, err = git.PlainClone(localPath, false, &git.CloneOptions{
			URL:      repoURL,
			Progress: os.Stdout,
		})
		if err != nil {
			log.Fatalf("Failed to clone repository: %v", err)
		}
	}

	// Set up a ticker to pull for changes every 5 minutes.
	ticker := time.NewTicker(5 * time.Minute)
	go func() {
		for range ticker.C {
			log.Println("Checking for manifest updates...")
			w, err := repo.Worktree()
			if err != nil {
				log.Printf("Error getting worktree: %v", err)
				continue
			}
			err = w.Pull(&git.PullOptions{RemoteName: "origin", Progress: os.Stdout})
			if err != nil && err != git.NoErrAlreadyUpToDate {
				log.Printf("Error pulling updates: %v", err)
			} else {
				log.Println("Manifests are up-to-date.")
			}
		}
	}()
}
