package blog

import (
	"encoding/xml"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	siteURL = "https://nestorpons.com"
)

// baseDir es relativa al directorio de ejecución del servidor (/app).
var baseDir = "components/blog"

type Post struct {
	Slug        string
	Title       string
	Excerpt     string
	Category    string
	Tags        []string
	Date        time.Time
	DateISO     string
	DateDisplay string
	ReadingTime int
	Draft       bool
	Body        template.HTML
}

type PageData struct {
	PageTitle       string
	PageDescription string
	OGType          string
	Canonical       string
	Posts           []Post
	Categories      []string
	ActiveCategory  string
	Total           int
	Post            Post
	More            []Post
}

var meses = [...]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

func formatDateES(t time.Time) string {
	return t.Format("2") + " de " + meses[t.Month()-1] + " de " + t.Format("2006")
}

func parsePost(slug, raw string) (Post, error) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	meta := map[string]string{}
	body := raw

	lines := strings.Split(raw, "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		end := -1
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				end = i
				break
			}
		}
		if end > 0 {
			for i := 1; i < end; i++ {
				line := lines[i]
				if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
					continue
				}
				key, value, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				key = strings.ToLower(strings.TrimSpace(key))
				value = strings.TrimSpace(value)
				value = strings.Trim(value, `"'`)
				meta[key] = value
			}
			body = strings.Join(lines[end+1:], "\n")
		}
	}

	title := strings.TrimSpace(meta["title"])
	if title == "" {
		return Post{}, &parseError{slug, "falta el título"}
	}

	var date time.Time
	var err error
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04"} {
		date, err = time.Parse(layout, meta["date"])
		if err == nil {
			break
		}
	}
	if err != nil {
		return Post{}, &parseError{slug, "fecha inválida"}
	}

	category := strings.TrimSpace(meta["category"])
	if category == "" {
		category = "General"
	}

	var tags []string
	if rawTags := meta["tags"]; rawTags != "" {
		rawTags = strings.Trim(rawTags, "[]")
		for _, tag := range strings.Split(rawTags, ",") {
			tag = strings.Trim(strings.TrimSpace(tag), `"'`)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	body = strings.TrimSpace(body)
	excerpt := strings.TrimSpace(meta["excerpt"])
	if excerpt == "" {
		excerpt = excerptFrom(body)
	}

	words := len(strings.Fields(plainText(body)))
	reading := (words + 199) / 200
	if reading < 1 {
		reading = 1
	}

	return Post{
		Slug:        slug,
		Title:       title,
		Excerpt:     excerpt,
		Category:    category,
		Tags:        tags,
		Date:        date,
		DateISO:     date.Format("2006-01-02"),
		DateDisplay: formatDateES(date),
		ReadingTime: reading,
		Draft:       strings.EqualFold(meta["draft"], "true") || meta["draft"] == "1",
		Body:        renderMarkdown(body),
	}, nil
}

type parseError struct {
	slug string
	msg  string
}

func (e *parseError) Error() string { return "post " + e.slug + ": " + e.msg }

func loadPosts(dir string) ([]Post, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var posts []Post
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			log.Printf("blog: error leyendo %s: %v", entry.Name(), err)
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		post, err := parsePost(slug, string(data))
		if err != nil {
			log.Printf("blog: %v", err)
			continue
		}
		posts = append(posts, post)
	}

	sort.SliceStable(posts, func(i, j int) bool {
		if posts[i].Date.Equal(posts[j].Date) {
			return posts[i].Title < posts[j].Title
		}
		return posts[i].Date.After(posts[j].Date)
	})
	return posts, nil
}

func publishedPosts(posts []Post) []Post {
	out := make([]Post, 0, len(posts))
	for _, p := range posts {
		if !p.Draft {
			out = append(out, p)
		}
	}
	return out
}

func categoriesOf(posts []Post) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range posts {
		if !seen[p.Category] {
			seen[p.Category] = true
			out = append(out, p.Category)
		}
	}
	sort.Strings(out)
	return out
}

