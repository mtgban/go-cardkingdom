package cardkingdom_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/mtgban/go-cardkingdom"
)

func ExampleSinglesPricelist() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	singles, err := cardkingdom.SinglesPricelist(ctx, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("found %d products\n", len(singles))
}

func ExampleSealedPricelist() {
	client := &http.Client{Timeout: 10 * time.Second}
	sealed, err := cardkingdom.SealedPricelist(context.Background(), client)
	if err != nil {
		panic(err)
	}
	fmt.Printf("found %d sealed products\n", len(sealed))
}

func ExampleLoadPricelistFile() {
	// A local snapshot of the sealed feed; a URL works the same way.
	dir, err := os.MkdirTemp("", "cardkingdom-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	snapshot := filepath.Join(dir, "sealed.json")
	err = os.WriteFile(snapshot, []byte(`{
		"meta": {"created_at": "2026-10-01 04:05:00", "base_url": "https://www.cardkingdom.com/"},
		"data": [{
			"id": 1132,
			"url": "mtg-sealed/mercadian-masques-booster-box",
			"name": "Mercadian Masques Booster Box",
			"edition": "Mercadian Masques",
			"ships_internationally": true,
			"price_retail": "2699.99",
			"qty_retail": 1,
			"price_buy": "1755.00",
			"qty_buying": 1
		}]
	}`), 0o600)
	if err != nil {
		panic(err)
	}

	file, err := cardkingdom.LoadPricelistFile(context.Background(), nil, snapshot)
	if err != nil {
		panic(err)
	}
	created, err := file.Meta.CreatedAtTime()
	if err != nil {
		panic(err)
	}
	fmt.Println(created.Format(time.RFC3339))
	for _, p := range file.Data {
		fmt.Printf("%s: $%.2f retail, $%.2f buylist\n", p.Name, p.PriceRetail, p.PriceBuy)
		fmt.Println(file.Meta.BaseURL + p.URL)
	}
	// Output:
	// 2026-10-01T04:05:00Z
	// Mercadian Masques Booster Box: $2699.99 retail, $1755.00 buylist
	// https://www.cardkingdom.com/mtg-sealed/mercadian-masques-booster-box
}
