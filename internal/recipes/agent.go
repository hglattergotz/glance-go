package recipes

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// IngestionPrompt is the recipe extraction prompt with the default tag guidance.
// It is the text an agent follows before calling recipe create. It matches the
// locked system prompt used when the tag list is empty.
func IngestionPrompt() string { return SystemPrompt(nil) }

// MinimalExample is a complete recipe body with only the fields a small recipe needs.
const MinimalExample = `{"title":"Pancakes","ingredients":[{"item":"flour","amount":"1","unit":"cup"}],"instructions":["Whisk together\n**1 cup flour**"],"suggestedTags":["breakfast"]}`

// ParseFormed validates one recipe JSON object in the ingestion-prompt shape.
// Title, ingredients, and instructions are required. suggestedTags, when present
// and not null, must be an array. A url field is ignored.
func ParseFormed(content string) (Parsed, error) {
	jsonContent := stripFence(strings.TrimSpace(content))
	if jsonContent == "" {
		return Parsed{}, errors.New("Recipe JSON is required")
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(jsonContent), &raw); err != nil {
		var anyv any
		if err2 := json.Unmarshal([]byte(jsonContent), &anyv); err2 != nil {
			return Parsed{}, fmt.Errorf("Invalid JSON: %s", err2.Error())
		}
		return Parsed{}, errors.New("Recipe must be a JSON object")
	}
	if raw["suggestedTags"] != nil {
		if _, isArray := raw["suggestedTags"].([]any); !isArray {
			return Parsed{}, errors.New("suggestedTags must be an array of strings")
		}
	}
	return ParseOpenAIResponse(jsonContent)
}

// RecipeShapeHelp documents the JSON object recipe create stores.
func RecipeShapeHelp() string {
	return `Required fields are title, ingredients, and instructions.
title is a non-empty string. ingredients is an array of objects with item, amount, and unit.
instructions is an array of strings.
suggestedTags is an array of tag names. Each name is stored in lower case, created when it does not already exist, and linked to the recipe.
detectedLanguage, timing, servings, equipment, and notes are optional and follow the ingestion prompt.
The stored row uses sourceType "text". A url field is ignored.

Shape:
{
  "title": "Recipe Name",
  "ingredients": [
    { "item": "ingredient name", "amount": "quantity", "unit": "measurement unit" }
  ],
  "instructions": ["Step 1 description"],
  "suggestedTags": ["breakfast"],
  "detectedLanguage": null,
  "timing": {
    "prepTimeMinutes": 10,
    "cookTimeMinutes": 5,
    "totalTimeMinutes": 15,
    "timingSource": "explicit",
    "timingNotes": null
  },
  "servings": "4 servings",
  "equipment": ["whisk"],
  "notes": ["Serve warm"]
}

Minimal example:
` + MinimalExample + `

Rejected: the body is not a JSON object, title is missing or blank, ingredients is not an array, instructions is not an array, suggestedTags is present and is not an array.
`
}

// UpdateRulesHelp documents PUT /api/recipe/:id and the tag replace.
func UpdateRulesHelp() string {
	return `A partial JSON object. Keys that are present replace that column. Omitted keys stay as they are.
  title              string. A present value replaces the title, including an empty string.
  ingredients        array of {"item","amount","unit"}. A non-array is stored as [].
  instructions       array of strings. A non-array is stored as [].
  prepTimeMinutes    number or string. Sets timingSource to "manual".
  cookTimeMinutes    number or string. Sets timingSource to "manual".
  totalTimeMinutes   number or string. Sets timingSource to "manual".
  timingNotes        string. An empty string or a non-string clears it.
  servings           string. An empty string or a non-string clears it.
  equipment          array of strings. A non-array is stored as [].
  notes              array of strings. A non-array is stored as [].

A time value of 0, an empty string, or a value with no leading integer is stored as null.
A string such as "45 min" uses the leading integer. Any of the three time keys sets timingSource to "manual".

tagIds replaces the recipe's tags in one transaction. Omit tagIds to leave tags unchanged.
[] clears every tag. tagIds must be an array. Anything else is rejected with "tagIds must be an array of numbers".
Elements that are not numbers are skipped. A failed insert rolls back that replace, so the previous tags stay.
Tag names and suggestedTags are ignored on update. Search prints each tag id.

Other keys are ignored.

Rejected before any write: the body is not a JSON object, the recipe id does not exist, tagIds is present and is not an array.
An empty title is stored. Unknown keys are ignored.
`
}

// SearchHelpBody documents glance recipe search.
func SearchHelpBody() string {
	return `Print recipes whose title or body contains the query, case-insensitive.
The body is ingredients, instructions, notes, equipment, servings, and timing notes. Tag names are not searched.
An empty query lists every recipe. Results are ordered by title, then id.
Each line is one JSON object:

{"id":1,"title":"Pancakes","tags":[{"id":2,"name":"breakfast"}]}

The database is <data-dir>/glance.db, or $DATABASE_PATH when that is set.
`
}

// AgentText is the body of GET /llms.txt.
func AgentText() string {
	return `Glance recipes for an agent

Turn a recipe page into JSON yourself, then store that JSON. Do not send the page URL to POST /api/recipe/create-from-url. That endpoint fetches the page and calls OpenAI. Do not POST a file to POST /api/recipe/create for this job. That endpoint also calls OpenAI.

The primary path is the data directory on the machine that holds the database.
  glance recipe create --data-dir DIR
writes <data-dir>/glance.db (default directory "data", or $GLANCE_DATA_DIR). $DATABASE_PATH overrides the database file.
Pass --url http://127.0.0.1:3012 only when a running server should store the recipe. That posts the JSON to POST /api/recipe/json. The server does not fetch a URL and does not call OpenAI.

Search
  glance recipe search [query]
` + SearchHelpBody() + `
From the server, GET /api/recipe returns every recipe and GET /api/recipe/{id} returns one. Filter the title and body yourself. GET /api/recipe/tags lists tag ids.

Create
  glance recipe create --file recipe.json
  glance recipe create < recipe.json
  glance recipe create --url http://127.0.0.1:3012 --file recipe.json
  POST /api/recipe/json

` + RecipeShapeHelp() + `
The ingestion prompt is printed by "glance recipe prompt" and copied at the end of this file. Follow it when turning a page into the JSON above.

Update
  glance recipe update ID --file patch.json
  glance recipe update --url http://127.0.0.1:3012 ID --file patch.json

On the server, recipe fields go to PUT /api/recipe/{id} and tagIds goes to PUT /api/recipe/{id}/tags with {"tagIds":[1,2]}.
With --url those are two requests. tagIds is still one transaction. Locally, a rejected tagIds array is refused before either write. The field write runs first, then tagIds replaces tags in one transaction.

` + UpdateRulesHelp() + `
Example:
{"title":"Buttermilk Pancakes","tagIds":[1,2]}

Ingestion prompt:

` + IngestionPrompt() + "\n"
}
