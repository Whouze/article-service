package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var idWords = []string{"pemerintah", "ekonomi", "pendidikan", "kesehatan", "teknologi", "olahraga",
	"pemilu", "harga", "masyarakat", "kota", "desa", "sekolah", "banjir", "energi", "digital",
	"transportasi", "budaya", "kebijakan", "investasi", "lingkungan", "yang", "dan", "di", "untuk", "dengan"}
var enWords = []string{"government", "economy", "education", "health", "technology", "sports",
	"election", "price", "community", "city", "village", "school", "flood", "energy", "digital",
	"transport", "culture", "policy", "investment", "climate", "the", "and", "of", "for", "with"}

// kata langka: muncul jarang, untuk kasus keyword selektif
var rareWords = []string{"kuantum", "stalaktit", "gamelan", "blockchain", "tsunami", "geotermal", "satelit", "mangrove"}

func sentence(r *rand.Rand, n int, mode int) string {
	words := make([]string, n)
	for i := range words {
		switch {
		case r.Intn(500) == 0: // ~0,2% kata langka
			words[i] = rareWords[r.Intn(len(rareWords))]
		case mode == 0:
			words[i] = idWords[r.Intn(len(idWords))]
		case mode == 1:
			words[i] = enWords[r.Intn(len(enWords))]
		default: // campuran dalam satu artikel
			if r.Intn(2) == 0 {
				words[i] = idWords[r.Intn(len(idWords))]
			} else {
				words[i] = enWords[r.Intn(len(enWords))]
			}
		}
	}
	return strings.Join(words, " ")
}

func main() {
	total := flag.Int("n", 1_000_000, "jumlah artikel")
	longTail := flag.Int("authors", 20_000, "jumlah author long-tail")
	dropIdx := flag.Bool("drop-indexes", true, "drop indeks sekunder sebelum seed, buat ulang sesudahnya")
	flag.Parse()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	r := rand.New(rand.NewSource(42)) // seed tetap, hasil bisa diulang
	start := time.Now()

	if _, err := conn.Exec(ctx, `TRUNCATE articles, authors CASCADE`); err != nil {
		log.Fatal(err)
	}
	if *dropIdx {
		for _, s := range []string{
			`DROP INDEX IF EXISTS idx_articles_created`,
			`DROP INDEX IF EXISTS idx_articles_author_created`,
			`DROP INDEX IF EXISTS idx_articles_search`,
		} {
			if _, err := conn.Exec(ctx, s); err != nil {
				log.Fatal(err)
			}
		}
	}

	// ---- authors ----
	bigID := uuid.New()
	authorRows := [][]any{{bigID.String(), "Redaksi"}} // akun besar, namanya kembar
	tailIDs := make([]string, 0, *longTail)
	for i := 0; i < *longTail; i++ {
		id := uuid.New().String()
		name := fmt.Sprintf("Author %d", i)
		switch i {
		case 0, 1:
			name = "Redaksi"
		case 2, 3, 4:
			name = "Budi Santoso"
		}
		authorRows = append(authorRows, []any{id, name})
		tailIDs = append(tailIDs, id)
	}
	if _, err := conn.CopyFrom(ctx, pgx.Identifier{"authors"},
		[]string{"id", "name"}, pgx.CopyFromRows(authorRows)); err != nil {
		log.Fatal(err)
	}

	// ---- articles (per batch agar memori kecil) ----
	const batch = 50_000
	bigCount := *total * 30 / 100
	now := time.Now()
	twoYears := int64(2 * 365 * 24 * 3600)

	for done := 0; done < *total; done += batch {
		n := batch
		if done+n > *total {
			n = *total - done
		}
		rows := make([][]any, 0, n)
		for i := 0; i < n; i++ {
			idx := done + i
			authorID := bigID.String()
			if idx >= bigCount {
				authorID = tailIDs[r.Intn(len(tailIDs))]
			}
			id, _ := uuid.NewV7()
			mode := r.Intn(3)
			title := sentence(r, 4+r.Intn(5), mode)
			body := sentence(r, 30+r.Intn(50), mode)
			createdAt := now.Add(-time.Duration(r.Int63n(twoYears)) * time.Second)
			rows = append(rows, []any{id.String(), authorID, title, body, createdAt})
		}
		// search_vec tidak disebut: kolom generated diisi database
		if _, err := conn.CopyFrom(ctx, pgx.Identifier{"articles"},
			[]string{"id", "author_id", "title", "body", "created_at"},
			pgx.CopyFromRows(rows)); err != nil {
			log.Fatal(err)
		}
		log.Printf("articles: %d/%d", done+n, *total)
	}

	// ---- indeks dibuat setelah data masuk, lalu ANALYZE ----
	if *dropIdx {
		for _, s := range []string{
			`CREATE INDEX idx_articles_created ON articles (created_at DESC, id DESC)`,
			`CREATE INDEX idx_articles_author_created ON articles (author_id, created_at DESC, id DESC)`,
			`CREATE INDEX idx_articles_search ON articles USING GIN (search_vector)`,
		} {
			log.Println(s)
			if _, err := conn.Exec(ctx, s); err != nil {
				log.Fatal(err)
			}
		}
	}
	if _, err := conn.Exec(ctx, `ANALYZE articles; ANALYZE authors`); err != nil {
		log.Fatal(err)
	}
	log.Printf("selesai dalam %s", time.Since(start))
}
