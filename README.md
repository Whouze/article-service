# Article Service
 
Service artikel sederhana berbasis Go + PostgreSQL dengan dua endpoint: `POST /articles` dan `GET /articles`.
Fokus desain: tetap cepat pada ±50 juta artikel (+200 ribu/hari), author yang sangat timpang, nama author yang tidak unik, konten campuran Indonesia/Inggris, artikel yang bisa diedit, dan trafik baca yang tinggi.
 
## Daftar Isi
1. [Stack](#stack)
2. [Cara Menjalankan](#cara-menjalankan)
3. [API](#api)
4. [Keputusan Desain](#keputusan-desain)
5. [Skema dan Indeks](#skema-dan-indeks)
6. [Query Plan](#query-plan)
7. [Testing](#testing)
8. [Batasan dan Pekerjaan Lanjutan](#batasan-dan-pekerjaan-lanjutan)
9. [Penggunaan AI](#penggunaan-ai)
## Stack
- Go, framework HTTP `gin`
- PostgreSQL ([ISI versi])
- `database/sql` + driver `pgx` (tanpa ORM)
- Migrasi: `goose`
- UUID: `github.com/google/uuid`
Struktur kode berlapis agar mudah dikembangkan (kategori, komentar, dsb.):
 
```
cmd/seed/            program seeder data uji
internal/config      konfigurasi dan koneksi DB
internal/models      entity tabel dan error domain
internal/dto         bentuk request/response API
internal/repository  SQL (database/sql)
internal/service     aturan bisnis
internal/handler     HTTP (gin)
internal/test        test
migrations/          file migrasi goose
docs/query-plans/    skrip dan output EXPLAIN
```
 
## Cara Menjalankan
 
```bash
# 1. siapkan environment (lihat .env.example, jangan commit password asli)
# 2. jalankan PostgreSQL ([ISI: docker compose up -d db] atau instalasi lokal)
# 3. jalankan aplikasi; migrasi dijalankan otomatis saat startup
go run .
```
 
Seed data uji (membutuhkan migrasi sudah berjalan; perintah ini melakukan `TRUNCATE`, jangan arahkan ke database penting):
 
```bash
export DATABASE_URL="postgres://user:pass@localhost:5432/articles?sslmode=disable"
go run ./cmd/seed -n 1000000
```
 
Test:
 
```bash
go test ./... -race -count=1
# integration test membutuhkan database terpisah:
export TEST_DATABASE_URL="postgres://user:pass@localhost:5432/articles_test?sslmode=disable"
```
 
## API
 
Protokol: **REST**.
 
### `POST /articles`
Body:
```json
{ "author_id": "<uuid>", "title": "Judul", "body": "Isi artikel" }
```
- `id` dan `created_at` dibuat server/database, tidak diterima dari klien.
- `title` dan `body` dipangkas spasinya dan tidak boleh kosong (`400`).
- `author_id` yang tidak ada di database menghasilkan `422` (foreign key violation diterjemahkan, bukan `500`).
- Respons `201` berisi `id`, `author_id`, `title`, `body`, `created_at`.
### `GET /articles`
Query parameter (semua opsional):
 
| Parameter | Arti |
|---|---|
| `author` | filter berdasarkan nama author (lihat keputusan nama ganda) |
| `query` | kata kunci di title dan body |
| `cursor` | cursor halaman berikutnya (opaque, dari respons sebelumnya) |
| `limit` | jumlah item, default 10, maksimal 100 |
 
Selalu diurutkan terbaru dulu. Respons:
```json
{
  "items": [
    { "id": "...", "title": "...", "body": "...", "created_at": "...",
      "author": { "id": "...", "name": "..." } }
  ],
  "next_cursor": "...",
  "has_more": true
}
```
 
Kode status: `200`, `400` (parameter/cursor tidak valid), `504` (timeout), `500`.
 
## Keputusan Desain
 
### 1. Nama author tidak unik
**Keputusan: filter `author` mencocokkan nama secara persis dan mencakup semua `authors.id` yang bernama sama.**
Alasan: pengguna memfilter berdasarkan nama, sehingga mengambil satu id saja akan menghasilkan data yang tidak lengkap. Indeks `authors(name)` sengaja **tidak** `UNIQUE`.
Konsekuensi: query harus menggabungkan beberapa author, termasuk kasus terburuk ketika salah satunya adalah akun besar. Lihat bagian Query Plan untuk bagaimana ini ditangani. Batasan: biaya bertambah sebanding dengan jumlah author yang bernama sama (per author dibaca paling banyak `limit+1` baris).
 
### 2. Author timpang (satu akun ±30%)
Filter author memakai indeks komposit `(author_id, created_at DESC, id DESC)` dengan `LIMIT`, sehingga biaya baca tetap konstan (±`limit` entri indeks) baik untuk akun besar maupun long-tail. Tidak ada `COUNT(*)` total dan tidak ada `OFFSET`.
 
### 3. Pagination: keyset (cursor)
`OFFSET` membaca lalu membuang N baris sehingga makin lambat di halaman dalam. Keyset memakai `(created_at, id) < (cursor)` dan waktunya konstan di halaman mana pun. `id` menjadi pembeda urutan saat `created_at` sama. Service mengambil `limit+1` baris untuk menentukan `has_more` tanpa menghitung total.
Konsekuensi: tidak ada total halaman dan tidak bisa melompat ke halaman tertentu. Jendela waktu (mis. 7 hari terakhir) tidak dipakai sebagai pembatas karena author long-tail bisa menghasilkan hasil kosong dan pencarian harus mencakup seluruh data.
 
### 4. Pencarian mixed language
Full-text search PostgreSQL dengan konfigurasi **`simple`**: tidak terikat satu bahasa, tidak membuang stopword, dan tidak melakukan stemming. Konfigurasi `english` akan merusak teks Indonesia. Kolom `search_vector` (title berbobot A, body berbobot B) adalah `GENERATED ALWAYS ... STORED` dengan indeks GIN.
Trade-off: tanpa stemming, "membaca" dan "baca" dianggap kata berbeda. Pencarian substring (mis. "di" di dalam "Budi") tidak didukung.
 
### 5. Artikel diedit
Karena `search_vector` adalah kolom generated, edit `title`/`body` otomatis memperbarui vektor dan indeks GIN tanpa kode tambahan. `created_at` tidak ada di `SET` sehingga tidak berubah. Test memverifikasi bahwa pencarian dengan kata baru menemukan artikel setelah diedit. [SESUAIKAN: tulis apakah endpoint `PATCH /articles/{id}` diimplementasikan atau hanya lapisan service/repository.]
 
### 6. Read-heavy dan burst
- Connection pool `database/sql` dibatasi (`SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`).
- Setiap request memakai `context.WithTimeout` (3 detik) yang diteruskan sampai query, sehingga query lambat tidak menumpuk.
- Cache: [ISI: belum diimplementasikan / dijelaskan di bagian Pekerjaan Lanjutan].
### 7. Tipe ID
`id` memakai UUID (menggantikan `text` di diagram soal). `articles.id` memakai UUID v7 yang dibuat di Go: berurutan menurut waktu sehingga sisipan indeks tidak tersebar seperti UUID v4. `created_at` diisi database (`DEFAULT NOW()`) dan dibaca lewat `RETURNING`, sehingga hanya ada satu sumber waktu.
 
### 8. Di luar scope
Autentikasi, RBAC, dan CRUD author lewat API sengaja tidak dibuat karena tidak diminta. Author dibuat lewat seeder dan test.
 
## Skema dan Indeks
 
```sql
CREATE TABLE authors (
    id   UUID PRIMARY KEY,
    name TEXT NOT NULL
);
CREATE INDEX idx_authors_name ON authors (name);          -- bukan UNIQUE
 
CREATE TABLE articles (
    id            UUID PRIMARY KEY,
    author_id     UUID NOT NULL REFERENCES authors(id),
    title         TEXT NOT NULL,
    body          TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(body,  '')), 'B')
    ) STORED
);
CREATE INDEX idx_articles_created        ON articles (created_at DESC, id DESC);
CREATE INDEX idx_articles_author_created ON articles (author_id, created_at DESC, id DESC);
CREATE INDEX idx_articles_search         ON articles USING GIN (search_vector);
```
 
[SESUAIKAN: kalau di migrasimu `created_at` masih `TIMESTAMP`, ubah ke `TIMESTAMPTZ` atau tulis apa adanya.]
 
| Indeks | Melayani |
|---|---|
| `idx_articles_created` | daftar terbaru tanpa filter |
| `idx_articles_author_created` | filter author, terurut terbaru |
| `idx_authors_name` | mencari id dari nama |
| `idx_articles_search` (GIN) | keyword di title dan body |
 
## Query Plan
 
**Data seed:** 1.000.000 artikel, ±20.000 author. Satu author ("Redaksi") memegang ±300.000 artikel (30%). Nama kembar: "Redaksi" dipakai 3 author (termasuk akun besar), "Budi Santoso" dipakai 3 author. Konten Indonesia, Inggris, dan campuran dalam satu artikel; `created_at` tersebar 2 tahun. Seed deterministik (`rand` seed 42).
 
**Mesin:** Intel Core i9-11900H, RAM 32 GB. PostgreSQL 15.18 berjalan di Docker Compose (`postgres:15`), diakses melalui `127.0.0.1:5434`.
 
**Konfigurasi PostgreSQL:** `shared_buffers = 128 MB`, `effective_cache_size = 4 GB`, `work_mem = 4 MB`, `max_connections = 100`.

**Ukuran tabel dan indeks:** hasil pengukuran pada database yang digunakan untuk query plan.

| Objek | Ukuran |
|---|---:|
| Tabel `articles` | 1.010 MB |
| `articles_pkey` | 30 MB |
| `idx_articles_created` | 39 MB |
| `idx_articles_author_created` | 56 MB |
| `idx_articles_search` | 34 MB |
 
Output mentah ada di `docs/query-plans/`: `output.txt` (query nama ganda versi awal, cold cache), dan `output_3.txt`/`output_4.txt` (versi LATERAL, warm cache). Skrip: `plans.sql`.
 
### Temuan utama: nama ganda yang memuat akun besar
Versi awal memakai `a.author_id IN (SELECT id FROM authors WHERE name = $1)`. Indeks komposit hanya terurut di dalam satu `author_id`, sehingga untuk beberapa id Postgres membaca semua artikel ketiga author (±300.000 baris), mengurutkan, lalu mengambil 11 teratas. `LIMIT` tidak membantu karena berlaku setelah sort.
 
Perbaikan: `CROSS JOIN LATERAL` yang mengambil `limit+1` terbaru **per author**, lalu menggabungkan dan mengurutkan hasilnya (maksimal `jumlah author × (limit+1)` baris). Hasil akhirnya identik karena `limit+1` terbaru global pasti ada di dalam gabungan `limit+1` terbaru per author. Join ke `authors` untuk mengambil nama dilakukan di luar, hanya pada baris akhir.
 
| Kasus | Sebelum | Sesudah |
|---|---|---|
| Author "Redaksi" (3 id, akun besar) | 672 ms, ±302.000 buffer | 0,18–0,22 ms, 84 buffer |
| "pemerintah" + "Redaksi" | 709 ms (617 ms run ulang) | 0,14–0,16 ms, 112 buffer |
 
### Ringkasan semua kasus (warm cache, `output_4.txt`)
 
| # | Kasus | Execution Time | Plan |
|---|---|---|---|
| 1 | Daftar tanpa filter | 0,41 ms | Index Scan `idx_articles_created`, tanpa Sort |
| 2 | Author besar "Redaksi" (LATERAL) | 0,18 ms | `rows=11 loops=3`, top-N sort 33 baris |
| 3 | Author long-tail ("Author 1234") | 0,11 ms | Index Scan `idx_articles_author_created` |
| 4a | Keyword langka "kuantum" | 1,5 ms | scan `idx_articles_created` + filter |
| 4b | Keyword umum "pemerintah" | 0,36 ms | scan `idx_articles_created` + filter |
| 5 | "pemerintah" + "Redaksi" (LATERAL) | 0,16 ms | LATERAL per author |
| 6 | "kuantum" + "Redaksi" (LATERAL) | 3,0 ms | LATERAL + filter per author |
| 7 | Keyword tidak ada ("xyzqwerty") | **8.631 ms** | scan seluruh `idx_articles_created` (1.000.000 baris disaring) |
 
Kasus 1–3 membuktikan biaya tetap kecil dan mirip untuk akun besar maupun long-tail. Run cold cache pertama (`output.txt`) menunjukkan `read=` lebih besar pada kasus yang sama.
 
Tulis plan mentah lengkap dari file di folder `docs/query-plans/` (bukan ringkasan) sebagai lampiran.
 
### Catatan skala
Plan diambil pada 1 juta baris, bukan 50 juta. Ekstrapolasi (bukan hasil ukur): kedalaman B-Tree hanya bertambah sekitar satu level dan `LIMIT` menjaga jumlah entri yang dibaca, sehingga kasus 1–3 diperkirakan tetap sebanding. Kasus keyword (4a, 6, 7) **tidak** boleh diekstrapolasi dengan cara yang sama, lihat bagian berikut.
 
## Testing
[SESUAIKAN dengan test yang benar-benar ada]
- Unit test service dengan mock repository: pembuatan author/artikel, validasi input, update artikel.
- Integration test repository (PostgreSQL asli): [ISI: urutan, pagination tanpa duplikat, nama kembar, search setelah edit, FK salah → `ErrAuthorNotFound`].
- Test cursor: encode lalu decode sama, string acak → error.
## Batasan dan Pekerjaan Lanjutan
 
1. **Keyword yang tidak ada atau sangat langka masih lambat** (kasus 7: 8,6 detik pada 1 juta baris). Planner memilih menelusuri `idx_articles_created` lalu menyaring keyword, sehingga GIN tidak terpakai. Rencana perbaikan: ambil kandidat dari GIN lebih dulu (mis. CTE `MATERIALIZED`/subquery yang memaksa penggunaan GIN) dengan batas jumlah kandidat, lalu urutkan. [ISI: status, sudah diperbaiki atau belum, beserta plan sesudahnya.]
2. **Kasus keyword + author** bergantung pada seberapa sering kata muncul di artikel author itu; filter dilakukan per author setelah indeks author dibaca.
3. **Cache bursty read:** rencana cache hasil halaman pertama dengan TTL pendek dan `singleflight` untuk mencegah cache stampede; invalidasi saat edit memakai TTL pendek. [ISI: belum/sudah diimplementasikan.]
4. **Read replica:** baca dari replica, tulis ke primary; konsekuensinya replication lag. Belum diimplementasikan.
5. **Partitioning** `articles` per `created_at` (bukan per `author_id`, karena akun besar akan menumpuk di satu partisi) bila tabel jauh melampaui 50 juta baris.
6. **Idempotency `POST /articles`:** belum ada. Opsi: header `Idempotency-Key`.
7. Nama yang sama dipakai ribuan author akan membuat query LATERAL membaca `limit+1` baris per author; di luar skenario soal.
8. Seed memakai UUID v7 yang dibuat saat seed berjalan, sedangkan `created_at` acak, jadi urutan ID tidak mengikuti `created_at` seperti di produksi.
## Penggunaan AI
 
Alat yang dipakai dan untuk apa:
- **ChatGPT (mode temporary):** eksplorasi awal dan sebagian kode. Sesi tidak tersimpan, sehingga tidak bisa dilampirkan.
- **Windsurf (AI editor):** bantuan penulisan kode dan test. [ISI: lampirkan riwayat jika masih ada.]
- **Claude:** penjelasan konsep (indeks B-Tree/GIN, keyset pagination, `context`, `database/sql`), review kode, kerangka seeder, rancangan query LATERAL, dan pembacaan hasil `EXPLAIN`. Link sesi: [ISI].
- File test dibuat dengan bantuan AI, lalu disesuaikan dan ditinjau terhadap perilaku yang diharapkan.
- Beberapa bagian kode di package repository dan package lain yang mendapat bantuan AI diberi comment line `Bantuan AI` untuk menunjukkan bagian yang dibantu.
Semua keputusan desain di dokumen ini sudah saya pahami dan dapat saya jelaskan. Hasil query plan berasal dari database yang saya jalankan sendiri.
 
### Kegagalan AI yang nyata

**prompt:**

Tolong buatkan test untuk bagian service article mengikuti bentuk dari service author, dengan isi service article adalah seperti ini 

```go
func (s *ArticleService) CreateArticle(ctx context.Context, req dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	authorID := req.AuthorID
	if authorID == uuid.Nil {
		return nil, models.ErrInvalidInput
	}
	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	if title == "" || body == "" {
		return nil, models.ErrInvalidInput
	}

	id, err := s.newID()
	if err != nil {
		return nil, errors.New("failed to generate article ID")
	}
	article := models.Articles{
		ID:       id,
		AuthorID: authorID,
		Title:    title,
		Body:     body,
	}

	err = s.repo.CreateArticle(ctx, &article)
	if err != nil {
		return nil, errors.New("failed to create article")
	}

	res := &dto.ArticleResponse{
		ID:          article.ID,
		ArticleBase: dto.ArticleBase{Title: article.Title, Body: article.Body},
		CreatedAt:   article.CreatedAt,
	}
	return res, nil
}

func (s *ArticleService) ListArticles(ctx context.Context, req dto.ListArticlesRequest) (*dto.ListArticlesResponse, error) {
	// Implementasi untuk memanggil repository dan mengembalikan hasilnya
	limit := req.Limit
	if limit <= 0 {
		limit = 10 // default limit
	}
	if limit > 100 {
		limit = 100
	}

	// Bantuan AI: mendekode cursor dari request sebelum menggunakannya pada query repository.
	var cur *repository.Cursor
	if req.Cursor != "" {
		c, err := decodeCursor(req.Cursor)
		if err != nil {
			return nil, models.ErrInvalidInput // 400
		}
		cur = c
	}

	rows, err := s.repo.ListArticles(ctx, repository.ListFilter{
		AuthorName: strings.TrimSpace(req.AuthorName),
		Query:      strings.TrimSpace(req.Query),
		Cursor:     cur,
		Limit:      limit,
	})
	if err != nil {
		return nil, err
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	item := make([]dto.ArticleWithAuthorResponse, 0, len(rows))
	for _, r := range rows {
		item = append(item, dto.ArticleWithAuthorResponse{
			ID: r.ID,
			ArticleBase: dto.ArticleBase{
				Title: r.Title,
				Body:  r.Body,
			},
			CreatedAt: r.CreatedAt,
			Author: dto.AuthorResponse{
				ID: r.AuthorID,
				AuthorBase: dto.AuthorBase{
					Name: r.AuthorName,
				},
			},
		})
	}

	resp := &dto.ListArticlesResponse{Items: item, HasMore: hasMore}

	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		resp.NextCursor = encodeCursor(repository.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return resp, nil
}

func (s *ArticleService) GetArticleByID(ctx context.Context, id uuid.UUID) (*dto.ArticleWithAuthorResponse, error) {
	if id == uuid.Nil {
		return nil, models.ErrInvalidInput
	}

	row, err := s.repo.GetArticleByID(ctx, id)
	if err != nil {
		return nil, err // ErrArticleNotFound diteruskan agar handler membalas 404
	}

	return &dto.ArticleWithAuthorResponse{
		ID:          row.ID,
		ArticleBase: dto.ArticleBase{Title: row.Title, Body: row.Body},
		CreatedAt:   row.CreatedAt,
		Author: dto.AuthorResponse{
			ID:         row.AuthorID,
			AuthorBase: dto.AuthorBase{Name: row.AuthorName},
		},
	}, nil
}

func (s *ArticleService) UpdateArticle(ctx context.Context, id uuid.UUID, req dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	if id == uuid.Nil {
		return nil, models.ErrInvalidInput
	}

	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	if title == "" || body == "" {
		return nil, models.ErrInvalidInput
	}

	article := &models.Articles{
		ID:    id,
		Title: title,
		Body:  body,
	}

	err := s.repo.UpdateArticleRequest(ctx, article)
	if err != nil {
		return nil, err
	}

	res := &dto.ArticleResponse{
		ID: article.ID,
		ArticleBase: dto.ArticleBase{
			Title: article.Title,
			Body:  article.Body,
		},
		CreatedAt: article.CreatedAt,
	}

	return res, nil

}
```

**Jawaban AI:**

```go
package testservice

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/repository"
	"article-service/internal/service"
)

type mockArticleRepository struct {
	createdArticle *models.Articles
	updatedArticle *models.Articles
	articles       []repository.ArticleRow
	article        *repository.ArticleRow
}

func (m *mockArticleRepository) CreateArticle(
	ctx context.Context,
	article *models.Articles,
) error {
	m.createdArticle = article
	return nil
}

func (m *mockArticleRepository) ListArticles(
	ctx context.Context,
	f repository.ListFilter,
) ([]repository.ArticleRow, error) {
	return m.articles, nil
}

func (m *mockArticleRepository) GetArticleByID(
	ctx context.Context,
	id uuid.UUID,
) (*repository.ArticleRow, error) {
	return m.article, nil
}

func (m *mockArticleRepository) UpdateArticleRequest(
	ctx context.Context,
	article *models.Articles,
) error {
	m.updatedArticle = article
	return nil
}

func TestCreateArticle(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	repo := &mockArticleRepository{}

	s := service.NewArticleServiceWithIDGen(
		repo,
		func() (uuid.UUID, error) {
			return articleID, nil
		},
	)

	req := dto.CreateArticleRequest{
		AuthorID: authorID,
		Title: "  Belajar Go  ",
		Body:  "  Belajar membuat REST API dengan Go  ",
	}

	got, err := s.CreateArticle(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Belajar membuat REST API dengan Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if repo.createdArticle == nil {
		t.Fatal("expected article to be saved")
	}

	if repo.createdArticle.AuthorID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, repo.createdArticle.AuthorID)
	}
}

func TestListArticles(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	now := time.Now()

	repo := &mockArticleRepository{
		articles: []repository.ArticleRow{
			{
				ID:         articleID,
				AuthorID:   authorID,
				AuthorName: "Budi",
				Title:      "Belajar Go",
				Body:       "Pengenalan bahasa Go",
				CreatedAt:  now,
			},
		},
	}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	req := dto.ListArticlesRequest{
		Limit: 10,
	}

	got, err := s.ListArticles(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(got.Items) != 1 {
		t.Fatalf("expected 1 article, got %d", len(got.Items))
	}

	item := got.Items[0]

	if item.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, item.ID)
	}

	if item.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", item.Title)
	}

	if item.Author.ID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, item.Author.ID)
	}

	if item.Author.Name != "Budi" {
		t.Errorf("expected author name 'Budi', got %q", item.Author.Name)
	}

	if got.HasMore {
		t.Error("expected HasMore to be false")
	}
}

func TestGetArticleByID(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	authorID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	now := time.Now()

	repo := &mockArticleRepository{
		article: &repository.ArticleRow{
			ID:         articleID,
			AuthorID:   authorID,
			AuthorName: "Budi",
			Title:      "Belajar Go",
			Body:       "Pengenalan bahasa Go",
			CreatedAt:  now,
		},
	}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	got, err := s.GetArticleByID(context.Background(), articleID)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Pengenalan bahasa Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if got.Author.ID != authorID {
		t.Errorf("expected author ID %v, got %v", authorID, got.Author.ID)
	}

	if got.Author.Name != "Budi" {
		t.Errorf("expected author name 'Budi', got %q", got.Author.Name)
	}
}

func TestUpdateArticle(t *testing.T) {
	articleID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	repo := &mockArticleRepository{}

	s := service.NewArticleServiceWithIDGen(repo, nil)

	req := dto.UpdateArticleRequest{
		Title: "  Belajar Go  ",
		Body:  "  Belajar membuat REST API dengan Go  ",
	}

	got, err := s.UpdateArticle(context.Background(), articleID, req)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != articleID {
		t.Errorf("expected article ID %v, got %v", articleID, got.ID)
	}

	if got.Title != "Belajar Go" {
		t.Errorf("expected title 'Belajar Go', got %q", got.Title)
	}

	if got.Body != "Belajar membuat REST API dengan Go" {
		t.Errorf("unexpected body: %q", got.Body)
	}

	if repo.updatedArticle == nil {
		t.Fatal("expected article to be updated")
	}

	if repo.updatedArticle.ID != articleID {
		t.Errorf("expected updated article ID %v, got %v", articleID, repo.updatedArticle.ID)
	}
}
```

**bukti:** E:\cari kerja\Kumparan\article-service\Bukti-Kesalahan-AI.png

**tindakan:**

memperbaiki bagian 

```go
        Title: "  Belajar Go  ",
		Body:  "  Belajar membuat REST API dengan Go  ",
```

menjadi

```go
ArticleBase: dto.ArticleBase{
			Title: "  Belajar Go  ",
			Body:  "  Belajar membuat REST API dengan Go  ",
		},
```


AI session link: https://claude.ai/share/f105a992-0fa1-4591-aa0d-0025882312a8
 
