package Routes

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAssociationDeleteErrors(t *testing.T) {
	db, err := pgxpool.New(context.Background(), "postgres://localhost/test")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	router := gin.New()
	Register(router, db)
	for _, tc := range []struct{ path, want string }{
		{"/recipies/%s/ingredients/%s", `{"error":"Impossible de retrouver la recette"}`},
		{"/menus/%s/recipies/%s", `{"error":"Impossible de retrouver le menu"}`},
	} {
		for _, id := range []string{"abc", "0", "-1", "9223372036854775808"} {
			for _, path := range []string{fmt.Sprintf(tc.path, id, "2"), fmt.Sprintf(tc.path, "1", id)} {
				checkAssociationResponse(t, router, http.MethodDelete, path, "", http.StatusBadRequest, `{"error":"Identifiant(s) incorrect(s)"}`)
			}
		}
		checkAssociationResponse(t, router, http.MethodDelete, fmt.Sprintf(tc.path, "1", "2"), "", http.StatusInternalServerError, tc.want)
	}
}

func TestAssociationDeleteDatabase(t *testing.T) {
	db := associationTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := db.Exec(ctx, `
 INSERT INTO ingredients (id,name) OVERRIDING SYSTEM VALUE VALUES (11,'Tomate'),(12,'Oignon');
 INSERT INTO recipies (id,name) OVERRIDING SYSTEM VALUE VALUES (21,'Soupe'),(22,'Salade');
 INSERT INTO menus (id,name) OVERRIDING SYSTEM VALUE VALUES (31,'Midi'),(32,'Soir');
 INSERT INTO include_ingredients (id_recipe,id_ingredient,count) VALUES (21,11,1),(21,12,2),(22,11,3);
 INSERT INTO include_recipies (id_menu,id_recipe,count) VALUES (31,21,1),(31,22,2),(32,21,3);
 `)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	Register(router, db)
	for _, tc := range []struct{ path, want string }{
		{"/recipies/99/ingredients/11", `{"error":"La recette renseignée n'existe pas"}`},
		{"/recipies/21/ingredients/99", `{"error":"L'ingrédient renseigné n'existe pas"}`},
		{"/menus/99/recipies/21", `{"error":"Le menu renseigné n'existe pas"}`},
		{"/menus/31/recipies/99", `{"error":"La recette renseignée n'existe pas"}`},
	} {
		checkAssociationResponse(t, router, http.MethodDelete, tc.path, "", http.StatusNotFound, tc.want)
	}
	for _, tc := range []struct{ path, query string }{
		{"/recipies/21/ingredients/11", `SELECT count(*) = 2
 AND count(*) FILTER (WHERE id_recipe = 21 AND id_ingredient = 12 AND count = 2) = 1
 AND count(*) FILTER (WHERE id_recipe = 22 AND id_ingredient = 11 AND count = 3) = 1
 FROM include_ingredients`},
		{"/menus/31/recipies/21", `SELECT count(*) = 2
 AND count(*) FILTER (WHERE id_menu = 31 AND id_recipe = 22 AND count = 2) = 1
 AND count(*) FILTER (WHERE id_menu = 32 AND id_recipe = 21 AND count = 3) = 1
 FROM include_recipies`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			for attempt := 1; attempt <= 2; attempt++ {
				response := httptest.NewRecorder()
				router.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, tc.path, nil))
				if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
					t.Fatalf("attempt %d: got %d %q, want empty 204", attempt, response.Code, response.Body.String())
				}
			}
			var intact bool
			if err := db.QueryRow(ctx, tc.query).Scan(&intact); err != nil {
				t.Fatal(err)
			}
			if !intact {
				t.Fatal("expected only the two unrelated associations with their original counts")
			}
		})
	}
}
