package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func effectuerTache(id int, wg *sync.WaitGroup, resultChan chan<- string) {
	defer wg.Done()
	fmt.Printf("Goroutine %d: Début de la tâche...\n", id)
	duree := time.Duration(rand.Intn(451)+50) * time.Millisecond
	time.Sleep(duree)
	resultat := fmt.Sprintf("Goroutine %d a terminé avec succès.", id)
	resultChan <- resultat // Envoi du résultat dans le canal
	fmt.Printf("Goroutine %d: Tâche terminée.\n", id)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	var wg sync.WaitGroup
	resultChan := make(chan string) // Canal non-bufferisé

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go effectuerTache(i, &wg, resultChan)
	}

	fmt.Println("Toutes les goroutines lancées.")
	go func() {
		wg.Wait()
		close(resultChan) // Fermeture du canal une fois toutes les goroutines terminées
	}()

	// Lecture de tous les messages du canal
	for resultat := range resultChan {
		fmt.Println(resultat)
	}

	fmt.Println("Toutes les goroutines ont terminé leur exécution.")
}
