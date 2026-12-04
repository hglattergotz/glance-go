package recipes

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	jsonLDPattern = regexp.MustCompile(`(?i)<script[^>]*type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	reScript      = regexp.MustCompile(`(?i)<script[^>]*>[\s\S]*?</script>`)
	reStyle       = regexp.MustCompile(`(?i)<style[^>]*>[\s\S]*?</style>`)
	reNav         = regexp.MustCompile(`(?i)<nav[^>]*>[\s\S]*?</nav>`)
	reFooter      = regexp.MustCompile(`(?i)<footer[^>]*>[\s\S]*?</footer>`)
	reHeader      = regexp.MustCompile(`(?i)<header[^>]*>[\s\S]*?</header>`)
	reHOpen       = regexp.MustCompile(`(?i)<h[1-6][^>]*>`)
	reHClose      = regexp.MustCompile(`(?i)</h[1-6]>`)
	reLiOpen      = regexp.MustCompile(`(?i)<li[^>]*>`)
	reLiClose     = regexp.MustCompile(`(?i)</li>`)
	rePOpen       = regexp.MustCompile(`(?i)<p[^>]*>`)
	rePClose      = regexp.MustCompile(`(?i)</p>`)
	reBr          = regexp.MustCompile(`(?i)<br\s*/?>`)
	reDivOpen     = regexp.MustCompile(`(?i)<div[^>]*>`)
	reDivClose    = regexp.MustCompile(`(?i)</div>`)
	reTags        = regexp.MustCompile(`<[^>]+>`)
	reSpaces      = regexp.MustCompile(`[ \t]+`)
	reBlank       = regexp.MustCompile(`\n{3,}`)
	reDuration    = regexp.MustCompile(`^PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$`)
	reGitHub      = regexp.MustCompile(`github\.com/([^/]+)/([^/]+)/blob/(.+)`)
)

// ConvertGitHubURL rewrites a blob URL to raw.githubusercontent.com.
func ConvertGitHubURL(raw string) string {
	m := reGitHub.FindStringSubmatch(raw)
	if m == nil {
		return raw
	}
	return "https://raw.githubusercontent.com/" + m[1] + "/" + m[2] + "/" + m[3]
}

// ValidRecipeURL reports an http or https URL with a host.
func ValidRecipeURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

// RecipeText pulls recipe text out of an HTTP body.
// HTML prefers the first schema.org Recipe JSON-LD block.
func RecipeText(contentType, body string) string {
	if strings.Contains(contentType, "text/html") {
		if text := extractJSONLD(body); text != "" {
			return text
		}
		return extractHTMLText(body)
	}
	return body
}

func extractJSONLD(html string) string {
	matches := jsonLDPattern.FindAllStringSubmatch(html, -1)
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		var data any
		if err := json.Unmarshal([]byte(match[1]), &data); err != nil {
			continue
		}
		schemas := []any{data}
		if arr, ok := data.([]any); ok {
			schemas = arr
		}
		for _, schema := range schemas {
			obj, ok := schema.(map[string]any)
			if !ok {
				continue
			}
			if isRecipeType(obj["@type"]) {
				return formatJSONLD(obj)
			}
			graph, ok := obj["@graph"].([]any)
			if !ok {
				continue
			}
			for _, item := range graph {
				g, ok := item.(map[string]any)
				if ok && isRecipeType(g["@type"]) {
					return formatJSONLD(g)
				}
			}
		}
	}
	return ""
}

func isRecipeType(v any) bool {
	switch t := v.(type) {
	case string:
		return t == "Recipe"
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok && s == "Recipe" {
				return true
			}
		}
	}
	return false
}

func formatJSONLD(recipe map[string]any) string {
	var lines []string
	if truthy(recipe["name"]) {
		lines = append(lines, "# "+jsonText(recipe["name"]), "")
	}
	if truthy(recipe["description"]) {
		lines = append(lines, jsonText(recipe["description"]), "")
	}
	if truthy(recipe["prepTime"]) || truthy(recipe["cookTime"]) || truthy(recipe["totalTime"]) {
		lines = append(lines, "## Time")
		if truthy(recipe["prepTime"]) {
			lines = append(lines, "Prep time: "+parseDuration(recipe["prepTime"]))
		}
		if truthy(recipe["cookTime"]) {
			lines = append(lines, "Cook time: "+parseDuration(recipe["cookTime"]))
		}
		if truthy(recipe["totalTime"]) {
			lines = append(lines, "Total time: "+parseDuration(recipe["totalTime"]))
		}
		lines = append(lines, "")
	}
	if truthy(recipe["recipeYield"]) {
		y := recipe["recipeYield"]
		if arr, ok := y.([]any); ok && len(arr) > 0 {
			y = arr[0]
		}
		lines = append(lines, "Yield: "+jsonText(y), "")
	}
	if ings, ok := recipe["recipeIngredient"].([]any); ok {
		lines = append(lines, "## Ingredients")
		for _, ing := range ings {
			lines = append(lines, "- "+jsonText(ing))
		}
		lines = append(lines, "")
	}
	if recipe["recipeInstructions"] != nil {
		lines = append(lines, "## Instructions")
		instructions := []any{recipe["recipeInstructions"]}
		if arr, ok := recipe["recipeInstructions"].([]any); ok {
			instructions = arr
		}
		stepNum := 1
		for _, step := range instructions {
			switch s := step.(type) {
			case string:
				lines = append(lines, fmt.Sprintf("%d. %s", stepNum, s))
				stepNum++
			case map[string]any:
				typ, _ := s["@type"].(string)
				switch typ {
				case "HowToStep":
					if truthy(s["text"]) {
						lines = append(lines, fmt.Sprintf("%d. %s", stepNum, jsonText(s["text"])))
						stepNum++
					}
				case "HowToSection":
					if truthy(s["name"]) {
						lines = append(lines, "\n### "+jsonText(s["name"]))
					}
					items, _ := s["itemListElement"].([]any)
					for _, sub := range items {
						subMap, ok := sub.(map[string]any)
						if ok && truthy(subMap["text"]) {
							lines = append(lines, fmt.Sprintf("%d. %s", stepNum, jsonText(subMap["text"])))
							stepNum++
						}
					}
				}
			}
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func parseDuration(v any) string {
	s, ok := v.(string)
	if !ok {
		return jsonText(v)
	}
	m := reDuration.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	hours, _ := strconv.Atoi(zero(m[1]))
	minutes, _ := strconv.Atoi(zero(m[2]))
	var parts []string
	if hours > 0 {
		word := "hour"
		if hours > 1 {
			word = "hours"
		}
		parts = append(parts, fmt.Sprintf("%d %s", hours, word))
	}
	if minutes > 0 {
		word := "minute"
		if minutes > 1 {
			word = "minutes"
		}
		parts = append(parts, fmt.Sprintf("%d %s", minutes, word))
	}
	if len(parts) == 0 {
		return s
	}
	return strings.Join(parts, " ")
}

func zero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func extractHTMLText(html string) string {
	text := reScript.ReplaceAllString(html, "")
	text = reStyle.ReplaceAllString(text, "")
	text = reNav.ReplaceAllString(text, "")
	text = reFooter.ReplaceAllString(text, "")
	text = reHeader.ReplaceAllString(text, "")
	text = reHOpen.ReplaceAllString(text, "\n## ")
	text = reHClose.ReplaceAllString(text, "\n")
	text = reLiOpen.ReplaceAllString(text, "\n- ")
	text = reLiClose.ReplaceAllString(text, "")
	text = rePOpen.ReplaceAllString(text, "\n")
	text = rePClose.ReplaceAllString(text, "\n")
	text = reBr.ReplaceAllString(text, "\n")
	text = reDivOpen.ReplaceAllString(text, "\n")
	text = reDivClose.ReplaceAllString(text, "\n")
	text = reTags.ReplaceAllString(text, "")
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", `"`)
	text = strings.ReplaceAll(text, "&#39;", "'")
	text = strings.ReplaceAll(text, "&frac12;", "½")
	text = strings.ReplaceAll(text, "&frac14;", "¼")
	text = strings.ReplaceAll(text, "&frac34;", "¾")
	text = reSpaces.ReplaceAllString(text, " ")
	text = reBlank.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case string:
		return t != ""
	case float64:
		return t != 0
	case bool:
		return t
	default:
		return true
	}
}

func jsonText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}
