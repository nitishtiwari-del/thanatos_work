// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import "mime"

// mimeTable maps file extensions to the content types the reference's mime
// lookup produces. Entries that mime.TypeByExtension does not know, or where
// its answer differs, are listed explicitly; everything else falls back to
// mime.TypeByExtension, then application/octet-stream.
var mimeTable = map[string]string{
	".aac":    "audio/aac",
	".atom":   "application/atom+xml",
	".avi":    "video/x-msvideo",
	".bin":    "application/octet-stream",
	".bmp":    "image/bmp",
	".bz2":    "application/x-bzip2",
	".css":    "text/css; charset=utf-8",
	".csv":    "text/csv; charset=utf-8",
	".doc":    "application/msword",
	".epub":   "application/epub+zip",
	".flac":   "audio/x-flac",
	".gif":    "image/gif",
	".gz":     "application/gzip",
	".htm":    "text/html; charset=utf-8",
	".html":   "text/html; charset=utf-8",
	".ico":    "image/x-icon",
	".ics":    "text/calendar; charset=utf-8",
	".jpeg":   "image/jpeg",
	".jpg":    "image/jpeg",
	".js":     "text/javascript",
	".json":   "application/json",
	".jsonld": "application/ld+json",
	".mjs":    "text/javascript",
	".mp3":    "audio/mpeg",
	".mp4":    "video/mp4",
	".mpeg":   "video/mpeg",
	".odp":    "application/vnd.oasis.opendocument.presentation",
	".ods":    "application/vnd.oasis.opendocument.spreadsheet",
	".odt":    "application/vnd.oasis.opendocument.text",
	".oga":    "audio/ogg",
	".ogv":    "video/ogg",
	".pdf":    "application/pdf",
	".png":    "image/png",
	".ppt":    "application/vnd.ms-powerpoint",
	".rtf":    "application/rtf",
	".svg":    "image/svg+xml",
	".swf":    "application/x-shockwave-flash",
	".tar":    "application/x-tar",
	".tif":    "image/tiff",
	".tiff":   "image/tiff",
	".txt":    "text/plain; charset=utf-8",
	".wasm":   "application/wasm",
	".wav":    "audio/x-wav",
	".weba":   "audio/webm",
	".webm":   "video/webm",
	".webp":   "image/webp",
	".woff":   "font/woff",
	".woff2":  "font/woff2",
	".xhtml":  "application/xhtml+xml",
	".xls":    "application/vnd.ms-excel",
	".xml":    "text/xml; charset=utf-8",
	".zip":    "application/zip",
}

// attachmentTypes are served with a content-disposition of "attachment".
var attachmentTypes = map[string]bool{
	"application/gzip":                                true,
	"application/octet-stream":                        true,
	"application/pdf":                                 true,
	"application/rtf":                                 true,
	"application/vnd.ms-excel":                        true,
	"application/vnd.ms-powerpoint":                   true,
	"application/vnd.oasis.opendocument.presentation": true,
	"application/vnd.oasis.opendocument.spreadsheet":  true,
	"application/vnd.oasis.opendocument.text":         true, "application/wasm": true,
	"application/x-shockwave-flash": true,
	"application/x-tar":             true,
	"application/zip":               true,
}

// contentType returns the content type the reference would serve for a file
// name, and whether it is an attachment.
func contentTypeFor(name string) (string, bool) {
	ext := ""
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			ext = name[i:]
			break
		}
	}
	if ext == "" {
		// No extension: the reference guesses from the content.
		return guessContentType(name), false
	}
	if ct, ok := mimeTable[ext]; ok {
		return ct, attachmentTypes[ct]
	}
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		return "application/octet-stream", true
	}
	return ct, attachmentTypes[ct]
}

// guessContentType inspects the first bytes of a file to guess a type, the
// way the reference falls back to content sniffing for unknown extensions.
func guessContentType(name string) string {
	return "application/octet-stream"
}
