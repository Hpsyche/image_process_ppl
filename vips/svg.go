package vips

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/xml"
)

const (
	styleStartTag      = "<style"
	styleRootTag       = ":root"
	styleTagTrimCutSet = " {}"
	styleVarMatchKey   = "var(%s)"
)

var (
	// Regular expression to match :root CSS rules in SVG
	svgRootRegex = regexp.MustCompile(`.*:root\s*\{.*}`)
	// Regular expression to match HTML comments in SVG
	htmlCommentRegex = regexp.MustCompile("(?i)<!--([\\s\\S]*?)-->")
	// Regular expression to validate SVG document structure
	svgRegex = regexp.MustCompile(`(?i)^\s*(?:<\?xml[^>]*>\s*)?(?:<!doctype svg[^>]*>\s*)?<svg[^>]*>[^*]*<\/svg>\s*$`)
)

// isSVGImage checks if the given buffer contains a valid SVG image
// by verifying it's not binary and matches the SVG structure
func isSVGImage(buf []byte) bool {
	return !isBinary(buf) && svgRegex.Match(htmlCommentRegex.ReplaceAll(buf, []byte{}))
}

// isBinary checks if the given buffer contains binary data
// by examining the first 24 bytes for invalid UTF-8 characters
func isBinary(buf []byte) bool {
	if len(buf) < 24 {
		return false
	}
	for i := 0; i < 24; i++ {
		charCode, _ := utf8.DecodeRuneInString(string(buf[i]))
		if charCode == 65533 || charCode <= 8 {
			return true
		}
	}
	return false
}

// SVGRootVarCompatible handles the compatibility issue with librsvg not supporting CSS variables in :root
// See: https://gitlab.gnome.org/GNOME/librsvg/-/issues/459
// It works by:
// 1. First pass: Extracts CSS variable definitions from :root
// 2. Second pass: Replaces all var() references with their actual values
func SVGRootVarCompatible(oriSvg []byte) []byte {
	// Map to store CSS variable names and their values from :root
	rootKeyValues := map[string]string{}
	// Cache to store previous tag values for context
	prevTagValues := map[xml.TokenType]string{}

	// First pass: Find and extract CSS variables from :root
	r1 := bytes.NewReader(oriSvg)
	l1 := xml.NewLexer(parse.NewInput(r1))
	for {
		tagType, tagValue := l1.Next()
		if err := l1.Err(); err != nil {
			if err == io.EOF {
				break
			} else {
				return oriSvg
			}
		}
		prevTagValues[tagType] = strings.TrimSpace(string(tagValue))
		// Look for :root CSS rules in style tags, e.g., :root{--color-0:#FFF9FF}
		if tagType == xml.TextToken && prevTagValues[xml.StartTagToken] == styleStartTag && svgRootRegex.Match(tagValue) {
			rootKeyValues = svgRootKeyValueExtract(string(tagValue))
			break
		}
	}

	// Second pass: Replace all var() references with their actual values
	var end bool
	r2 := bytes.NewReader(oriSvg)
	l2 := xml.NewLexer(parse.NewInput(r2))
	resBuffer := new(bytes.Buffer)
	for {
		tagType, tagValue := l2.Next()
		switch tagType {
		case xml.AttributeToken:
			newValue := string(tagValue)
			// Replace all var(rootKey) with their corresponding values
			for k, v := range rootKeyValues {
				newValue = strings.ReplaceAll(newValue, fmt.Sprintf(styleVarMatchKey, k), v)
			}
			resBuffer.Write([]byte(newValue))
		case xml.ErrorToken:
			if err := l2.Err(); err != nil {
				if err == io.EOF {
					end = true
					break
				} else {
					return oriSvg
				}
			}
		default:
			resBuffer.Write(tagValue)
		}
		if end {
			break
		}
	}
	return resBuffer.Bytes()
}

// svgRootKeyValueExtract parses CSS properties from :root rules
// and returns a map of variable names to their values
func svgRootKeyValueExtract(tagValue string) map[string]string {
	resMap := map[string]string{}
	values := strings.Split(tagValue, styleRootTag)
	if len(values) != 2 {
		return nil
	}
	trimValue := strings.Trim(values[1], styleTagTrimCutSet)
	properties := strings.Split(trimValue, ";")
	for _, property := range properties {
		keyValues := strings.Split(property, ":")
		if len(keyValues) != 2 {
			continue
		}
		resMap[strings.TrimSpace(keyValues[0])] = strings.TrimSpace(keyValues[1])
	}
	return resMap
}
