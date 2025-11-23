package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type Section struct {
	Level    int       // 标题级别 (1-6)
	Title    string    // 标题文本
	Content  []string  // 正文段落
	Children []Section // 子章节
}

func InitMarkdown() goldmark.Markdown {
	fmt.Println(8888)
	markdown := goldmark.New(
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
	)
	return markdown
}

func renderText(n ast.Node, source []byte, w *bytes.Buffer) error {
	switch node := n.(type) {
	case *ast.Text:
		segment := node.Segment
		value := segment.Value(source)
		if node.SoftLineBreak() {
			w.WriteString("\n")
		} else {
			w.Write(value)
		}
	case *ast.String:
		w.Write(node.Value)
	case *ast.CodeSpan:

	default:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			if err := renderText(child, source, w); err != nil {
				fmt.Println("child err: => ", err)
				return err
			}
		}
	}
	return nil
}

func ParseMarkdown(markdown goldmark.Markdown, md string) ([]Section, error) {
	reader := text.NewReader([]byte(md))
	rootNode := markdown.Parser().Parse(reader)

	var err error

	var (
		sections       []Section
		currentSection *Section
		stack          []*Section
	)

	source := []byte(md)

	ast.Walk(rootNode, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch node := n.(type) {
		case *ast.Heading:
			// 提取标题文本
			var titleBuf bytes.Buffer
			for child := node.FirstChild(); child != nil; child = child.NextSibling() {
				if err := renderText(child, source, &titleBuf); err != nil {
					fmt.Println("title err", err)
					return ast.WalkStop, err
				}
			}
			title := strings.TrimSpace(titleBuf.String())

			// 创建新章节
			newSection := Section{
				Level: node.Level,
				Title: title,
			}

			// 处理层级关系
			if currentSection == nil {
				// 根级章节
				sections = append(sections, newSection)
				fmt.Println("sections: => ", sections)
				currentSection = &sections[len(sections)-1]
				fmt.Println("currentSection: => ", currentSection)
				stack = []*Section{currentSection}
				fmt.Println("stack: => ", stack)
			} else {
				// 查找合适的父级
				for len(stack) > 0 && stack[len(stack)-1].Level >= node.Level {
					stack = stack[:len(stack)-1]
				}
				fmt.Println(6666)
				fmt.Println("stack", stack)
				// 添加到父级的子章节
				var parent *Section
				if len(stack) == 0 {
					sections = append(sections, newSection)
					fmt.Println("sections: => ", sections)
					currentSection = &sections[len(sections)-1]
					fmt.Println("currentSection: => ", currentSection)
					stack = []*Section{currentSection}
					fmt.Println("stack: => ", stack)
				} else {
					parent = stack[len(stack)-1]
					parent.Children = append(parent.Children, newSection)
					fmt.Println("parent: => ", parent)
					currentSection = &parent.Children[len(parent.Children)-1]
					stack = append(stack, currentSection)
				}
				fmt.Println(7777)
			}

		case *ast.Paragraph, *ast.List, *ast.ListItem, *ast.CodeBlock:
			if currentSection != nil {
				// 提取正文内容
				var contentBuf bytes.Buffer
				for child := n.FirstChild(); child != nil; child = child.NextSibling() {
					if err := renderText(child, source, &contentBuf); err != nil {
						return ast.WalkStop, err
					}
				}
				content := strings.TrimSpace(contentBuf.String())
				if content != "" {
					currentSection.Content = append(currentSection.Content, content)
				}
			}
		}

		return ast.WalkContinue, nil
	})

	return sections, err
}

type chapterItem struct {
	Number  string `json:"Number"`  //第几章
	Title   string `json:"Title"`   //章节标题
	Summary string `json:"Summary"` //章纲
}

type personalProfile struct {
	Number        string `json:"Number"`
	Name          string `json:"Name"`
	Personality   string `json:"personality"`
	LanguageStyle string `json:"language_style"`
}

func ParseChapterProfile(sections []Section, indentLevel int) (string, string) {
	//indent := strings.Repeat("  ", indentLevel)
	var chapter []chapterItem
	var profile []personalProfile
	for _, sec := range sections {
		if sec.Title == "章节摘要" {
			if len(sec.Children) > 0 {
				for index, c := range sec.Children {
					chapter = append(chapter, chapterItem{
						Number:  strconv.Itoa(index + 1),
						Title:   c.Title,
						Summary: c.Content[0],
					})
				}
			}
		}
		if strings.Contains(sec.Title, "人物档案") {
			if len(sec.Children) > 0 {
				for index, c := range sec.Children {
					feat := ""
					language := ""
					for _, p := range c.Children {
						if p.Title == "性格特点" || p.Title == "性格" {
							feat = p.Content[0]
						} else if p.Title == "语言风格" || p.Title == "特征" {
							language = p.Content[0]
						}
					}
					profile = append(profile, personalProfile{
						Number:        strconv.Itoa(index + 1),
						Name:          c.Title,
						Personality:   feat,
						LanguageStyle: language,
					})
				}
			}
		}
		fmt.Println(sec.Level, sec.Title, sec.Content, sec.Children)
		fmt.Println("-----------------")
	}

	chapterJson, err := json.Marshal(chapter)
	if err != nil {
		fmt.Println("chapter err: => ", err)
		return "", ""
	}
	profileJson, err := json.Marshal(profile)
	if err != nil {
		fmt.Println("profile err: => ", err)
		return "", ""
	}

	fmt.Println("chapter: => ", chapter)
	fmt.Println("profile: => ", profile)
	return string(chapterJson), string(profileJson)
}
