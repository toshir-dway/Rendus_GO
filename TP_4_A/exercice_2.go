package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func effectuerTache(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Décrémente le compteur à la fin de la goroutine
	fmt.Printf("Goroutine %d: Début de la tâche...\n", id)
	duree := time.Duration(rand.Intn(451)+50) * time.Millisecond
	time.Sleep(duree)
	fmt.Printf("Goroutine %d: Tâche terminée.\n", id)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // Incrémente le compteur pour chaque goroutine lancée
		go effectuerTache(i, &wg)
	}

	fmt.Println("Toutes les goroutines lancées.")
	wg.Wait() // Bloque jusqu'à ce que toutes les goroutines aient appelé Done()
	fmt.Println("Toutes les goroutines ont terminé leur exécution.")
}

// le comportement a change et main attends que toutes les goroutines aient fini leur execution
