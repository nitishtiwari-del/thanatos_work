// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package static

import (
	"path/filepath"
	"strings"
)

// mimeTypes maps file extensions to the media types the original server
// guesses for them.
var mimeTypes = map[string]string{
	"3gp":      "video/3gpp",
	"7z":       "application/x-7z-compressed",
	"aac":      "audio/aac",
	"apk":      "application/vnd.android.package-archive",
	"atom":     "application/atom+xml",
	"avi":      "video/x-msvideo",
	"avif":     "image/avif",
	"bmp":      "image/bmp",
	"bz":       "application/x-bzip",
	"bz2":      "application/x-bzip2",
	"c":        "text/plain",
	"class":    "application/x-java-applet",
	"conf":     "text/plain",
	"cpp":      "text/plain",
	"css":      "text/css",
	"csv":      "text/csv",
	"deb":      "application/vnd.debian.binary-package",
	"doc":      "application/msword",
	"docx":     "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"eot":      "application/vnd.ms-fontobject",
	"epub":     "application/epub+zip",
	"flac":     "audio/flac",
	"flv":      "video/x-flv",
	"gif":      "image/gif",
	"gz":       "application/gzip",
	"h":        "text/plain",
	"htm":      "text/html",
	"html":     "text/html",
	"ico":      "image/x-icon",
	"ics":      "text/calendar",
	"ini":      "text/plain",
	"jar":      "application/java-archive",
	"jpeg":     "image/jpeg",
	"jpg":      "image/jpeg",
	"js":       "text/javascript",
	"json":     "application/json",
	"jsonld":   "application/ld+json",
	"log":      "text/plain",
	"lua":      "text/x-lua",
	"m3u8":     "application/vnd.apple.mpegurl",
	"m4a":      "audio/m4a",
	"map":      "text/plain",
	"markdown": "text/markdown",
	"md":       "text/markdown",
	"mid":      "audio/midi",
	"midi":     "audio/midi",
	"mjs":      "text/javascript",
	"mkv":      "video/x-matroska",
	"mov":      "video/quicktime",
	"mp3":      "audio/mpeg",
	"mp4":      "video/mp4",
	"mpeg":     "video/mpeg",
	"mpg":      "video/mpeg",
	"odp":      "application/vnd.oasis.opendocument.presentation",
	"ods":      "application/vnd.oasis.opendocument.spreadsheet",
	"odt":      "application/vnd.oasis.opendocument.text",
	"oga":      "audio/ogg",
	"ogg":      "audio/ogg",
	"ogv":      "video/ogg",
	"otf":      "application/font-sfnt",
	"pdf":      "application/pdf",
	"php":      "application/x-httpd-php",
	"pl":       "application/x-perl",
	"png":      "image/png",
	"ppt":      "application/vnd.ms-powerpoint",
	"pptx":     "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"ps":       "application/postscript",
	"py":       "text/plain",
	"rar":      "application/x-rar-compressed",
	"rs":       "text/x-rust",
	"rtf":      "application/rtf",
	"sh":       "application/x-sh",
	"sql":      "application/x-sql",
	"svg":      "image/svg+xml",
	"swf":      "application/x-shockwave-flash",
	"tar":      "application/x-tar",
	"tif":      "image/tiff",
	"tiff":     "image/tiff",
	"toml":     "text/x-toml",
	"ts":       "video/mp2t",
	"tsv":      "text/tab-separated-values",
	"ttf":      "font/ttf",
	"txt":      "text/plain",
	"wasm":     "application/wasm",
	"wav":      "audio/wav",
	"weba":     "audio/webm",
	"webm":     "video/webm",
	"webp":     "image/webp",
	"woff":     "application/font-woff",
	"woff2":    "font/woff2",
	"xhtml":    "application/xhtml+xml",
	"xls":      "application/vnd.ms-excel",
	"xlsx":     "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"xml":      "text/xml",
	"xz":       "application/x-xz",
	"yaml":     "text/x-yaml",
	"yml":      "text/x-yaml",
	"zip":      "application/zip",
}

// utf8Equivalents are the media types that get an explicit utf-8 charset,
// mirroring the original's preference for UTF-8 text.
var utf8Equivalents = map[string]string{
	"application/javascript":    "application/javascript; charset=utf-8",
	"text/html":                 "text/html; charset=utf-8",
	"text/css":                  "text/css; charset=utf-8",
	"text/plain":                "text/plain; charset=utf-8",
	"text/csv":                  "text/csv; charset=utf-8",
	"text/tab-separated-values": "text/tab-separated-values; charset=utf-8",
}

// contentType guesses the media type of a file from its name.
func contentType(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ct, ok := mimeTypes[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

// preferUTF8 adds a utf-8 charset to the text types that have one.
func preferUTF8(contentType string) string {
	if ct, ok := utf8Equivalents[contentType]; ok {
		return ct
	}
	return contentType
}

// dispositionType picks inline or attachment the way the original does.
func dispositionType(contentType string) string {
	typ, sub, _ := strings.Cut(contentType, "/")
	switch typ {
	case "image", "text", "audio", "video":
		return "inline"
	case "application":
		switch sub {
		case "javascript", "json", "wasm":
			return "inline"
		}
	}
	return "attachment"
}
