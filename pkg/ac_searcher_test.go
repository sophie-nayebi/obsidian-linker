package pkg

import "testing"

func BenchmarkACOnly12(b *testing.B) {
	patterns := []string{
		"subject", "name", "title", "description", "content", "summary", "notes", "reference", "attachment", "image",
		"document", "file", "folder", "directory", "project", "task", "issue", "comment", "link", "file-",
	}
	ac := NewAhoCorasick(patterns)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text := "This is a subject with name and title and description and content and summary and notes and reference and attachment and image and document and file and folder and directory and project and task and issue and comment and link and file-1234567890"
		_ = ac.Search(text)
	}
}
