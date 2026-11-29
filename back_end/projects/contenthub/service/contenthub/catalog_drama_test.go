package contenthub

import "testing"

func TestShortDramaFreeHook(t *testing.T) {
	item, err := GetCatalogService().Detail("video", "v_night_shift")
	if err != nil {
		t.Fatal(err)
	}
	if item.FreeCount != 3 {
		t.Fatalf("free_count=%d", item.FreeCount)
	}
	if len(item.Episodes) < 4 {
		t.Fatalf("episodes=%d", len(item.Episodes))
	}
	for i := 0; i < 3; i++ {
		if item.Episodes[i].Access != "free" {
			t.Fatalf("ep %d access=%s", i+1, item.Episodes[i].Access)
		}
	}
	ep4 := item.Episodes[3]
	if ep4.Access != "coin" || ep4.CoinPrice != 10 {
		t.Fatalf("ep4 access=%s price=%d", ep4.Access, ep4.CoinPrice)
	}

	short, err := GetCatalogService().Detail("video", "v_office_crush")
	if err != nil {
		t.Fatal(err)
	}
	for i, ep := range short.Episodes {
		if ep.Access != "free" {
			t.Fatalf("2-ep drama ep %d access=%s", i+1, ep.Access)
		}
	}

	novel, err := GetCatalogService().Detail("novel", "n_starlight_trail")
	if err != nil {
		t.Fatal(err)
	}
	if novel.Chapters[2].Access != "vip" {
		t.Fatalf("novel vip chapter changed: %s", novel.Chapters[2].Access)
	}
}
