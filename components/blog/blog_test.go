package blog

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const samplePost = "---\n" +
	"title: Prueba de entrada\n" +
	"date: 2026-12-17\n" +
	"category: IA\n" +
	"tags: go, htmx, blog\n" +
	"excerpt: Un extracto de prueba.\n" +
	"---\n\n" +
	"## Primera sección\n\n" +
	"Un párrafo con **negrita**, *cursiva* y `código`.\n\n" +
	"- Uno\n- Dos\n\n" +
	"> Una cita\n\n" +
	"1. Paso uno\n2. Paso dos\n\n" +
	"```go\n" +
	"fmt.Println(\"hola\")\n" +
	"```\n\n" +
	"[Enlace](https://example.com) y <script>alert(1)</script>.\n"

func TestParsePost(t *testing.T) {
	post, err := parsePost("prueba", samplePost)
	if err != nil {
		t.Fatalf("parsePost: %v", err)
	}
	if post.Title != "Prueba de entrada" {
		t.Errorf("title = %q", post.Title)
	}
	if post.Category != "IA" {
		t.Errorf("category = %q", post.Category)
	}
	if len(post.Tags) != 3 || post.Tags[1] != "htmx" {
		t.Errorf("tags = %v", post.Tags)
	}
	if post.DateISO != "2026-12-17" || post.DateDisplay != "17 de diciembre de 2026" {
		t.Errorf("date = %q / %q", post.DateISO, post.DateDisplay)
	}
	if post.Excerpt != "Un extracto de prueba." {
		t.Errorf("excerpt = %q", post.Excerpt)
	}
	if post.ReadingTime < 1 {
		t.Errorf("reading time = %d", post.ReadingTime)
	}
	body := string(post.Body)
	for _, want := range []string{
		"<h2>Primera sección</h2>",
		"<strong>negrita</strong>",
		"<em>cursiva</em>",
		"<code>código</code>",
		"<ul>",
		"<blockquote>",
		"<ol>",
		`<pre><code class="language-go">`,
		`<a href="https://example.com" target="_blank" rel="noopener">Enlace</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body no contiene %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "<script>") {
		t.Errorf("HTML sin escapar en el body:\n%s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("no se escapó el script:\n%s", body)
	}
}

func TestParsePostErrors(t *testing.T) {
	if _, err := parsePost("sin-titulo", "---\ndate: 2026-12-17\n---\nHola"); err == nil {
		t.Error("esperaba error sin título")
	}
	if _, err := parsePost("sin-fecha", "---\ntitle: Hola\n---\nHola"); err == nil {
		t.Error("esperaba error sin fecha")
	}
}

func TestParsePostDerivesExcerpt(t *testing.T) {
	post, err := parsePost("auto", "---\ntitle: Auto\ndate: 2026-01-02\n---\n## Hola\n\nTexto **plano** con [un enlace](https://example.com).")
	if err != nil {
		t.Fatalf("parsePost: %v", err)
	}
	if post.Category != "General" {
		t.Errorf("category por defecto = %q", post.Category)
	}
	if !strings.Contains(post.Excerpt, "Texto plano con un enlace.") {
		t.Errorf("excerpt derivado = %q", post.Excerpt)
	}
}

func TestLoadPostsOrderAndDrafts(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("viejo.md", "---\ntitle: Viejo\ndate: 2026-11-01\n---\nHola")
	write("nuevo.md", "---\ntitle: Nuevo\ndate: 2026-12-10\ncategory: IA\n---\nHola")
	write("borrador.md", "---\ntitle: Borrador\ndate: 2026-12-12\ndraft: true\n---\nHola")
	write("roto.md", "---\ntitle: Roto\n---\nHola")
	write("notas.txt", "ignorame")

	posts, err := loadPosts(dir)
	if err != nil {
		t.Fatalf("loadPosts: %v", err)
	}
	if len(posts) != 3 {
		t.Fatalf("posts = %d (%v)", len(posts), posts)
	}
	if posts[0].Slug != "borrador" || posts[1].Slug != "nuevo" || posts[2].Slug != "viejo" {
		t.Errorf("orden = %s, %s, %s", posts[0].Slug, posts[1].Slug, posts[2].Slug)
	}
	pub := publishedPosts(posts)
	if len(pub) != 2 || pub[0].Slug != "nuevo" {
		t.Errorf("publicados = %v", pub)
	}
	cats := categoriesOf(pub)
	if len(cats) != 2 {
		t.Errorf("categorías = %v", cats)
	}
}

func TestHandlerRoutes(t *testing.T) {
	old := baseDir
	baseDir = "."
	defer func() { baseDir = old }()

	cases := []struct {
		path   string
		status int
		want   string
	}{
		{"/blog", http.StatusMovedPermanently, ""},
		{"/blog/", http.StatusOK, "por-que-abro-este-blog"},
		{"/blog/por-que-abro-este-blog/", http.StatusOK, "Por qué abro este blog"},
		{"/blog/?categoria=IA", http.StatusOK, "Integrar IA sin cambiar tu ERP"},
		{"/blog/feed", http.StatusOK, "<rss"},
		{"/blog/no-existe/", http.StatusNotFound, "Entrada no encontrada"},
		{"/blog/a/b", http.StatusNotFound, "Entrada no encontrada"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)
		if rec.Code != tc.status {
			t.Errorf("%s: status = %d, esperado %d", tc.path, rec.Code, tc.status)
		}
		if tc.want != "" && !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: body no contiene %q", tc.path, tc.want)
		}
	}
}

func TestBlogKeepsSiteNavigation(t *testing.T) {
	old := baseDir
	baseDir = "."
	defer func() { baseDir = old }()

	req := httptest.NewRequest(http.MethodGet, "/blog/", nil)
	rec := httptest.NewRecorder()
	Handler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<div class="logo">Néstor<span>Pons</span>.com</div>`,
		`href="/#about"`,
		`href="/#integracion"`,
		`href="/#projects"`,
		`href="/#experience"`,
		`href="/blog/"`,
		`href="/#skills"`,
		`href="/#chat"`,
		`href="/#contact"`,
		"Tecnologías",
		"Asistente",
		`id="lang-switch"`,
		"/api/components/header/translator.js",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("la navegación del blog no contiene %q", want)
		}
	}
}
