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

## Modélisation

Je me suis servi de l'IA pour vérifier que les structures métier couvraient bien les éléments demandés par le sujet. Les types et les champs ont ensuite été adaptés avant intégration.

## Stockage mémoire

L'IA m'a aidé à proposer une première implémentation d'un stockage en mémoire utilisant une map protégée par un mutex. Le code a ensuite été relu et simplifié avant intégration.