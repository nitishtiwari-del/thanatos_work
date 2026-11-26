package server

import (
	"html/template"
	"net/http"
	"path/filepath"
	"regexp"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
	"github.com/ghodss/yaml"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files/v2"
	"github.com/swaggo/swag"
)

// swaggerConfig stores the Swagger UI configuration variables.
type swaggerConfig struct {
	// URLs point to the API definitions (normally swagger.json or swagger.yaml).
	URLs                 []string
	DocExpansion         string
	DomID                string
	InstanceName         string
	DeepLinking          bool
	PersistAuthorization bool
	SyntaxHighlight      bool
}

var (
	// swaggerUIConfig is the configuration the Swagger UI is rendered with.
	swaggerUIConfig = swaggerConfig{
		URLs:                 []string{"doc.json", "doc.yaml"},
		DocExpansion:         "list",
		DomID:                "swagger-ui",
		InstanceName:         "swagger",
		DeepLinking:          true,
		PersistAuthorization: false,
		SyntaxHighlight:      true,
	}

	swaggerIndex = template.Must(template.New("swagger_index.html").Parse(swaggerIndexTemplate))

	// swaggerFileNamePattern extracts the directory and the file name of the
	// requested documentation asset from the request URI.
	swaggerFileNamePattern = regexp.MustCompile(`^(.*/)([^?].*)?[?|.]*$`)
)

// swaggerUI serves the Swagger UI: its index page, the API definitions and the
// static assets of the bundled Swagger UI distribution.
func swaggerUI(c *gin.Context) {
	matches := swaggerFileNamePattern.FindStringSubmatch(c.Request.RequestURI)
	path := matches[2]

	switch filepath.Ext(path) {
	case ".html":
		c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".css":
		c.Writer.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".js":
		c.Writer.Header().Set("Content-Type", "application/javascript")
	case ".json":
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	case ".yaml":
		c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	case ".png":
		c.Writer.Header().Set("Content-Type", "image/png")
	}

	defer c.Writer.Flush()

	switch path {
	case "":
		c.Writer.Header().Set("Location", matches[1]+"/index.html")
		c.Status(http.StatusMovedPermanently)
		c.Writer.WriteHeaderNow()
	case "index.html":
		if err := swaggerIndex.Execute(c.Writer, swaggerUIConfig); err != nil {
			c.Error(err) // the response is already being written
		}
	case "doc.json":
		doc, err := swag.ReadDoc(swaggerUIConfig.InstanceName)
		if err != nil {
			app_gin.Error(c, err)

			return
		}

		writeSwaggerDoc(c, []byte(doc))
	case "doc.yaml":
		jsonString, err := swag.ReadDoc(swaggerUIConfig.InstanceName)
		if err != nil {
			app_gin.Error(c, err)

			return
		}

		doc, err := yaml.JSONToYAML([]byte(jsonString))
		if err != nil {
			app_gin.Error(c, err)

			return
		}

		writeSwaggerDoc(c, doc)
	default:
		c.Request.URL.Path = matches[2]
		http.FileServer(http.FS(swaggerFiles.FS)).ServeHTTP(c.Writer, c.Request)
	}
}

// writeSwaggerDoc writes an API definition as the response body.
func writeSwaggerDoc(c *gin.Context, doc []byte) {
	if _, err := c.Writer.Write(doc); err != nil {
		c.Error(err) // the response is already being written
	}
}
