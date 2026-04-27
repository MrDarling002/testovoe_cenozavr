package config

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	ModeLive = "live"
	ModeDemo = "demo"
)

type Config struct {
	Mode string

	ProxyURL string

	BaseURL            string
	AuthPath           string
	StoresPathTemplate string
	CategoriesURLTmpl  string
	ProductsURLTmpl    string
	ProductURLTmpl     string
	RetailChainSlug    string
	MerchantStoreID    string
	ExpectedStoreAddr  string
	ClientID           string
	ClientSecret       string
	PerCategoryLimit   int
	CategoryIDs        []string
	CategoryNames      []string
	OutputDir          string
	OutputCSV          string
	OutputJSON         string
	DemoCategoriesPath string
	DemoProductsPath   string
}

func FromFlags() (Config, error) {
	mode := flag.String("mode", ModeDemo, "Режим: demo | live")
	proxyURL := flag.String("proxy-url", "", "Прокси URL (обязательно для live), например http://user:pass@host:port")

	baseURL := flag.String("base-url", "https://api.kuper.ru", "Базовый URL API")
	authPath := flag.String("auth-path", "/api/v1/auth/token", "Путь для получения OAuth токена")
	storesPathTemplate := flag.String("stores-path-template", "/api/v1/retail-chains/{retail_chain_slug}/stores/{merchant_store_id}", "Шаблон пути магазина для проверки адреса")
	categoriesURLTemplate := flag.String("categories-url-template", "{base_url}/api/v1/content/categories?merchant_store_id={merchant_store_id}", "URL-шаблон категорий")
	productsURLTemplate := flag.String("products-url-template", "{base_url}/api/v1/content/products?merchant_store_id={merchant_store_id}&category_id={category_id}&limit={limit}", "URL-шаблон товаров")
	productURLTemplate := flag.String("product-url-template", "https://kuper.ru/product/{id}", "Шаблон ссылки на карточку товара")

	retailChainSlug := flag.String("retail-chain-slug", "", "Slug торговой сети")
	merchantStoreID := flag.String("merchant-store-id", "", "ID конкретной торговой точки (магазина)")
	expectedStoreAddr := flag.String("expected-store-address", "", "Ожидаемый адрес магазина (часть строки)")

	clientID := flag.String("client-id", "", "OAuth client_id для merchant API")
	clientSecret := flag.String("client-secret", "", "OAuth client_secret для merchant API")

	categoryIDs := flag.String("category-ids", "", "Список ID категорий через запятую")
	categoryNames := flag.String("category-names", "", "Список названий категорий через запятую")
	perCategoryLimit := flag.Int("per-category-limit", 20, "Лимит товаров на категорию")

	outputDir := flag.String("output-dir", "output", "Папка для выгрузки")
	outputCSV := flag.String("output-csv", "", "Путь CSV (по умолчанию output/products.csv)")
	outputJSON := flag.String("output-json", "", "Путь JSON (по умолчанию output/products.json)")

	demoCategoriesPath := flag.String("demo-categories", "testdata/categories_demo.json", "Путь к demo категориям")
	demoProductsPath := flag.String("demo-products", "testdata/products_demo.json", "Путь к demo товарам")

	flag.Parse()

	cfg := Config{
		Mode:               strings.ToLower(strings.TrimSpace(*mode)),
		ProxyURL:           strings.TrimSpace(*proxyURL),
		BaseURL:            strings.TrimRight(strings.TrimSpace(*baseURL), "/"),
		AuthPath:           strings.TrimSpace(*authPath),
		StoresPathTemplate: strings.TrimSpace(*storesPathTemplate),
		CategoriesURLTmpl:  strings.TrimSpace(*categoriesURLTemplate),
		ProductsURLTmpl:    strings.TrimSpace(*productsURLTemplate),
		ProductURLTmpl:     strings.TrimSpace(*productURLTemplate),
		RetailChainSlug:    strings.TrimSpace(*retailChainSlug),
		MerchantStoreID:    strings.TrimSpace(*merchantStoreID),
		ExpectedStoreAddr:  strings.TrimSpace(*expectedStoreAddr),
		ClientID:           strings.TrimSpace(*clientID),
		ClientSecret:       strings.TrimSpace(*clientSecret),
		PerCategoryLimit:   *perCategoryLimit,
		CategoryIDs:        SplitCSV(*categoryIDs),
		CategoryNames:      SplitCSV(*categoryNames),
		OutputDir:          strings.TrimSpace(*outputDir),
		DemoCategoriesPath: filepath.Clean(*demoCategoriesPath),
		DemoProductsPath:   filepath.Clean(*demoProductsPath),
	}

	if cfg.OutputDir == "" {
		cfg.OutputDir = "output"
	}
	if strings.TrimSpace(*outputCSV) == "" {
		cfg.OutputCSV = filepath.Join(cfg.OutputDir, "products.csv")
	} else {
		cfg.OutputCSV = filepath.Clean(*outputCSV)
	}
	if strings.TrimSpace(*outputJSON) == "" {
		cfg.OutputJSON = filepath.Join(cfg.OutputDir, "products.json")
	} else {
		cfg.OutputJSON = filepath.Clean(*outputJSON)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.Mode != ModeLive && c.Mode != ModeDemo {
		return fmt.Errorf("параметр -mode должен быть '%s' или '%s'", ModeDemo, ModeLive)
	}
	if c.PerCategoryLimit <= 0 {
		return errors.New("параметр -per-category-limit должен быть > 0")
	}
	if len(c.CategoryIDs) == 0 && len(c.CategoryNames) == 0 {
		return errors.New("нужно передать хотя бы один из параметров: -category-ids или -category-names")
	}

	if c.Mode == ModeLive {
		if c.ProxyURL == "" {
			return errors.New("для live-режима прокси обязателен: укажите -proxy-url")
		}
		if c.BaseURL == "" || c.AuthPath == "" {
			return errors.New("для live-режима обязательны -base-url и -auth-path")
		}
		if c.RetailChainSlug == "" || c.MerchantStoreID == "" {
			return errors.New("для live-режима обязательны -retail-chain-slug и -merchant-store-id")
		}
		if c.ExpectedStoreAddr == "" {
			return errors.New("для live-режима обязателен -expected-store-address")
		}
		if c.ClientID == "" || c.ClientSecret == "" {
			return errors.New("для live-режима обязательны -client-id и -client-secret")
		}
	}

	return nil
}

func SplitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
