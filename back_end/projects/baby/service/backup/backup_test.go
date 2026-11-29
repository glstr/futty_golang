package backup

import "testing"

func TestFlipByteFailsHash(t *testing.T) {
	files := map[string][]byte{
		"data.json":    []byte(`{"schema_version":1}`),
		"images/1.jpg": []byte("not-a-real-jpeg-but-bytes"),
	}
	var man manifestDoc
	for name, body := range files {
		man.Files = append(man.Files, manifestFile{Path: name, SHA: shaOf(body), Size: int64(len(body))})
	}
	files["images/1.jpg"][0] ^= 0xff
	if err := verifyFiles(files, man); err == nil {
		t.Fatal("changed byte must fail")
	}
}

func TestImportDecision(t *testing.T) {
	if importDecision(false, 0, 20) != "add" {
		t.Fatal("add")
	}
	if importDecision(true, 20, 20) != "skip" {
		t.Fatal("skip")
	}
	if importDecision(true, 9, 20) != "conflict" {
		t.Fatal("conflict")
	}
}
