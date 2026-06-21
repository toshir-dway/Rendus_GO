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