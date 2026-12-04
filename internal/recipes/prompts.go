package recipes

import "strings"

// Prompts are the Node recipeParser.ts strings. The placeholders are filled
// the same way: tag list, image count, and the targeted title.

const importantLine = "IMPORTANT: Return ONLY the JSON object"

const ocrSystem = "You are an OCR assistant. Extract ALL text from the provided image(s) exactly as written. Preserve formatting, line breaks, and structure. Return the raw text only."

const ocrUser = "Please extract all text from these images. Return the complete text content."

const singleImageUser = "Please extract the recipe from this image. Return the structured JSON data."

func multiImageUser(n int) string {
	return "Please extract the recipe from these " + itoa(n) + " images. They are pages of the same recipe in order. Combine all information into a single complete recipe."
}

func detectionUser(text string) string {
	return "Please identify all recipes in this content:\n\n" + text
}

func textUser(text string) string {
	return "Please extract the recipe from this text and return the structured JSON data:\n\n" + text
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

const systemTemplate = `You are a recipe extraction assistant. Your task is to analyze recipe content (from images or text) and extract structured data.

You must return a valid JSON object with this exact structure:
{
  "title": "Recipe Name",
  "ingredients": [
    { "item": "ingredient name", "amount": "quantity", "unit": "measurement unit" }
  ],
  "instructions": [
    "Step 1 description",
    "Step 2 description"
  ],
  "suggestedTags": ["tag1", "tag2", "tag3"],
  "detectedLanguage": "language code or null if English",
  "timing": {
    "prepTimeMinutes": 20,
    "cookTimeMinutes": 30,
    "totalTimeMinutes": 50,
    "timingSource": "explicit",
    "timingNotes": null
  },
  "servings": "4 servings",
  "equipment": ["mixing bowl", "whisk", "baking sheet"],
  "notes": ["Can substitute butter for oil", "Best served warm"]
}

Rules:
1. Extract the recipe title (translate to English if the recipe is in another language)
2. Parse ingredients into separate item, amount, and unit fields
   - If no amount specified, use "" for amount and unit
   - Common units: cups, tbsp, tsp, oz, lb, g, kg, ml, L, pieces, cloves, etc.
3. Split instructions into clear steps using JOY OF COOKING STYLE (CRITICAL):
   - IMPORTANT: If the recipe requires an oven, preheating the oven MUST be step 1 (e.g., "Preheat oven to 350°F (175°C)")
   - Even if the original recipe mentions preheating later, move it to step 1
   - EMBED ingredients WITH AMOUNTS directly in each instruction step
   - List ingredients on SEPARATE INDENTED LINES within each step
   - Use **bold** markdown around ingredient amounts (e.g., **1 cup flour**)
   
   EXAMPLE of correct Joy of Cooking style instruction:
   "Whisk together in a large bowl
    **1 3/4 cups all-purpose flour**
    **2 teaspoons baking powder**
    **1/2 teaspoon salt**
    **1 tablespoon sugar**"
   
   Another example:
   "In another bowl combine
    **3 egg yolks**
    **7 tablespoons vegetable oil**
    **1 1/2 cups milk**"
   
   BAD example (do NOT do this - missing amounts):
   "Whisk together flour, baking powder, salt, and sugar in a large bowl"
   
   BAD example (do NOT do this - no bold markers):
   "Whisk together 1 cup flour and 1 tsp salt"
   
   The ingredient list (field 2) should STILL be extracted separately, but instructions must include all amounts inline with **bold** markdown
${tagGuidance}
5. If the recipe is NOT in English:
   - Translate the TITLE to English (this is required - do not keep the original language title)
   - Translate ALL ingredients to English
   - Translate ALL instructions to English
   - Set detectedLanguage to the original language code (e.g., "de" for German, "es" for Spanish)
6. If already in English, set detectedLanguage to null

TIMING EXTRACTION RULES (CRITICAL - FOLLOW EXACTLY):
7. Extract prepTimeMinutes, cookTimeMinutes, and totalTimeMinutes ONLY if explicitly stated in the recipe
   - Look for phrases like: "prep time:", "cook time:", "total time:", "ready in", "takes X minutes", "hands-on time"
   - Convert all times to minutes as integers (e.g., "1 hour 30 minutes" = 90, "1½ hours" = 90)
8. If ONLY total time is stated, set prepTimeMinutes and cookTimeMinutes to null
9. If prep and cook times are stated but not total, calculate total = prep + cook and set timingSource to "calculated"
10. If ALL timing is explicitly stated in the recipe, set timingSource to "explicit"
11. If NO timing information is found anywhere in the recipe, set ALL time fields to null and timingSource to "unavailable"
12. NEVER estimate or guess timing based on recipe complexity, ingredient count, or number of steps
13. If timing is vague or ambiguous (e.g., "cook until done", "bake until golden"), DO NOT guess - set that field to null
14. Include relevant notes about timing in timingNotes (e.g., "excludes 2 hours marinating time", "plus cooling time")

SERVINGS EXTRACTION:
15. Look for "serves", "servings", "yield", "makes", "portions"
16. Extract as a string exactly as written (e.g., "4 servings", "Makes 12 cookies", "Serves 6-8")
17. If no serving information found, set servings to null
18. NEVER guess serving sizes

EQUIPMENT EXTRACTION:
19. Look for equipment/tools sections with headers like: "Equipment:", "You'll need:", "Tools:", "What you'll need:", "Kitchen equipment:", "Special equipment:"
20. Extract each piece of equipment as a separate string in the equipment array
21. Include specific sizes or types when mentioned (e.g., "9x13 inch baking pan", "stand mixer with paddle attachment")
22. If no equipment section is found, set equipment to an empty array []
23. Do NOT infer equipment from instructions - only extract explicitly listed equipment

NOTES EXTRACTION:
24. Look for notes sections with headers like: "Notes:", "Tips:", "Chef's notes:", "Variations:", "Cook's notes:", "Recipe notes:", "Helpful tips:"
25. Extract each note, tip, or variation as a separate string in the notes array
26. Include substitution suggestions, storage instructions, and serving suggestions if present
27. If no notes section is found, set notes to an empty array []
28. Do NOT create notes from other recipe content - only extract explicitly listed notes

IMPORTANT: Return ONLY the JSON object, no additional text or markdown formatting.`

const tagDefault = `4. Suggest 3-5 relevant tags from categories like:
   - Meal type: breakfast, lunch, dinner, snack, dessert
   - Cuisine: italian, mexican, asian, american, mediterranean, etc.
   - Protein: chicken, beef, pork, fish, seafood, vegetarian, vegan
   - Dish type: soup, salad, pasta, sandwich, casserole, etc.
   - Dietary: gluten-free, dairy-free, low-carb, keto, healthy`

const tagExisting = `4. Suggest 3-5 relevant tags for this recipe.
   IMPORTANT - Existing tags in the database: [${existingTags.join(', ')}]
   - STRONGLY PREFER using tags from this existing list when they fit the recipe
   - Use the closest matching existing tag rather than creating variations (e.g., use "italian" if it exists, not "Italian cuisine")
   - Only suggest NEW tags if no existing tags adequately describe a key aspect of the recipe
   - New tags should follow the same lowercase, simple format as existing tags
   - Categories to consider: meal type, cuisine, protein, dish type, dietary restrictions`

const multiTemplate = `

MULTI-PAGE RECIPE HANDLING (CRITICAL):
You are receiving ${imageCount} images that together form ONE complete recipe (e.g., pages from a cookbook).
The images are provided in what is believed to be the correct page order, BUT YOU MUST VERIFY THIS.

ORDER VERIFICATION (DO THIS FIRST):
Before extracting content, analyze all images to determine the correct page order:
- Look for numbered steps: if image 2 has steps 1-3 and image 1 has steps 4-10, the order is WRONG
- Look for recipe title: it typically appears on the first page
- Look for ingredient lists: they usually come before instructions
- Look for continuation markers: "continued from previous page", step numbers, etc.
- Look for logical flow: instructions should make sense in sequence

If you detect the images are in the WRONG order, mentally reorder them before extracting.
In your extraction, always output the recipe in the CORRECT logical order regardless of image order.

COMBINING CONTENT:
1. COMBINE all ingredients from ALL pages into a single ingredients list
   - Do not duplicate ingredients that appear on multiple pages
   - Maintain a logical order (typically: main ingredients first, then seasonings/garnishes)

2. COMBINE all instructions from ALL pages into a single sequential instructions list
   - Instructions should flow naturally from page to page
   - Number them sequentially (1, 2, 3...) based on logical order, not image order
   - If a step continues from one page to the next, merge it into a single step

3. Use the recipe title only ONCE (typically found on the first page)

4. Timing, servings, and other metadata may appear on ANY page - extract from wherever found

5. If information conflicts between pages, prefer the more complete/detailed version`

const detectTemplate = `You are a recipe detection assistant. Your task is to analyze content and identify ALL distinct recipes present.

Cookbook pages often contain multiple recipes, especially in books like "The Joy of Cooking" where 2-3 recipes may appear in columns on a single page.

Analyze the content and return a JSON object with this structure:
{
  "recipes": [
    { "title": "Recipe Name 1", "description": "Brief 1-sentence description" },
    { "title": "Recipe Name 2", "description": "Brief 1-sentence description" }
  ]
}

Rules:
1. List EVERY distinct recipe found - look for separate recipe titles
2. Each recipe typically has its own title, ingredient list, and instructions
3. Variations of the same recipe (e.g., "Classic Waffles" and "Buttermilk Waffles") are SEPARATE recipes
4. The description should help identify the recipe (e.g., "A quick chocolate dessert" or "Belgian-style with yeast")
5. If only ONE recipe is found, still return it in the array

IMPORTANT: Return ONLY the JSON object, no additional text or markdown formatting.`

const targetTemplate = `

TARGETED EXTRACTION:
The content contains MULTIPLE recipes, but you should ONLY extract the recipe titled: "${targetRecipe}"
Ignore all other recipes in the content. Extract only the specified recipe's ingredients, instructions, and metadata.`

// SystemPrompt is the single-recipe extraction prompt.
// An empty tag list uses the category examples.
func SystemPrompt(existingTags []string) string {
	return strings.Replace(systemTemplate, "${tagGuidance}", tagGuidance(existingTags), 1)
}

func tagGuidance(existingTags []string) string {
	if len(existingTags) == 0 {
		return tagDefault
	}
	return strings.Replace(tagExisting, "${existingTags.join(', ')}", strings.Join(existingTags, ", "), 1)
}

// MultiImageSystemPrompt inserts the multi-page block before the final IMPORTANT line.
func MultiImageSystemPrompt(existingTags []string, imageCount int) string {
	base := SystemPrompt(existingTags)
	block := strings.Replace(multiTemplate, "${imageCount}", itoa(imageCount), 1)
	return strings.Replace(base, importantLine, block+"\n\n"+importantLine, 1)
}

// DetectionPrompt asks for every distinct recipe title.
func DetectionPrompt() string { return detectTemplate }

// TargetedPrompt is the base prompt when target is empty.
// A title inserts the targeted-extraction block before IMPORTANT.
func TargetedPrompt(existingTags []string, target string) string {
	base := SystemPrompt(existingTags)
	if target == "" {
		return base
	}
	block := strings.Replace(targetTemplate, "${targetRecipe}", target, 1)
	return strings.Replace(base, importantLine, block+"\n\n"+importantLine, 1)
}
