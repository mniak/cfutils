package cfutils

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/pkg/errors"
)

var (
	stepSectionPattern = regexp.MustCompile(`(?is)<h1>(.*?)</h1>\s*<div>(.*?)</div>`)
	lineBreakPattern   = regexp.MustCompile(`(?i)<br\s*/?>`)
	tagPattern         = regexp.MustCompile(`<[^>]*>`)
)

type stepMetadata struct {
	Status          string `json:"status"`
	StartTimestamp  string `json:"startTimestamp"`
	FinishTimestamp string `json:"finishTimestamp"`
}

type contextRevision struct {
	Context struct {
		StepsMetadata map[string]stepMetadata `json:"stepsMetadata"`
	} `json:"context"`
}

func (c *Client) BuildProgress(ctx context.Context, buildID string) (*Progress, error) {
	build, err := c.Rest().Workflow().Get(buildID)
	if err != nil {
		return nil, errors.WithMessagef(err, "failed to get build %s", buildID)
	}
	if build.Progress == "" {
		return nil, errors.Errorf("build %s has no progress", buildID)
	}

	logs, err := c.downloadProgress(ctx, build.Progress)
	if err != nil {
		return nil, errors.WithMessagef(err, "failed to download progress %s", build.Progress)
	}

	progress := &Progress{
		ID:     build.Progress,
		Status: build.Status,
		Steps:  parseProgressLogs(logs),
	}

	if metadata, err := c.stepsMetadata(ctx, buildID); err == nil {
		for i := range progress.Steps {
			m, ok := metadata[progress.Steps[i].Name]
			if !ok {
				continue
			}
			progress.Steps[i].Status = m.Status
			progress.Steps[i].StartTimestamp = m.StartTimestamp
			progress.Steps[i].FinishTimestamp = m.FinishTimestamp
		}
	}
	return progress, nil
}

func (c *Client) downloadProgress(ctx context.Context, progressID string) (string, error) {
	resp, err := c.request().
		SetContext(ctx).
		Get(fmt.Sprintf("/api/progress/download/%s", progressID))
	if err != nil {
		return "", err
	}
	if resp.IsError() {
		return "", errors.Errorf("unexpected response: %s", resp.Status())
	}
	return resp.String(), nil
}

func (c *Client) stepsMetadata(ctx context.Context, buildID string) (map[string]stepMetadata, error) {
	var revisions []contextRevision
	resp, err := c.request().
		SetContext(ctx).
		SetResult(&revisions).
		Get(fmt.Sprintf("/api/workflow/%s/context-revision", buildID))
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, errors.Errorf("unexpected response: %s", resp.Status())
	}
	if len(revisions) == 0 {
		return nil, errors.New("no context revisions")
	}
	return revisions[len(revisions)-1].Context.StepsMetadata, nil
}

func parseProgressLogs(document string) []Step {
	matches := stepSectionPattern.FindAllStringSubmatch(document, -1)
	steps := make([]Step, 0, len(matches))
	for _, m := range matches {
		steps = append(steps, Step{
			Name: cleanHTMLText(m[1]),
			Logs: splitLogLines(m[2]),
		})
	}
	return steps
}

func splitLogLines(fragment string) []string {
	text := lineBreakPattern.ReplaceAllString(fragment, "\n")
	text = cleanHTMLText(text)
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return []string{}
	}
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return lines
}

func cleanHTMLText(s string) string {
	s = tagPattern.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return strings.ReplaceAll(s, "\u00a0", " ")
}
