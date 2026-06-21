# DESIGN

Ce projet est organisé en packages pour séparer clairement les responsabilités et faciliter la maintenabilité.

- `domain` : modèles métiers et interfaces partagées.
- `api` : handlers HTTP et transformation JSON.
- `checker` : implémentation de la vérification des URLs.
- `pool` : exécution concurrente des vérifications.
- `store` : persistance des lots.

## Pourquoi des packages

Le découpage en packages aide à maintenir une architecture propre. Chaque package a une responsabilité unique, ce qui limite le couplage et rend le code plus facile à lire, tester et faire évoluer.

## Pourquoi des interfaces

Les interfaces `domain.Checker` et `domain.Store` permettent au code métier de rester indépendant des implémentations concrètes. Cela facilite les tests et permet de remplacer facilement `MemoryStore` ou `HTTPChecker` sans modifier le handler.

## Pourquoi un worker pool

Le worker pool est utilisé pour vérifier plusieurs URLs en parallèle tout en contrôlant le nombre de goroutines actives. Cela permet un traitement plus rapide et évite une concurrence non limitée qui pourrait saturer les ressources.

## Pourquoi MemoryStore

`MemoryStore` est une implémentation simple et adaptée pour un TP. Elle stocke les lots en mémoire avec une map protégée par un `sync.RWMutex`, ce qui permet d'illustrer la persistance sans ajouter la complexité d'une base de données.

## Pourquoi context

Le `context.Context` est utilisé pour propager le timeout et l'annulation jusqu'au checker HTTP. Cela permet d'arrêter proprement les requêtes en cours lorsque le délai est dépassé et d'éviter les goroutines bloquées.
