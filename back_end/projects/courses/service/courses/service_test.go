package courses

import "testing"

func TestListDetailMark(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)
	page, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) < 2 {
		t.Fatalf("courses=%d", len(page.Items))
	}
	id := page.Items[0].ID
	d, err := svc.Detail(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Lessons) == 0 {
		t.Fatal("no lessons")
	}
	lid := d.Lessons[0].ID
	if err = svc.MarkLesson(id, lid, true); err != nil {
		t.Fatal(err)
	}
	d, err = svc.Detail(id)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Lessons[0].Done || d.DoneCount != 1 {
		t.Fatalf("progress not saved: %+v", d)
	}
	if err = svc.SetPro(true); err != nil {
		t.Fatal(err)
	}
}
