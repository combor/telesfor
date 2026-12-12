package provider

import (
	"html"
	"regexp"
	"strings"
	"time"
)

// block is how long a placeholder lasts in the guide.
const block = time.Hour

// Fill returns the programmes of a channel with a placeholder wherever there
// is none between from and to: the channel's name, an hour at a time by the
// clock. Plex offers a channel by what is on it, so a channel with nothing on
// has nothing to pick there. known must be sorted by start.
func Fill(ch Channel, known []Programme, from, to time.Time, unlisted string) []Programme {
	var programmes []Programme
	at := from
	until := func(next time.Time) {
		for at.Before(next) {
			stop := at.Truncate(block).Add(block)
			if stop.After(next) {
				stop = next
			}
			programmes = append(programmes, Programme{
				ChannelID: ch.ID, Title: ch.Name, Description: unlisted, Start: at, Stop: stop,
			})
			at = stop
		}
	}
	for _, programme := range known {
		until(programme.Start)
		programmes = append(programmes, programme)
		if programme.Stop.After(at) {
			at = programme.Stop
		}
	}
	until(to)
	return programmes
}

// UntilNext ends each programme where the next starts, for a guide that lists
// only starts. A day or more until the next is a day the guide lacks.
func UntilNext(channelID string, listed []Programme, from, to time.Time) []Programme {
	var programmes []Programme
	for i := 0; i < len(listed)-1; i++ {
		programme := listed[i]
		programme.ChannelID, programme.Stop = channelID, listed[i+1].Start
		length := programme.Stop.Sub(programme.Start)
		if programme.Title != "" && length > 0 && length < 24*time.Hour && programme.Stop.After(from) && programme.Start.Before(to) {
			programmes = append(programmes, programme)
		}
	}
	return programmes
}

var (
	// ends are the tags that end a line, and tag is any tag.
	ends = regexp.MustCompile(`(?i)<(br|/p|/div|/li|/h[1-6])\b[^>]*>`)
	tag  = regexp.MustCompile(`<[^>]*>`)
)

// PlainText returns the words of a piece of HTML, a paragraph to a line.
func PlainText(markup string) string {
	var lines []string
	markup = tag.ReplaceAllString(ends.ReplaceAllString(markup, "\n"), "")
	for line := range strings.Lines(html.UnescapeString(markup)) {
		if words := strings.Join(strings.Fields(line), " "); words != "" {
			lines = append(lines, words)
		}
	}
	return strings.Join(lines, "\n")
}
