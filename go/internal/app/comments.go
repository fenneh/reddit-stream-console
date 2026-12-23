package app

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fenneh/reddit-stream-console/internal/reddit"
)

// loadComments fetches the current thread's comments. follow scrolls the
// view to the newest comment, which is wanted when opening a thread but not
// on refresh: tview keeps a view that is already at the end pinned there, so
// leaving it alone preserves the reader's position if they have scrolled up.
func (ta *TviewApp) loadComments(follow bool) {
	if ta.currentThread == nil {
		return
	}

	thread := ta.currentThread
	permalink := thread.Permalink

	go func() {
		comments, title, err := ta.client.FetchComments(permalink)
		ta.app.QueueUpdateDraw(func() {
			if ta.currentThread != thread || ta.splitMode {
				return
			}
			pageName, _ := ta.pages.GetFrontPage()
			if pageName != "comments" {
				return
			}
			if err != nil {
				ta.setStatus(fmt.Sprintf("Error: %v", err))
				return
			}
			if title != "" {
				ta.currentThread.Title = title
			}
			ta.updateHeader(ta.currentThread.Title, "Q:Quit  R:Refresh  /:Filter  H/V:Split  T:Theme  Esc:Back")
			// Sort comments by time (oldest first, newest at bottom)
			sort.Slice(comments, func(i, j int) bool {
				return comments[i].CreatedUTC < comments[j].CreatedUTC
			})
			ta.comments = comments
			ta.renderComments()
			if follow {
				ta.commentsView.ScrollToEnd()
			}
		})
	}()
}

func (ta *TviewApp) refreshComments() {
	ta.setStatus("Refreshing...")
	ta.loadComments(false)
}

func (ta *TviewApp) startAutoRefresh() {
	ta.stopAutoRefresh()
	stop := make(chan struct{})
	ta.stopRefresh = stop

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ta.app.QueueUpdateDraw(func() {
					ta.loadComments(false)
				})
			case <-stop:
				return
			}
		}
	}()
}

// stopAutoRefresh closes the channel rather than sending on it: the ticker
// goroutine may be mid-tick, and a non-blocking send would be dropped,
// leaving the goroutine running on a channel nobody will ever signal again.
func (ta *TviewApp) stopAutoRefresh() {
	if ta.stopRefresh != nil {
		close(ta.stopRefresh)
		ta.stopRefresh = nil
	}
}

func (ta *TviewApp) renderComments() {
	ta.commentsView.Clear()
	ta.renderCommentsToView(ta.commentsView, ta.comments, ta.commentFilter)
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	var lines []string
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}

	currentLine := words[0]
	currentWidth := utf8.RuneCountInString(currentLine)
	for _, word := range words[1:] {
		wordWidth := utf8.RuneCountInString(word)
		if currentWidth+1+wordWidth <= width {
			currentLine += " " + word
			currentWidth += 1 + wordWidth
		} else {
			lines = append(lines, currentLine)
			currentLine = word
			currentWidth = wordWidth
		}
	}
	lines = append(lines, currentLine)
	return lines
}

type commentNode struct {
	comment  reddit.Comment
	children []*commentNode
}

func buildCommentTree(comments []reddit.Comment, filterLower string) []*commentNode {
	nodes := make(map[string]*commentNode, len(comments))
	order := make([]*commentNode, 0, len(comments))

	for _, c := range comments {
		if filterLower != "" {
			author := strings.ToLower(c.Author)
			body := strings.ToLower(c.Body)
			if !strings.Contains(author, filterLower) && !strings.Contains(body, filterLower) {
				continue
			}
		}
		node := &commentNode{comment: c}
		nodes[c.ID] = node
		order = append(order, node)
	}

	roots := make([]*commentNode, 0, len(order))
	for _, node := range order {
		parentID := strings.TrimSpace(node.comment.ParentID)
		if parentID == "" {
			roots = append(roots, node)
			continue
		}
		parent, ok := nodes[parentID]
		if !ok || parent == node {
			roots = append(roots, node)
			continue
		}
		parent.children = append(parent.children, node)
	}
	return roots
}
