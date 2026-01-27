package banner

import (
	"os"
	"reflect"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	
	content := "A1\nA2\nA3\nA4\nA5\nA6\nA7\nA8\nA9\nB1\nB2\nB3\nB4\nB5\nB6\nB7\nB8\nB9\n"
	tmpFile := "test_banner.txt"
	os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile) 

	
	letters := LoadBanner(tmpFile)

	
	want := [][]string{
		{"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9"},
		{"B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8", "B9"},
	}

	
	if !reflect.DeepEqual(letters, want) {
		t.Errorf("got %v, want %v", letters, want)
	}
}