func renderPage(w http.ResponseWriter, status int, data PageData, templateName, pageFile string) {
	files := []string{
		filepath.Join(baseDir, "layout.html"),
		filepath.Join(baseDir, pageFile),
	}
	tmpl, err := template.New("blog").ParseFiles(files...)
	if err != nil {
		log.Printf("blog: error de plantilla: %v", err)
		http.Error(w, "blog template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, templateName, data); err != nil {
		log.Printf("blog: error renderizando %s: %v", pageFile, err)
	}
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	posts, err := loadPosts(filepath.Join(baseDir, "posts"))
	if err != nil {
		log.Printf("blog: error cargando entradas: %v", err)
		http.Error(w, "blog load error", http.StatusInternalServerError)
		return
	}
	published := publishedPosts(posts)
	categories := categoriesOf(published)

	active := strings.TrimSpace(r.URL.Query().Get("categoria"))
	if active != "" {
		matched := ""
		for _, c := range categories {
			if strings.EqualFold(c, active) {
				matched = c
				break
			}
		}
		active = matched
	}

	filtered := published
	if active != "" {
		filtered = nil
		for _, p := range published {
			if p.Category == active {
				filtered = append(filtered, p)
			}
		}
	}

	data := PageData{
		PageTitle:       "Blog | Néstor Pons · IA aplicada, proyectos y aprendizaje",
		PageDescription: "Notas sobre integración de IA en empresas, proyectos que voy construyendo y decisiones técnicas del día a día.",
		OGType:          "website",
		Canonical:       siteURL + "/blog/",
		Posts:           filtered,
		Categories:      categories,
		ActiveCategory:  active,
		Total:           len(filtered),
	}
	renderPage(w, http.StatusOK, data, "index", "index.html")
}

func servePost(w http.ResponseWriter, r *http.Request, slug string) {
	posts, err := loadPosts(filepath.Join(baseDir, "posts"))
	if err != nil {
		log.Printf("blog: error cargando entradas: %v", err)
		http.Error(w, "blog load error", http.StatusInternalServerError)
		return
	}
	published := publishedPosts(posts)

	var found *Post
	for i := range published {
		if published[i].Slug == slug {
			found = &published[i]
			break
		}
	}
	if found == nil {
		serveNotFound(w, r)
		return
	}
	// "Más entradas" excluye la actual y muestra las más recientes.
	var more []Post
	for _, p := range published {
		if p.Slug != slug && len(more) < 3 {
			more = append(more, p)
		}
	}

	data := PageData{
		PageTitle:       found.Title + " | Blog | Néstor Pons",
		PageDescription: found.Excerpt,
		OGType:          "article",
		Canonical:       siteURL + "/blog/" + found.Slug + "/",
		Post:            *found,
		More:            more,
	}
	renderPage(w, http.StatusOK, data, "post", "post.html")
}

func serveNotFound(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		PageTitle:       "Entrada no encontrada | Blog | Néstor Pons",
		PageDescription: "La entrada que buscas no existe o se ha movido.",
		OGType:          "website",
		Canonical:       siteURL + "/blog/",
	}
	renderPage(w, http.StatusNotFound, data, "notfound", "notfound.html")
}

type rssFeed struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel rssChan  `xml:"channel"`
}

type rssChan struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
	Category    string `xml:"category"`
}

func serveFeed(w http.ResponseWriter, r *http.Request) {
	posts, err := loadPosts(filepath.Join(baseDir, "posts"))
	if err != nil {
		log.Printf("blog: error cargando feed: %v", err)
		http.Error(w, "feed load error", http.StatusInternalServerError)
		return
	}
	published := publishedPosts(posts)

	feed := rssFeed{
		Version: "2.0",
		Channel: rssChan{
			Title:       "Blog · Néstor Pons",
			Link:        siteURL + "/blog/",
			Description: "Notas sobre integración de IA en empresas, proyectos y aprendizaje.",
			Language:    "es",
		},
	}
	for _, p := range published {
		link := siteURL + "/blog/" + p.Slug + "/"
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        link,
			PubDate:     p.Date.Format(time.RFC1123Z),
			Description: p.Excerpt,
			Category:    p.Category,
		})
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		http.Error(w, "feed error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(out)
}

// Handler sirve /blog (índice, entradas y feed RSS).
func Handler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/blog")
	switch {
	case path == "":
		http.Redirect(w, r, "/blog/", http.StatusMovedPermanently)
	case path == "/":
		serveIndex(w, r)
	case path == "/feed":
		serveFeed(w, r)
	case strings.HasPrefix(path, "/"):
		slug := strings.Trim(strings.TrimPrefix(path, "/"), "/")
		if slug == "" || strings.Contains(slug, "/") {
			serveNotFound(w, r)
			return
		}
		servePost(w, r, slug)
	default:
		serveNotFound(w, r)
	}
}
