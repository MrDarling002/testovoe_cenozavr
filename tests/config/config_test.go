package config_test

import (
	"strings"
	"testing"

	"kuper-parser/internal/config"
)

func liveBase() config.Config {
	return config.Config{
		Mode:              config.ModeLive,
		ProxyURL:          "http://user:pass@proxy:8080",
		BaseURL:           "https://api.kuper.ru",
		AuthPath:          "/auth/token",
		RetailChainSlug:   "chetverochka",
		MerchantStoreID:   "4896",
		ExpectedStoreAddr: "Москва",
		ClientID:          "id",
		ClientSecret:      "secret",
		PerCategoryLimit:  10,
		CategoryNames:     []string{"Молочная"},
	}
}

func TestValidate_DemoMinimal(t *testing.T) {
	cfg := config.Config{
		Mode:             config.ModeDemo,
		PerCategoryLimit: 5,
		CategoryIDs:      []string{"1001"},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestValidate_LiveOK(t *testing.T) {
	if err := liveBase().Validate(); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestValidate_ErrorCases(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		hint   string
	}{
		{"unknown mode", func(c *config.Config) { c.Mode = "browser" }, "mode"},
		{"per-category-limit", func(c *config.Config) { c.PerCategoryLimit = 0 }, "per-category-limit"},
		{"no categories", func(c *config.Config) { c.CategoryIDs = nil; c.CategoryNames = nil }, "category"},
		{"no proxy in live", func(c *config.Config) { c.ProxyURL = "" }, "прокси"},
		{"no base url in live", func(c *config.Config) { c.BaseURL = "" }, "base-url"},
		{"no chain in live", func(c *config.Config) { c.RetailChainSlug = "" }, "retail-chain"},
		{"no expected addr in live", func(c *config.Config) { c.ExpectedStoreAddr = "" }, "expected-store-address"},
		{"no client creds in live", func(c *config.Config) { c.ClientID = ""; c.ClientSecret = "" }, "client-id"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := liveBase()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if err == nil {
				t.Fatal("ожидалась ошибка")
			}
			if !strings.Contains(err.Error(), tc.hint) {
				t.Errorf("ошибка не содержит %q: %v", tc.hint, err)
			}
		})
	}
}

func TestSplitCSV(t *testing.T) {
	got := config.SplitCSV(" 1001 ,, 1002, ")
	if len(got) != 2 || got[0] != "1001" || got[1] != "1002" {
		t.Fatalf("split неверный: %+v", got)
	}
	if len(config.SplitCSV("")) != 0 {
		t.Errorf("пустая строка должна давать пустой результат")
	}
}
