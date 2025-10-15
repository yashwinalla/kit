package og

import (
	"html/template"
	"io"
)

var t = template.Must(template.New("open graph").Parse(`
	<html>
  <head>
    <meta property="og:title" content="{{.Title}}" />
    <meta property="og:url" content="{{.URL}}" />
    <meta property="og:image" content="{{.Image}}" />
	<meta property="og:description" content="{{.Description}}" />
	<meta property="og:video" content="{{.Video.URL}}" />
	<meta property="og:video:width" content="{{.Video.Width}}" />
	<meta property="og:video:height" content="{{.Video.Height}}" />
  </head>
  <body>
  </body>
</html>
`))

type OpenGraphData struct {
	Title       string
	URL         string
	Image       string
	Description string
	Video       Video
}

type Video struct {
	URL    string
	Width  uint64
	Height uint64
}

func WriteOpenGraphTemplate(w io.Writer, data OpenGraphData) error {
	return t.Execute(w, data)
}
