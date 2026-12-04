package recipes

import (
	"strings"
	"testing"
)

func TestRecipeTextJSONLD(t *testing.T) {
	html := `<html><script type="application/ld+json">
{"@type":"Recipe","name":"Pancakes","description":"Fluffy","prepTime":"PT1H30M","cookTime":"PT1M","totalTime":"PT2H","recipeYield":["4 servings","extra"],"recipeIngredient":["1 cup flour"],"recipeInstructions":[{"@type":"HowToStep","text":"Mix"},{"@type":"HowToSection","name":"Cook","itemListElement":[{"text":"Simmer"}]}]}
</script><p>this visible page text should not win when JSON-LD is present and is long enough</p></html>`
	text := RecipeText("text/html; charset=utf-8", html)
	for _, want := range []string{"# Pancakes", "Fluffy", "Prep time: 1 hour 30 minutes", "Cook time: 1 minute", "Total time: 2 hours", "Yield: 4 servings", "- 1 cup flour", "1. Mix", "\n### Cook", "2. Simmer"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "visible page") {
		t.Fatal(text)
	}
	graph := `<script type='application/ld+json'>{"@graph":[{"@type":["Recipe"],"name":"Soup","recipeInstructions":"Stir"}]}</script>`
	got := RecipeText("text/html", graph)
	if !strings.Contains(got, "# Soup") || !strings.Contains(got, "1. Stir") {
		t.Fatal(got)
	}
	seconds := RecipeText("text/html", `<script type="application/ld+json">{"@type":"Recipe","name":"X","prepTime":"PT30S"}</script>`)
	if !strings.Contains(seconds, "Prep time: PT30S") {
		t.Fatal(seconds)
	}
}

func TestRecipeTextHTMLFallback(t *testing.T) {
	html := `<html><script>secret words</script><style>.x{}</style><header>nav</header><h1>Title</h1><p>Salt &amp; pepper &frac12; cup is enough for this recipe page.</p></html>`
	text := RecipeText("text/html", html)
	if strings.Contains(text, "secret") || strings.Contains(text, "nav") || !strings.Contains(text, "## Title") || !strings.Contains(text, "Salt & pepper ½ cup") {
		t.Fatal(text)
	}
	plain := "this is plain text that is definitely longer than fifty characters"
	if RecipeText("text/plain", plain) != plain {
		t.Fatal("plain")
	}
}

func TestGitHubAndURL(t *testing.T) {
	got := ConvertGitHubURL("https://github.com/hglattergotz/glance/blob/main/README.md?x=1")
	if got != "https://raw.githubusercontent.com/hglattergotz/glance/main/README.md?x=1" {
		t.Fatal(got)
	}
	if ConvertGitHubURL("https://example.com/a") != "https://example.com/a" {
		t.Fatal("unchanged")
	}
	if !ValidRecipeURL("https://example.com/a") || !ValidRecipeURL("http://example.com") {
		t.Fatal("valid")
	}
	if ValidRecipeURL("ftp://example.com/a") || ValidRecipeURL("notaurl") || ValidRecipeURL("") {
		t.Fatal("invalid")
	}
}
