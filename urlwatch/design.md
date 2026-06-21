### DESIGN.md

Juste un début.

```markdown
# DESIGN

Le projet suivra une architecture découpée en plusieurs packages :

- domain : modèles métier et interfaces
- api : handlers HTTP
- checker : vérification des URLs
- pool : gestion de la concurrence
- store : persistance

Ce document sera complété au fur et à mesure du développement.

## Organisation

Le package `domain` contient les structures métier ainsi que les interfaces principales (`Checker` et `Store`). Les autres packages dépendront uniquement de ces interfaces afin de limiter le couplage.

## Stockage

Pour le moment, les lots sont conservés dans une implémentation mémoire basée sur une map protégée par un `sync.RWMutex`. Cette implémentation est simple et permet de respecter l'interface `Store`. Une autre implémentation pourra être ajoutée plus tard sans modifier le reste du projet.