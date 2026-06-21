package pool

import (
	"context"
	"sync"

	"urlwatch/internal/domain"
)

func Run(
	ctx context.Context,
	checker domain.Checker,
	urls []string,
	concurrency int,
) []domain.CheckResult {
	jobs := make(chan string)
	results := make(chan domain.CheckResult)

	var wg sync.WaitGroup

	// Workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case url, ok := <-jobs:
					if !ok {
						return
					}

					result := checker.Check(ctx, url)

					select {
					case <-ctx.Done():
						return
					case results <- result:
					}
				}
			}
		}()
	}

	// Envoi des URLs aux workers
	go func() {
		defer close(jobs)

		for _, url := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- url:
			}
		}
	}()

	// Fermeture du channel de résultats
	go func() {
		wg.Wait()
		close(results)
	}()

	var checkResults []domain.CheckResult

	for result := range results {
		checkResults = append(checkResults, result)
	}

	return checkResults
}
