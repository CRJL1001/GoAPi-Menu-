# GoAPi-Menu-

Cette API écrite en Go permet de gérer des menus, des recettes et des ingrédients dans PostgreSQL.

## Environnement de développement avec Nix

```bash
nix develop
go test ./...
```

Le flake fournit Go, gopls, PostgreSQL 17 et les clients Docker et Docker Compose. Docker doit être démarré pour utiliser les services du projet.

## Initialisation de la base de données

```bash
docker compose exec db psql -U app -d appdb -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/init.sql
```

## Données de test

Le script `cmd/seed/seed.sql` ajoute les données suivantes.

- **Ingrédients** — `[seed] Tomate`, `[seed] Oignon` et `[seed] Ingredient libre`.
- **Recettes** — `[seed] Soupe` (tomate et oignon), `[seed] Salade` (tomate) et `[seed] Recette libre` (sans ingrédient).
- **Menus** — `[seed] Dejeuner` (soupe) et `[seed] Menu vide` (sans recette).

Une fois les migrations appliquées, exécutez la commande suivante.

```bash
docker compose exec -T db psql -U app -d appdb -v ON_ERROR_STOP=1 --single-transaction < cmd/seed/seed.sql
```

## Routes de l’API

Indiquez votre clé dans l’en-tête `Menu-API-Key` de chaque requête. Si la requête contient un corps JSON, ajoutez l’en-tête `Content-Type: application/json`.

Remplacez `:id`, `:recipe_id` et `:ingredient_id` dans les routes et les identifiants des exemples par ceux de votre base de données. Un tiret (—) indique que la requête ne nécessite aucun corps.

| Route | Méthode | Action | Exemple de corps de requête (JSON) |
| --- | --- | --- | --- |
| `/ingredients` | GET | Lister tous les ingrédients | — |
| `/ingredients/:id` | GET | Consulter un ingrédient | — |
| `/ingredients/create` | POST | Créer un ingrédient | `{"name": "Carotte"}` |
| `/ingredients/:id` | PATCH | Renommer un ingrédient | `{"name": "Carotte nouvelle"}` |
| `/ingredients/:id` | DELETE | Supprimer un ingrédient | — |
| `/recipies` | GET | Lister toutes les recettes | — |
| `/recipies/:id` | GET | Consulter une recette | — |
| `/recipies/create` | POST | Créer une recette | `{"name": "Soupe"}` |
| `/recipies/:id` | PATCH | Renommer une recette | `{"name": "Soupe de carottes"}` |
| `/recipies/:id` | DELETE | Supprimer une recette | — |
| `/recipies/:id/ingredients` | GET | Lister les ingrédients d’une recette | — |
| `/recipies/ingredient` | POST | Ajouter un ingrédient à une recette | `{"id_recipe": 3, "id_ingredient": 7, "count": 2}` |
| `/recipies/ingredient` | PATCH | Modifier la quantité d’un ingrédient dans une recette | `{"id_recipe": 3, "id_ingredient": 7, "count": 5}` |
| `/recipies/:id/ingredients/:ingredient_id` | DELETE | Retirer un ingrédient d’une recette sans supprimer l’ingrédient ni la recette | — |
| `/menus` | GET | Lister tous les menus | — |
| `/menus/:id` | GET | Consulter un menu | — |
| `/menus/create` | POST | Créer un menu | `{"name": "Déjeuner"}` |
| `/menus/:id` | PATCH | Renommer un menu | `{"name": "Déjeuner du dimanche"}` |
| `/menus/:id` | DELETE | Supprimer un menu | — |
| `/menus/:id/recipies` | GET | Lister les recettes d’un menu | — |
| `/menus/:id/ingredients` | GET | Afficher la quantité totale de chaque ingrédient du menu | — |
| `/menus/add_recipe_to_menu` | POST | Ajouter une recette à un menu | `{"id_menu": 1, "id_recipe": 3, "count": 2}` |
| `/menus/:id/recipies/:recipe_id` | DELETE | Retirer une recette d’un menu sans supprimer le menu ni la recette | — |
