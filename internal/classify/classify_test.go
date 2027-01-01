package classify

import "testing"

type testCase struct {
	name       string
	filename   string
	wantCat    Category
	wantReason string
}

func TestClassify(t *testing.T) {
	cases := []testCase{
		// Documents
		{name: "pdf", filename: "document.pdf", wantCat: Documents, wantReason: "document"},
		{name: "doc", filename: "doc.doc", wantCat: Documents, wantReason: "document"},
		{name: "docx", filename: "doc.docx", wantCat: Documents, wantReason: "document"},
		{name: "xls", filename: "data.xls", wantCat: Documents, wantReason: "document"},
		{name: "xlsx", filename: "data.xlsx", wantCat: Documents, wantReason: "document"},
		{name: "ppt", filename: "slide.ppt", wantCat: Documents, wantReason: "document"},
		{name: "pptx", filename: "slide.pptx", wantCat: Documents, wantReason: "document"},
		{name: "txt", filename: "readme.txt", wantCat: Documents, wantReason: "document"},
		{name: "rtf", filename: "format.rtf", wantCat: Documents, wantReason: "document"},
		{name: "odt", filename: "doc.odt", wantCat: Documents, wantReason: "document"},
		{name: "md", filename: "README.md", wantCat: Documents, wantReason: "document"},

		// Screenshot priority over Image
		{name: "screenshot", filename: "screenshot.png", wantCat: Screenshots, wantReason: "screenshot"},
		{name: "screen shot", filename: "screen shot.jpg", wantCat: Screenshots, wantReason: "screenshot"},
		{name: "Screenshots", filename: "Screen Shot PNG.png", wantCat: Screenshots, wantReason: "screenshot"},
		{name: "screen_shot", filename: "screen_shot.gif", wantCat: Screenshots, wantReason: "screenshot"},

		// Images (non-screenshot)
		{name: "jpg", filename: "photo.jpg", wantCat: Images, wantReason: "image"},
		{name: "jpeg", filename: "img.jpeg", wantCat: Images, wantReason: "image"},
		{name: "png", filename: "img.png", wantCat: Images, wantReason: "image"},
		{name: "gif", filename: "anim.gif", wantCat: Images, wantReason: "image"},
		{name: "bmp", filename: "bmp.bmp", wantCat: Images, wantReason: "image"},
		{name: "tiff", filename: "photo.tiff", wantCat: Images, wantReason: "image"},
		{name: "webp", filename: "photo.webp", wantCat: Images, wantReason: "image"},
		{name: "svg", filename: "icon.svg", wantCat: Images, wantReason: "image"},
		{name: "ico", filename: "favicon.ico", wantCat: Images, wantReason: "image"},

		// Videos
		{name: "mp4", filename: "video.mp4", wantCat: Videos, wantReason: "video"},
		{name: "mkv", filename: "video.mkv", wantCat: Videos, wantReason: "video"},
		{name: "mov", filename: "clip.mov", wantCat: Videos, wantReason: "video"},
		{name: "avi", filename: "film.avi", wantCat: Videos, wantReason: "video"},
		{name: "wmv", filename: "clip.wmv", wantCat: Videos, wantReason: "video"},
		{name: "flv", filename: "flash.flv", wantCat: Videos, wantReason: "video"},
		{name: "webm", filename: "webm.webm", wantCat: Videos, wantReason: "video"},

		// Audio
		{name: "mp3", filename: "song.mp3", wantCat: Audio, wantReason: "audio"},
		{name: "wav", filename: "audio.wav", wantCat: Audio, wantReason: "audio"},
		{name: "aac", filename: "aac.aac", wantCat: Audio, wantReason: "audio"},
		{name: "flac", filename: "lossless.flac", wantCat: Audio, wantReason: "audio"},
		{name: "ogg", filename: "ogg.ogg", wantCat: Audio, wantReason: "audio"},
		{name: "wma", filename: "wma.wma", wantCat: Audio, wantReason: "audio"},

		// Archives
		{name: "zip", filename: "data.zip", wantCat: Archives, wantReason: "archive"},
		{name: "rar", filename: "archive.rar", wantCat: Archives, wantReason: "archive"},
		{name: "7z", filename: "pack.7z", wantCat: Archives, wantReason: "archive"},
		{name: "tar", filename: "src.tar", wantCat: Archives, wantReason: "archive"},
		{name: "gz", filename: "log.gz", wantCat: Archives, wantReason: "archive"},
		{name: "bz2", filename: "src.bz2", wantCat: Archives, wantReason: "archive"},
		{name: "xz", filename: "src.xz", wantCat: Archives, wantReason: "archive"},

		// Installers (sh takes priority over code)
		{name: "exe", filename: "setup.exe", wantCat: Installers, wantReason: "installer"},
		{name: "msi", filename: "install.msi", wantCat: Installers, wantReason: "installer"},
		{name: "dmg", filename: "app.dmg", wantCat: Installers, wantReason: "installer"},
		{name: "pkg", filename: "pkg.pkg", wantCat: Installers, wantReason: "installer"},
		{name: "deb", filename: "deb.deb", wantCat: Installers, wantReason: "installer"},
		{name: "rpm", filename: "rpm.rpm", wantCat: Installers, wantReason: "installer"},
		{name: "app", filename: "app.app", wantCat: Installers, wantReason: "installer"},
		{name: "bat", filename: "run.bat", wantCat: Installers, wantReason: "installer"},
		{name: "cmd", filename: "run.cmd", wantCat: Installers, wantReason: "installer"},
		{name: "sh", filename: "script.sh", wantCat: Installers, wantReason: "installer"},

		// Code (note: .sh is excluded; it's caught as installer above)
		{name: "go", filename: "main.go", wantCat: Code, wantReason: "code"},
		{name: "py", filename: "script.py", wantCat: Code, wantReason: "code"},
		{name: "js", filename: "app.js", wantCat: Code, wantReason: "code"},
		{name: "ts", filename: "app.ts", wantCat: Code, wantReason: "code"},
		{name: "java", filename: "Main.java", wantCat: Code, wantReason: "code"},
		{name: "c", filename: "file.c", wantCat: Code, wantReason: "code"},
		{name: "cpp", filename: "file.cpp", wantCat: Code, wantReason: "code"},
		{name: "cs", filename: "program.cs", wantCat: Code, wantReason: "code"},
		{name: "rb", filename: "script.rb", wantCat: Code, wantReason: "code"},
		{name: "php", filename: "page.php", wantCat: Code, wantReason: "code"},
		{name: "html", filename: "page.html", wantCat: Code, wantReason: "code"},
		{name: "css", filename: "style.css", wantCat: Code, wantReason: "code"},
		{name: "json", filename: "data.json", wantCat: Code, wantReason: "code"},
		{name: "xml", filename: "data.xml", wantCat: Code, wantReason: "code"},
		{name: "yaml", filename: "config.yaml", wantCat: Code, wantReason: "code"},
		{name: "yml", filename: "config.yml", wantCat: Code, wantReason: "code"},

		// eBooks
		{name: "epub", filename: "book.epub", wantCat: eBooks, wantReason: "ebook"},
		{name: "mobi", filename: "book.mobi", wantCat: eBooks, wantReason: "ebook"},
		{name: "azw", filename: "book.azw", wantCat: eBooks, wantReason: "ebook"},
		{name: "azw3", filename: "book.azw3", wantCat: eBooks, wantReason: "ebook"},

		// Unknown/Review - no extension
		{name: "no ext", filename: "README", wantCat: Review, wantReason: "unknown type"},
		{name: "dotfile", filename: ".gitignore", wantCat: Review, wantReason: "unknown type"}, // hidden file with no real extension
		{name: "dot", filename: "file.", wantCat: Review, wantReason: "unknown type"},          // empty extension after dot

		// Unknown/Review - unknown extension
		{name: "unknown ext", filename: "file.xyz", wantCat: Review, wantReason: "unknown type"},

		// Case insensitivity
		{name: "PDF uppercase", filename: "DOCUMENT.PDF", wantCat: Documents, wantReason: "document"},
		{name: "JPG uppercase", filename: "IMG.JPG", wantCat: Images, wantReason: "image"},
		{name: "PNG uppercase", filename: "IMG.PNG", wantCat: Images, wantReason: "image"},
		{name: "EXE uppercase", filename: "SETUP.EXE", wantCat: Installers, wantReason: "installer"},
		{name: "mixed case", filename: "My.Doc.Xlsx", wantCat: Documents, wantReason: "document"},

		// Screenshot with mixed case
		{name: "Screenshot mixed case", filename: "SCREENSHOT.png", wantCat: Screenshots, wantReason: "screenshot"},
		{name: "Screen Shot mixed case", filename: "SCREEN SHOT.jpg", wantCat: Screenshots, wantReason: "screenshot"},

		// .app as installer
		{name: "app bundle", filename: "Application.app", wantCat: Installers, wantReason: "installer"},

		// .pdf is Document, not eBook
		{name: "pdf not ebook", filename: "book.pdf", wantCat: Documents, wantReason: "document"},
		{name: "epub is ebook", filename: "book.epub", wantCat: eBooks, wantReason: "ebook"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotCat, gotReason := Classify(c.filename)
			if gotCat != c.wantCat {
				t.Errorf("Classify(%q) = %v, %v; want %v, %v", c.filename, gotCat, gotReason, c.wantCat, c.wantReason)
			}
			if gotReason != c.wantReason {
				t.Errorf("Classify(%q).reason = %q; want %q", c.filename, gotReason, c.wantReason)
			}
		})
	}
}
