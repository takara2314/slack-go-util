package util

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/slack-go/slack"
)

var (
	boolTrue = true
)

func TestConvertMarkdownTextToBlocks(t *testing.T) {
	list := func(items ...[]slack.RichTextSectionElement) []slack.Block {
		sections := make([]slack.RichTextElement, 0, len(items))
		for _, item := range items {
			sections = append(sections, &slack.RichTextSection{Type: slack.RTESection, Elements: item})
		}
		return []slack.Block{&slack.RichTextBlock{
			Type: slack.MBTRichText,
			Elements: []slack.RichTextElement{&slack.RichTextList{
				Type: slack.RTEList, Style: slack.RTEListBullet, Elements: sections,
			}},
		}}
	}
	text := func(value string) slack.RichTextSectionElement {
		return &slack.RichTextSectionTextElement{Type: slack.RTSEText, Text: value}
	}
	link := func(url, label string) slack.RichTextSectionElement {
		return &slack.RichTextSectionLinkElement{Type: slack.RTSELink, URL: url, Text: label}
	}
	paragraph := func(value string) []slack.Block {
		return []slack.Block{&slack.SectionBlock{
			Type: slack.MBTSection,
			Text: &slack.TextBlockObject{Type: slack.MarkdownType, Text: value},
		}}
	}
	nested := list([]slack.RichTextSectionElement{text("Parent")})
	nestedBlock := nested[0].(*slack.RichTextBlock)
	child := list([]slack.RichTextSectionElement{link("https://example.com/a", "https://example.com/a")})[0].(*slack.RichTextBlock).Elements[0].(*slack.RichTextList)
	child.Indent = 1
	nestedBlock.Elements = append(nestedBlock.Elements, child)

	tests := []struct {
		name     string
		markdown string
		want     []slack.Block
	}{
		{
			name:     "heading",
			markdown: "# Title",
			want: []slack.Block{
				&slack.HeaderBlock{
					Type: slack.MBTHeader,
					Text: &slack.TextBlockObject{
						Type:  slack.PlainTextType,
						Text:  "Title",
						Emoji: &boolTrue,
					},
				},
			},
		},
		{
			name:     "paragraph",
			markdown: "This is a paragraph.",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is a paragraph.",
					},
				},
			},
		},
		{
			name:     "paragraph with bold",
			markdown: "This is **bold** text.",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is *bold* text.",
					},
				},
			},
		},
		{
			name:     "paragraph with italic",
			markdown: "This is *italic* text.",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is _italic_ text.",
					},
				},
			},
		},
		{
			name:     "paragraph with bold and italic 1",
			markdown: "This is **bold** and *italic* text.",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is *bold* and _italic_ text.",
					},
				},
			},
		},
		{
			name:     "paragraph with bold and italic 2",
			markdown: "This is **bold and *italic* mixed** text.",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is *bold and _italic_ mixed* text.",
					},
				},
			},
		},
		{
			name:     "unordered list",
			markdown: "- Item 1\n- Item 2",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Item 1",
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Item 2",
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name:     "nested list",
			markdown: "- Parent 1\n  - Child 1\n  - Child 2\n- Parent 2",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Parent 1",
										},
									},
								},
							},
						},
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 1,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Child 1",
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Child 2",
										},
									},
								},
							},
						},
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Parent 2",
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name:     "ordered list",
			markdown: "1. Item 1\n2. Item 2",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListOrdered,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Item 1",
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Item 2",
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name:     "list with bold and italic",
			markdown: "- **bold** list item\n- *italic* list item",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "bold",
											Style: &slack.RichTextSectionTextStyle{
												Bold: true,
											},
										},
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: " list item",
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "italic",
											Style: &slack.RichTextSectionTextStyle{
												Italic: true,
											},
										},
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: " list item",
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name:     "paragraph with hyperlink",
			markdown: "[hyperlink](https://example.com)",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "<https://example.com|hyperlink>",
					},
				},
			},
		},
		{
			name:     "multiple headings",
			markdown: "# Good morning\nGood morning\n# Good afternoon\nGood afternoon\n# Good evening\nGood evening",
			want: []slack.Block{
				&slack.HeaderBlock{
					Type: slack.MBTHeader,
					Text: &slack.TextBlockObject{
						Type:  slack.PlainTextType,
						Text:  "Good morning",
						Emoji: &boolTrue,
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Good morning",
					},
				},
				&slack.HeaderBlock{
					Type: slack.MBTHeader,
					Text: &slack.TextBlockObject{
						Type:  slack.PlainTextType,
						Text:  "Good afternoon",
						Emoji: &boolTrue,
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Good afternoon",
					},
				},
				&slack.HeaderBlock{
					Type: slack.MBTHeader,
					Text: &slack.TextBlockObject{
						Type:  slack.PlainTextType,
						Text:  "Good evening",
						Emoji: &boolTrue,
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Good evening",
					},
				},
			},
		},
		{
			name:     "code block",
			markdown: "```\ncode block\n```",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						newRichTextPreformatted([]slack.RichTextSectionElement{
							&slack.RichTextSectionTextElement{
								Type: slack.RTSEText,
								Text: "code block",
							},
						}),
					},
				},
			},
		},
		{
			name:     "multiline code block",
			markdown: "```\nfoo\nbar\n```",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						newRichTextPreformatted([]slack.RichTextSectionElement{
							&slack.RichTextSectionTextElement{
								Type: slack.RTSEText,
								Text: "foo\nbar",
							},
						}),
					},
				},
			},
		},
		{
			name:     "code block with language specifier",
			markdown: "```go\nfunc main() {\n    fmt.Println(\"hello\")\n}\n```",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						newRichTextPreformatted([]slack.RichTextSectionElement{
							&slack.RichTextSectionTextElement{
								Type: slack.RTSEText,
								Text: "func main() {\n    fmt.Println(\"hello\")\n}",
							},
						}),
					},
				},
			},
		},
		{
			name:     "inline code",
			markdown: "This is `inline code` text",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is `inline code` text",
					},
				},
			},
		},
		{
			name:     "blockquote",
			markdown: "> This is a quote",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextQuote{
							Type: slack.RTEQuote,
							Elements: []slack.RichTextSectionElement{
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: "This is a quote",
								},
							},
						},
					},
				},
			},
		},
		{
			// Single \n within a paragraph creates soft line breaks.
			// Each line must be preserved in the mrkdwn output — without the fix,
			// soft line breaks are silently dropped causing adjacent bold/italic
			// markers to collide and produce broken Slack formatting.
			name:     "paragraph with single newlines between formatted lines",
			markdown: "**User**: John Doe\n**Risk Level**: High\n*Urgent review required*",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "*User*: John Doe\n*Risk Level*: High\n_Urgent review required_",
					},
				},
			},
		},
		{
			// Two trailing spaces or a trailing backslash are CommonMark hard
			// line breaks. goldmark flags them as hard (not soft) breaks, so they
			// need the same treatment or the lines run together.
			name:     "paragraph with hard line breaks",
			markdown: "line one  \nline two\\\nline three",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "line one\nline two\nline three",
					},
				},
			},
		},
		{
			// A blank quote line separates paragraphs inside the quote. goldmark
			// trims the newline off a paragraph's last line, so without an
			// explicit separator the paragraphs are concatenated.
			name:     "blockquote with multiple paragraphs",
			markdown: "> first paragraph\n>\n> second paragraph",
			want: []slack.Block{
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextQuote{
							Type: slack.RTEQuote,
							Elements: []slack.RichTextSectionElement{
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: "first paragraph\n\nsecond paragraph",
								},
							},
						},
					},
				},
			},
		},
		{
			name:     "multiple paragraphs",
			markdown: "Line 1\n\nLine 2\n\nLine 3",
			want: []slack.Block{
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Line 1",
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Line 2",
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "Line 3",
					},
				},
			},
		},
		{
			name:     "complex markdown",
			markdown: "# Main Title\n\nThis is a paragraph with **bold** and *italic* text.\n\n- List item 1\n- Item with `code`\n- **Bold** item\n\n> *Quote* with **bold** can also be included\n\n[Link](https://example.com) and `inline code` in a paragraph.",
			want: []slack.Block{
				&slack.HeaderBlock{
					Type: slack.MBTHeader,
					Text: &slack.TextBlockObject{
						Type:  slack.PlainTextType,
						Text:  "Main Title",
						Emoji: &boolTrue,
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "This is a paragraph with *bold* and _italic_ text.",
					},
				},
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextList{
							Type:   slack.RTEList,
							Style:  slack.RTEListBullet,
							Indent: 0,
							Elements: []slack.RichTextElement{
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "List item 1",
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Item with ",
										},
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "code",
											Style: &slack.RichTextSectionTextStyle{
												Code: true,
											},
										},
									},
								},
								&slack.RichTextSection{
									Type: slack.RTESection,
									Elements: []slack.RichTextSectionElement{
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: "Bold",
											Style: &slack.RichTextSectionTextStyle{
												Bold: true,
											},
										},
										&slack.RichTextSectionTextElement{
											Type: slack.RTSEText,
											Text: " item",
										},
									},
								},
							},
						},
					},
				},
				&slack.RichTextBlock{
					Type: slack.MBTRichText,
					Elements: []slack.RichTextElement{
						&slack.RichTextQuote{
							Type: slack.RTEQuote,
							Elements: []slack.RichTextSectionElement{
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: "Quote",
									Style: &slack.RichTextSectionTextStyle{
										Italic: true,
									},
								},
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: " with ",
								},
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: "bold",
									Style: &slack.RichTextSectionTextStyle{
										Bold: true,
									},
								},
								&slack.RichTextSectionTextElement{
									Type: slack.RTSEText,
									Text: " can also be included",
								},
							},
						},
					},
				},
				&slack.SectionBlock{
					Type: slack.MBTSection,
					Text: &slack.TextBlockObject{
						Type: slack.MarkdownType,
						Text: "<https://example.com|Link> and `inline code` in a paragraph.",
					},
				},
			},
		},
		{
			name:     "bare URLs in list",
			markdown: "- See https://example.com/a https://example.com/b. Next",
			want: list([]slack.RichTextSectionElement{
				text("See "), link("https://example.com/a", "https://example.com/a"),
				text(" "), link("https://example.com/b", "https://example.com/b"), text(". Next"),
			}),
		},
		{
			name:     "angle autolinks in list",
			markdown: "- <https://example.com/a>\n- <https://example.com/a|label|more>\n- <https://example.com/a|>\n- <bob@example.com>",
			want: list(
				[]slack.RichTextSectionElement{link("https://example.com/a", "https://example.com/a")},
				[]slack.RichTextSectionElement{link("https://example.com/a", "label|more")},
				[]slack.RichTextSectionElement{link("https://example.com/a", "https://example.com/a")},
				[]slack.RichTextSectionElement{link("mailto:bob@example.com", "bob@example.com")},
			),
		},
		{
			name:     "bold autolink in list",
			markdown: "- **https://example.com/a**",
			want: list([]slack.RichTextSectionElement{&slack.RichTextSectionLinkElement{
				Type: slack.RTSELink, URL: "https://example.com/a", Text: "https://example.com/a",
				Style: &slack.RichTextSectionTextStyle{Bold: true},
			}}),
		},
		{
			name:     "www autolink in list",
			markdown: "- www.example.com",
			want:     list([]slack.RichTextSectionElement{link("http://www.example.com", "www.example.com")}),
		},
		{
			name:     "package versions stay text in list",
			markdown: "- react@18.2.0\n- slack-go-util@v0.4.3\n- snake_case and several words",
			want: list(
				[]slack.RichTextSectionElement{text("react@18.2.0")},
				[]slack.RichTextSectionElement{text("slack-go-util@v0.4.3")},
				[]slack.RichTextSectionElement{text("snake_case and several words")},
			),
		},
		{
			// List item line breaks are already dropped. This case checks that no empty text element is emitted.
			name:     "autolink before list line break",
			markdown: "- a\n  https://example.com/a\n  b",
			want: list([]slack.RichTextSectionElement{
				text("a"), link("https://example.com/a", "https://example.com/a"), text("b"),
			}),
		},
		{
			name:     "angle autolinks in paragraph",
			markdown: "<https://example.com/a> <https://example.com/a|label|more> <https://example.com/a|> <bob@example.com>",
			want:     paragraph("<https://example.com/a> <https://example.com/a|label|more> <https://example.com/a> <mailto:bob@example.com|bob@example.com>"),
		},
		{
			name:     "bare URL code and mentions stay verbatim in paragraph",
			markdown: "https://example.com/a `https://example.com/b` <@U123> <#C123|general>",
			want:     paragraph("https://example.com/a `https://example.com/b` <@U123> <#C123|general>"),
		},
		{
			name:     "URL punctuation in list",
			markdown: "- Document(https://example.com/a), end\n- (see https://example.com/a.)",
			want: list(
				[]slack.RichTextSectionElement{
					text("Document("), link("https://example.com/a", "https://example.com/a"), text("), end"),
				},
				[]slack.RichTextSectionElement{
					text("(see "), link("https://example.com/a", "https://example.com/a"), text(".)"),
				},
			),
		},
		{
			name:     "bare URL in nested list",
			markdown: "- Parent\n  - https://example.com/a",
			want:     nested,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertMarkdownTextToBlocks(tt.markdown)
			if err != nil {
				t.Errorf("ConvertMarkdownTextToBlocks() returned error: %v", err)
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("ConvertMarkdownTextToBlocks() block count mismatch: got = %v, want %v", len(got), len(tt.want))
				return
			}

			for i := range got {
				if got[i].BlockType() != tt.want[i].BlockType() {
					t.Errorf("block type mismatch at index=%d, got=%v, want=%v", i, got[i].BlockType(), tt.want[i].BlockType())
				}

				if richTextBlock, ok := got[i].(*slack.RichTextBlock); ok {
					wantRichTextBlock := tt.want[i].(*slack.RichTextBlock)

					if len(richTextBlock.Elements) != len(wantRichTextBlock.Elements) {
						t.Errorf("RichTextBlock element count mismatch at index=%d, got=%v, want=%v",
							i, len(richTextBlock.Elements), len(wantRichTextBlock.Elements))
						continue
					}

					for k, element := range richTextBlock.Elements {
						list, ok := element.(*slack.RichTextList)
						wantList, wantOK := wantRichTextBlock.Elements[k].(*slack.RichTextList)
						if ok != wantOK {
							t.Errorf("list type mismatch at index=%d,%d, got=%T, want=%T",
								i, k, element, wantRichTextBlock.Elements[k])
						}
						if !ok || !wantOK {
							continue
						}
						if list.Style != wantList.Style {
							t.Errorf("list style mismatch at index=%d, got=%v, want=%v",
								i, list.Style, wantList.Style)
						}
						if list.Indent != wantList.Indent {
							t.Errorf("list indent mismatch at index=%d, got=%v, want=%v",
								i, list.Indent, wantList.Indent)
						}

						if len(list.Elements) != len(wantList.Elements) {
							t.Errorf("list item count mismatch at index=%d, got=%v, want=%v",
								i, len(list.Elements), len(wantList.Elements))
							continue
						}

						for j, elem := range list.Elements {
							section := elem.(*slack.RichTextSection)
							wantSection := wantList.Elements[j].(*slack.RichTextSection)

							if !reflect.DeepEqual(section.Elements, wantSection.Elements) {
								gotJSON, gotErr := json.Marshal(section.Elements)
								wantJSON, wantErr := json.Marshal(wantSection.Elements)
								if gotErr != nil || wantErr != nil {
									t.Fatalf("marshal section elements: got error=%v, want error=%v", gotErr, wantErr)
								}
								t.Errorf("section elements mismatch at index=%d,%d,%d, got=%s, want=%s",
									i, k, j, gotJSON, wantJSON)
							}
						}
					}
				}

				if headerBlock, ok := got[i].(*slack.HeaderBlock); ok {
					wantHeaderBlock := tt.want[i].(*slack.HeaderBlock)
					if headerBlock.Text.Text != wantHeaderBlock.Text.Text {
						t.Errorf("header text mismatch at index=%d, got=%v, want=%v",
							i, headerBlock.Text.Text, wantHeaderBlock.Text.Text)
					}
				}

				if sectionBlock, ok := got[i].(*slack.SectionBlock); ok {
					wantSectionBlock := tt.want[i].(*slack.SectionBlock)
					if sectionBlock.Text.Text != wantSectionBlock.Text.Text {
						t.Errorf("section text mismatch at index=%d, got=%v, want=%v",
							i, sectionBlock.Text.Text, wantSectionBlock.Text.Text)
					}
				}
			}
		})
	}
}
