package main

import (
	"fmt"
	"math/rand"
	"time"
)

func effectuerTache(id int) {
	fmt.Printf("Goroutine %d: Début de la tâche...\n", id)
	// Simulation d'un travail avec une durée aléatoire
	duree := time.Duration(rand.Intn(451)+50) * time.Millisecond
	time.Sleep(duree)
	fmt.Printf("Goroutine %d: Tâche terminée.\n", id)
}

func main() {
	// Initialisation du générateur de nombres aléatoires
	rand.Seed(time.Now().UnixNano())

	// Lancement de 5 goroutines
	for i := 1; i <= 5; i++ {
		go effectuerTache(i)
	}

	fmt.Println("Toutes les goroutines lancées.")
}

// les go routines n'ont pas le temps de s'executer et aucun résultat n'est affiché
