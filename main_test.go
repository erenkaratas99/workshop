package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestMainOutput(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe oluşturulamadı: %v", err)
	}
	os.Stdout = w

	main()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("çıktı okunamadı: %v", err)
	}

	got := buf.String()
	want := "micheal jordan ahmet\n"
	if got != want {
		t.Errorf("çıktı yanlış: got %q, want %q", got, want)
	}
}
