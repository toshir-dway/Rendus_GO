package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func travailleur(id int, taches <-chan int, resultats chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for taskID := range taches {
		fmt.Printf("Travailleur %d: Début de la tâche %d...\n", id, taskID)
		// Simulation d'un travail avec durée aléatoire
		duree := time.Duration(rand.Intn(451)+50) * time.Millisecond
		time.Sleep(duree)
		resultat := fmt.Sprintf("Travailleur %d: Tâche %d terminée avec succès.", id, taskID)
		resultats <- resultat
	}
	fmt.Printf("Travailleur %d: Toutes les tâches terminées.\n", id)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	var wg sync.WaitGroup

	taches := make(chan int)
	resultats := make(chan string)

	// Lancement des travailleurs
	nbTravailleurs := 3
	for i := 1; i <= nbTravailleurs; i++ {
		wg.Add(1)
		go travailleur(i, taches, resultats, &wg)
	}

	// Envoi des tâches dans une goroutine séparée
	go func() {
		for i := 1; i <= 10; i++ {
			taches <- i
		}
		close(taches) // Fermeture du canal pour signaler la fin des tâches
	}()

	// Attente de la fin de tous les travailleurs
	go func() {
		wg.Wait()
		close(resultats) // Fermeture du canal de résultats
	}()

	// Lecture et affichage des résultats
	for resultat := range resultats {
		fmt.Println(resultat)
	}

	fmt.Println("Toutes les tâches ont été traitées.")
}
