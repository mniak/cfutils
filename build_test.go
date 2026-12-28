package cfutils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseProgressLogs(t *testing.T) {
	doc := `<HTML><BODY><H1>Initializing Process</H1><div>Running&nbsp;validation<br /><span style="color:rgb(1, 2, 3)">warn&nbsp;a` + "\r" + `<br /></span>done<br /></div><H1>clone</H1><div></div></BODY></HTML>`

	steps := parseProgressLogs(doc)

	require.Equal(t, []Step{
		{Name: "Initializing Process", Logs: []string{"Running validation", "warn a", "done"}},
		{Name: "clone", Logs: []string{}},
	}, steps)
}
