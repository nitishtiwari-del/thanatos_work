// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package files

import "strings"

// mimeByExt maps a lowercased file extension to its content type, mirroring the
// table the mime_guess crate builds for actix-files. Only the last extension of
// a name is considered, and the lookup is case-insensitive.
var mimeByExt = map[string]string{
	"7z":          "application/x-7z-compressed",
	"aac":         "audio/aac",
	"ai":          "application/postscript",
	"apk":         "application/vnd.android.package-archive",
	"atom":        "application/atom+xml",
	"avi":         "video/x-msvideo",
	"avif":        "image/avif",
	"bin":         "application/octet-stream",
	"bmp":         "image/bmp",
	"bz2":         "application/x-bzip2",
	"cer":         "application/x-x509-ca-cert",
	"class":       "application/x-java-applet",
	"conf":        "text/plain; charset=utf-8",
	"crt":         "application/x-x509-ca-cert",
	"css":         "text/css; charset=utf-8",
	"csv":         "text/csv; charset=utf-8",
	"der":         "application/x-x509-ca-cert",
	"djv":         "image/vnd.djvu",
	"djvu":        "image/vnd.djvu",
	"dll":         "application/x-msdownload",
	"doc":         "application/msword",
	"docx":        "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"eot":         "application/vnd.ms-fontobject",
	"eps":         "application/postscript",
	"epub":        "application/epub+zip",
	"flac":        "audio/flac",
	"geojson":     "application/geo+json",
	"gif":         "image/gif",
	"gz":          "application/gzip",
	"heic":        "image/heic",
	"heif":        "image/heif",
	"htm":         "text/html; charset=utf-8",
	"html":        "text/html; charset=utf-8",
	"ico":         "image/x-icon",
	"img":         "application/octet-stream",
	"ini":         "text/plain; charset=utf-8",
	"jpe":         "image/jpeg",
	"jpeg":        "image/jpeg",
	"jfif":        "image/jpeg",
	"jpg":         "image/jpeg",
	"js":          "text/javascript",
	"json":        "application/json",
	"jsonld":      "application/ld+json",
	"jp2":         "image/jp2",
	"lua":         "text/x-lua",
	"m4a":         "audio/m4a",
	"m4v":         "video/x-m4v",
	"manifest":    "application/x-ms-manifest",
	"map":         "text/plain; charset=utf-8",
	"markdown":    "text/markdown",
	"md":          "text/markdown",
	"mjs":         "application/javascript; charset=utf-8",
	"mobi":        "application/x-mobipocket-ebook",
	"mov":         "video/quicktime",
	"mp3":         "audio/mpeg",
	"mp4":         "video/mp4",
	"msi":         "application/octet-stream",
	"nfo":         "text/x-nfo",
	"oga":         "audio/ogg",
	"ogg":         "audio/ogg",
	"opus":        "audio/ogg",
	"otf":         "application/font-sfnt",
	"pdf":         "application/pdf",
	"pem":         "application/x-x509-ca-cert",
	"php":         "application/x-httpd-php",
	"pl":          "application/x-perl",
	"png":         "image/png",
	"ppt":         "application/vnd.ms-powerpoint",
	"pptx":        "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"ps":          "application/postscript",
	"pub":         "application/x-mspublisher",
	"py":          "text/plain; charset=utf-8",
	"qt":          "video/quicktime",
	"rar":         "application/x-rar-compressed",
	"rpm":         "audio/x-pn-realaudio-plugin",
	"rss":         "application/rss+xml",
	"rtf":         "application/rtf",
	"sh":          "application/x-sh",
	"sitemap":     "application/xml",
	"sql":         "application/x-sql",
	"srt":         "application/x-subrip",
	"svg":         "image/svg+xml",
	"svgz":        "image/svg+xml",
	"swf":         "application/x-shockwave-flash",
	"tar":         "application/x-tar",
	"tex":         "application/x-tex",
	"tgz":         "application/x-compressed",
	"tif":         "image/tiff",
	"tiff":        "image/tiff",
	"toml":        "text/x-toml",
	"tsv":         "text/tab-separated-values; charset=utf-8",
	"ttf":         "font/ttf",
	"txt":         "text/plain; charset=utf-8",
	"vtt":         "text/vtt",
	"wasm":        "application/wasm",
	"wav":         "audio/wav",
	"webm":        "video/webm",
	"webmanifest": "application/manifest+json",
	"webp":        "image/webp",
	"wml":         "text/vnd.wap.wml",
	"woff":        "application/font-woff",
	"woff2":       "font/woff2",
	"xhtml":       "application/xhtml+xml",
	"xht":         "application/xhtml+xml",
	"xls":         "application/vnd.ms-excel",
	"xlsx":        "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"xml":         "text/xml",
	"xsl":         "text/xml",
	"xslt":        "text/xml",
	"xyz":         "chemical/x-xyz",
	"xz":          "application/x-xz",
	"yaml":        "text/x-yaml",
	"yml":         "text/x-yaml",
	"zip":         "application/zip",
}

// octetStream is the content type used for unknown extensions.
const octetStream = "application/octet-stream"

// mimeOf returns the content type of the file name.
func mimeOf(name string) string {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 || dot == len(name)-1 {
		return octetStream
	}
	if t, ok := mimeByExt[strings.ToLower(name[dot+1:])]; ok {
		return t
	}
	return octetStream
}

// dispositionKind selects between the inline and the attachment content
// disposition, exactly like the actix-files rule: everything that is text,
// an image, audio, video, or one of a handful of application types is shown
// inline, the rest is offered as a download.
func dispositionKind(contentType string) string {
	base, params := contentType, ""
	if semi := strings.IndexByte(contentType, ';'); semi >= 0 {
		base, params = contentType[:semi], contentType[semi:]
	}
	switch {
	case strings.HasPrefix(base, "text/"),
		strings.HasPrefix(base, "image/"),
		strings.HasPrefix(base, "audio/"),
		strings.HasPrefix(base, "video/"):
		return "inline"
	case strings.HasPrefix(base, "application/"):
		switch strings.TrimSpace(base) {
		case "application/json", "application/javascript", "application/wasm", "application/xhtml+xml":
			return "inline"
		}
	}
	_ = params
	return "attachment"
}
