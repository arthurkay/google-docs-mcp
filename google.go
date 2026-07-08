package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"google.golang.org/api/docs/v1"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type GoogleClient struct {
	docsService   *docs.Service
	driveService  *drive.Service
	sheetsService *sheets.Service
}

func NewGoogleClient(ctx context.Context, client *http.Client) (*GoogleClient, error) {
	docsService, err := docs.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("creating docs service: %w", err)
	}

	driveService, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("creating drive service: %w", err)
	}

	sheetsService, err := sheets.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("creating sheets service: %w", err)
	}

	return &GoogleClient{
		docsService:   docsService,
		driveService:  driveService,
		sheetsService: sheetsService,
	}, nil
}

func escapeDriveQuery(s string) string {
	return strings.ReplaceAll(s, "'", "\\'")
}

// --- Google Docs ---

func (g *GoogleClient) CreateDocument(ctx context.Context, title string) (string, error) {
	doc := &docs.Document{Title: title}
	created, err := g.docsService.Documents.Create(doc).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("creating document: %w", err)
	}
	return created.DocumentId, nil
}

func (g *GoogleClient) GetDocument(ctx context.Context, documentID string) (string, error) {
	doc, err := g.docsService.Documents.Get(documentID).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("getting document: %w", err)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Title: %s\n\n", doc.Title))

	if doc.Body == nil || doc.Body.Content == nil {
		return sb.String(), nil
	}

	for _, element := range doc.Body.Content {
		if element.Paragraph != nil {
			para := element.Paragraph
			prefix := getParagraphPrefix(para)

			if prefix != "" {
				sb.WriteString(prefix)
			}

			for _, segment := range para.Elements {
				if segment.TextRun != nil {
					text := segment.TextRun.Content
					if segment.TextRun.TextStyle != nil && text != "\n" {
						text = formatTextWithStyle(text, segment.TextRun.TextStyle)
					}
					sb.WriteString(text)
				} else if segment.InlineObjectElement != nil {
					sb.WriteString("[image]")
				}
			}
		} else if element.Table != nil {
			for ri, row := range element.Table.TableRows {
				for ci, cell := range row.TableCells {
					if ci > 0 {
						sb.WriteString(" | ")
					}
					cellText := getCellText(cell)
					sb.WriteString(cellText)
				}
				if ri < len(element.Table.TableRows)-1 {
					sb.WriteString("\n")
				}
			}
			sb.WriteString("\n")
		} else if element.SectionBreak != nil {
			sb.WriteString("---\n")
		}
	}

	return sb.String(), nil
}

func getParagraphPrefix(para *docs.Paragraph) string {
	if para.ParagraphStyle == nil {
		return ""
	}
	switch para.ParagraphStyle.NamedStyleType {
	case "HEADING_1":
		return "# "
	case "HEADING_2":
		return "## "
	case "HEADING_3":
		return "### "
	case "HEADING_4":
		return "#### "
	case "HEADING_5":
		return "##### "
	case "HEADING_6":
		return "###### "
	default:
		return ""
	}
}

func getCellText(cell *docs.TableCell) string {
	var sb strings.Builder
	for _, cellElem := range cell.Content {
		if cellElem.Paragraph != nil {
			for _, seg := range cellElem.Paragraph.Elements {
				if seg.TextRun != nil {
					sb.WriteString(strings.TrimRight(seg.TextRun.Content, "\n"))
				}
			}
		}
	}
	return sb.String()
}

func formatTextWithStyle(text string, style *docs.TextStyle) string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return "\n"
	}

	if style.Bold {
		text = "**" + text + "**"
	}

	return text
}

func (g *GoogleClient) WriteDocument(ctx context.Context, documentID, content string) error {
	doc, err := g.docsService.Documents.Get(documentID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("getting document for write: %w", err)
	}

	if doc.Body != nil && doc.Body.Content != nil && len(doc.Body.Content) > 0 {
		var maxEnd int64
		for _, elem := range doc.Body.Content {
			if elem.EndIndex > maxEnd {
				maxEnd = elem.EndIndex
			}
		}
		if maxEnd > 2 {
			deleteEnd := maxEnd - 1
			_, err = g.docsService.Documents.BatchUpdate(documentID, &docs.BatchUpdateDocumentRequest{
				Requests: []*docs.Request{
					{
						DeleteContentRange: &docs.DeleteContentRangeRequest{
							Range: &docs.Range{
								StartIndex: 1,
								EndIndex:   deleteEnd,
							},
						},
					},
				},
			}).Context(ctx).Do()
			if err != nil {
				return fmt.Errorf("clearing document: %w", err)
			}
		}
	}

	writeReqs := buildWriteRequests(content, 1)
	if len(writeReqs) == 0 {
		return nil
	}

	_, err = g.docsService.Documents.BatchUpdate(documentID, &docs.BatchUpdateDocumentRequest{
		Requests: writeReqs,
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("writing content: %w", err)
	}

	return nil
}

func (g *GoogleClient) AppendDocument(ctx context.Context, documentID, content string) error {
	doc, err := g.docsService.Documents.Get(documentID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("getting document for append: %w", err)
	}

	var insertIndex int64 = 1
	if doc.Body != nil && doc.Body.Content != nil && len(doc.Body.Content) > 0 {
		lastElem := doc.Body.Content[len(doc.Body.Content)-1]
		insertIndex = lastElem.EndIndex - 1
		if insertIndex < 1 {
			insertIndex = 1
		}
	}

	writeReqs := buildWriteRequests(content, insertIndex)
	if len(writeReqs) == 0 {
		return nil
	}

	_, err = g.docsService.Documents.BatchUpdate(documentID, &docs.BatchUpdateDocumentRequest{
		Requests: writeReqs,
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("appending content: %w", err)
	}

	return nil
}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	boldRe    = regexp.MustCompile(`\*\*(.+?)\*\*`)
	bulletRe  = regexp.MustCompile(`^[-*]\s+(.+)$`)
	numberRe  = regexp.MustCompile(`^(\d+)\.\s+(.+)$`)
	hrRe      = regexp.MustCompile(`^[-*_]{3,}$`)
)

type writeSegment struct {
	text string
	bold bool
}

func parseInlineFormatting(text string) []writeSegment {
	type mdMark struct {
		openStart, openEnd     int
		closeStart, closeEnd   int
	}

	var markers []mdMark

	for _, m := range boldRe.FindAllStringSubmatchIndex(text, -1) {
		markers = append(markers, mdMark{m[0], m[2], m[3], m[1]})
	}

	if len(markers) == 0 {
		return []writeSegment{{text: text}}
	}

	remove := make(map[int]bool)
	for _, mk := range markers {
		for i := mk.openStart; i < mk.openEnd; i++ {
			remove[i] = true
		}
		for i := mk.closeStart; i < mk.closeEnd; i++ {
			remove[i] = true
		}
	}

	boldRanges := make([]bool, len(text))
	for _, mk := range markers {
		for i := mk.openEnd; i < mk.closeEnd && i < len(boldRanges); i++ {
			boldRanges[i] = true
		}
	}

	var clean bytes.Buffer
	var cleanBold []bool
	for i := 0; i < len(text); i++ {
		if remove[i] {
			continue
		}
		clean.WriteByte(text[i])
		cleanBold = append(cleanBold, boldRanges[i])
	}
	cleaned := clean.String()

	var segments []writeSegment
	var cur strings.Builder
	curBold := false
	first := true

	for i, ch := range cleaned {
		b := cleanBold[i]
		if !first && cur.Len() > 0 && b != curBold {
			segments = append(segments, writeSegment{
				text: cur.String(),
				bold: curBold,
			})
			cur.Reset()
		}
		first = false
		curBold = b
		cur.WriteRune(ch)
	}
	if cur.Len() > 0 {
		segments = append(segments, writeSegment{
			text: cur.String(),
			bold: curBold,
		})
	}

	return segments
}

func buildStyleReqs(segments []writeSegment, startIndex int64) ([]*docs.Request, int64) {
	var reqs []*docs.Request
	index := startIndex

	for _, seg := range segments {
		text := seg.text
		if text == "" {
			continue
		}
		endIndex := index + int64(len(text))

		reqs = append(reqs, &docs.Request{
			InsertText: &docs.InsertTextRequest{
				Text:     text,
				Location: &docs.Location{Index: index},
			},
		})

		if seg.bold {
			reqs = append(reqs, &docs.Request{
				UpdateTextStyle: &docs.UpdateTextStyleRequest{
					TextStyle: &docs.TextStyle{
						Bold: true,
					},
					Range: &docs.Range{
						StartIndex: index,
						EndIndex:   endIndex,
					},
					Fields: "bold",
				},
			})
		}

		index = endIndex
	}

	return reqs, index
}

func buildWriteRequests(content string, startIndex int64) []*docs.Request {
	lines := strings.Split(content, "\n")
	var reqs []*docs.Request
	index := startIndex

	for _, line := range lines {
		if hrRe.MatchString(line) {
			reqs = append(reqs, &docs.Request{
				InsertPageBreak: &docs.InsertPageBreakRequest{
					Location: &docs.Location{Index: index},
				},
			})
			index++
			continue
		}

		if headingMatch := headingRe.FindStringSubmatch(line); headingMatch != nil {
			level := len(headingMatch[1])
			headingText := headingMatch[2]
			segments := parseInlineFormatting(headingText)

			startIdx := index
			styleReqs, newIndex := buildStyleReqs(segments, index)
			reqs = append(reqs, styleReqs...)
			index = newIndex

			var styleType string
			switch level {
			case 1:
				styleType = "HEADING_1"
			case 2:
				styleType = "HEADING_2"
			case 3:
				styleType = "HEADING_3"
			case 4:
				styleType = "HEADING_4"
			case 5:
				styleType = "HEADING_5"
			case 6:
				styleType = "HEADING_6"
			}

			reqs = append(reqs, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text:     "\n",
					Location: &docs.Location{Index: index},
				},
			})
			index++

			reqs = append(reqs, &docs.Request{
				UpdateParagraphStyle: &docs.UpdateParagraphStyleRequest{
					Range: &docs.Range{
						StartIndex: startIdx,
						EndIndex:   index,
					},
					ParagraphStyle: &docs.ParagraphStyle{
						NamedStyleType: styleType,
					},
					Fields: "namedStyleType",
				},
			})

		} else if bulletMatch := bulletRe.FindStringSubmatch(line); bulletMatch != nil {
			bulletText := bulletMatch[1]
			segments := parseInlineFormatting(bulletText)

			startIdx := index
			styleReqs, newIndex := buildStyleReqs(segments, index)
			reqs = append(reqs, styleReqs...)
			index = newIndex

			reqs = append(reqs, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text:     "\n",
					Location: &docs.Location{Index: index},
				},
			})
			index++

			reqs = append(reqs, &docs.Request{
				CreateParagraphBullets: &docs.CreateParagraphBulletsRequest{
					Range: &docs.Range{
						StartIndex: startIdx,
						EndIndex:   index,
					},
					BulletPreset: "BULLET_DISC_CIRCLE_SQUARE",
				},
			})

		} else if numberMatch := numberRe.FindStringSubmatch(line); numberMatch != nil {
			numText := numberMatch[2]
			segments := parseInlineFormatting(numText)

			startIdx := index
			styleReqs, newIndex := buildStyleReqs(segments, index)
			reqs = append(reqs, styleReqs...)
			index = newIndex

			reqs = append(reqs, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text:     "\n",
					Location: &docs.Location{Index: index},
				},
			})
			index++

			reqs = append(reqs, &docs.Request{
				CreateParagraphBullets: &docs.CreateParagraphBulletsRequest{
					Range: &docs.Range{
						StartIndex: startIdx,
						EndIndex:   index,
					},
					BulletPreset: "NUMBERED_DECIMAL_ALPHA_ROMAN",
				},
			})

		} else if line == "" {
			reqs = append(reqs, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text:     "\n",
					Location: &docs.Location{Index: index},
				},
			})
			index++

		} else {
			segments := parseInlineFormatting(line)
			styleReqs, newIndex := buildStyleReqs(segments, index)
			reqs = append(reqs, styleReqs...)
			index = newIndex

			reqs = append(reqs, &docs.Request{
				InsertText: &docs.InsertTextRequest{
					Text:     "\n",
					Location: &docs.Location{Index: index},
				},
			})
			index++
		}
	}

	return reqs
}

// --- Drive (search/list) ---

func (g *GoogleClient) SearchDocuments(ctx context.Context, query string) ([]SearchResult, error) {
	searchQuery := fmt.Sprintf("mimeType contains 'document' and fullText contains '%s'", escapeDriveQuery(query))
	return g.listDriveFiles(ctx, searchQuery, 100)
}

func (g *GoogleClient) ListDocuments(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	searchQuery := "mimeType contains 'document' and trashed = false"
	if query != "" {
		searchQuery = fmt.Sprintf("%s and fullText contains '%s'", searchQuery, escapeDriveQuery(query))
	}
	return g.listDriveFiles(ctx, searchQuery, limit)
}

func (g *GoogleClient) listDriveFiles(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 100 {
		limit = 100
	}

	resp, err := g.driveService.Files.List().
		Q(query).
		Fields("files(id, name, modifiedTime, webViewLink)").
		OrderBy("modifiedTime desc").
		PageSize(int64(limit)).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("listing drive files: %w", err)
	}

	var results []SearchResult
	for _, file := range resp.Files {
		results = append(results, SearchResult{
			ID:       file.Id,
			Title:    file.Name,
			Modified: file.ModifiedTime,
			URL:      file.WebViewLink,
		})
	}

	return results, nil
}

func (g *GoogleClient) DeleteDocument(ctx context.Context, documentID string) error {
	file := &drive.File{Trashed: true}
	_, err := g.driveService.Files.Update(documentID, file).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting document: %w", err)
	}
	return nil
}

// --- Google Sheets ---

func (g *GoogleClient) CreateSheet(ctx context.Context, title string) (string, error) {
	spreadsheet := &sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: title,
		},
	}
	created, err := g.sheetsService.Spreadsheets.Create(spreadsheet).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("creating sheet: %w", err)
	}
	return created.SpreadsheetId, nil
}

func (g *GoogleClient) GetSheet(ctx context.Context, spreadsheetID, sheetName string) (string, error) {
	spreadsheet, err := g.sheetsService.Spreadsheets.Values.Get(spreadsheetID, sheetName).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("getting sheet: %w", err)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Sheet ID: %s\n\n", spreadsheetID))

	if len(spreadsheet.Values) == 0 {
		sb.WriteString("(empty)")
		return sb.String(), nil
	}

	for i, row := range spreadsheet.Values {
		for j, cell := range row {
			if j > 0 {
				sb.WriteString("\t")
			}
			sb.WriteString(fmt.Sprintf("%v", cell))
		}
		if i < len(spreadsheet.Values)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String(), nil
}

func parseTSV(content string) [][]interface{} {
	var data [][]interface{}
	for _, line := range strings.Split(content, "\n") {
		if line == "" {
			data = append(data, []interface{}{})
			continue
		}
		var row []interface{}
		for _, cell := range strings.Split(line, "\t") {
			if n, err := strconv.ParseFloat(cell, 64); err == nil {
				row = append(row, n)
			} else {
				row = append(row, cell)
			}
		}
		data = append(data, row)
	}
	return data
}

func (g *GoogleClient) WriteSheet(ctx context.Context, spreadsheetID, content, sheetName string) error {
	data := parseTSV(content)

	if len(data) == 0 {
		return nil
	}

	_, err := g.sheetsService.Spreadsheets.Values.Update(spreadsheetID, sheetName, &sheets.ValueRange{
		Range:  sheetName,
		Values: data,
	}).ValueInputOption("USER_ENTERED").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("updating sheet values: %w", err)
	}

	if err := g.styleSheet(ctx, spreadsheetID, sheetName, len(data), len(data[0])); err != nil {
		return fmt.Errorf("styling sheet: %w", err)
	}

	return nil
}

func (g *GoogleClient) styleSheet(ctx context.Context, spreadsheetID, sheetName string, rowCount, colCount int) error {
	spreadsheet, err := g.sheetsService.Spreadsheets.Get(spreadsheetID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("getting spreadsheet for styling: %w", err)
	}

	var sheetID int64
	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties.Title == sheetName {
			sheetID = sheet.Properties.SheetId
			break
		}
	}

	var reqs []*sheets.Request

	reqs = append(reqs, &sheets.Request{
		RepeatCell: &sheets.RepeatCellRequest{
			Range: &sheets.GridRange{
				SheetId:          sheetID,
				StartRowIndex:    0,
				EndRowIndex:      1,
				StartColumnIndex: 0,
				EndColumnIndex:   int64(colCount),
			},
			Cell: &sheets.CellData{
				UserEnteredFormat: &sheets.CellFormat{
					BackgroundColorStyle: &sheets.ColorStyle{
						RgbColor: &sheets.Color{
							Red:   0.85,
							Green: 0.92,
							Blue:  1.0,
						},
					},
					TextFormat: &sheets.TextFormat{
						Bold: true,
					},
					HorizontalAlignment: "CENTER",
					WrapStrategy:        "WRAP",
				},
			},
			Fields: "userEnteredFormat(backgroundColorStyle,textFormat,horizontalAlignment,wrapStrategy)",
		},
	})

	reqs = append(reqs, &sheets.Request{
		RepeatCell: &sheets.RepeatCellRequest{
			Range: &sheets.GridRange{
				SheetId:          sheetID,
				StartRowIndex:    1,
				EndRowIndex:      int64(rowCount),
				StartColumnIndex: 0,
				EndColumnIndex:   int64(colCount),
			},
			Cell: &sheets.CellData{
				UserEnteredFormat: &sheets.CellFormat{
					Borders: &sheets.Borders{
						Top:    &sheets.Border{Style: "SOLID", ColorStyle: &sheets.ColorStyle{RgbColor: &sheets.Color{Red: 0.8, Green: 0.8, Blue: 0.8}}},
						Bottom: &sheets.Border{Style: "SOLID", ColorStyle: &sheets.ColorStyle{RgbColor: &sheets.Color{Red: 0.8, Green: 0.8, Blue: 0.8}}},
						Left:   &sheets.Border{Style: "SOLID", ColorStyle: &sheets.ColorStyle{RgbColor: &sheets.Color{Red: 0.8, Green: 0.8, Blue: 0.8}}},
						Right:  &sheets.Border{Style: "SOLID", ColorStyle: &sheets.ColorStyle{RgbColor: &sheets.Color{Red: 0.8, Green: 0.8, Blue: 0.8}}},
					},
					WrapStrategy: "WRAP",
				},
			},
			Fields: "userEnteredFormat(borders,wrapStrategy)",
		},
	})

	for i := 1; i < colCount; i++ {
		reqs = append(reqs, &sheets.Request{
			RepeatCell: &sheets.RepeatCellRequest{
				Range: &sheets.GridRange{
					SheetId:          sheetID,
					StartRowIndex:    0,
					EndRowIndex:      int64(rowCount),
					StartColumnIndex: int64(i),
					EndColumnIndex:   int64(i + 1),
				},
				Cell: &sheets.CellData{
					UserEnteredFormat: &sheets.CellFormat{
						NumberFormat: &sheets.NumberFormat{
							Type:   "NUMBER",
							Pattern: "#,##0.00",
						},
					},
				},
				Fields: "userEnteredFormat.numberFormat",
			},
		})
	}

	reqs = append(reqs, &sheets.Request{
		AutoResizeDimensions: &sheets.AutoResizeDimensionsRequest{
			Dimensions: &sheets.DimensionRange{
				Dimension:  "COLUMNS",
				SheetId:    sheetID,
				StartIndex: 0,
				EndIndex:   int64(colCount),
			},
		},
	})

	_, err = g.sheetsService.Spreadsheets.BatchUpdate(spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: reqs,
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("applying sheet styles: %w", err)
	}

	return nil
}

func (g *GoogleClient) AppendSheet(ctx context.Context, spreadsheetID, content, sheetName string) error {
	data := parseTSV(content)

	if len(data) == 0 {
		return nil
	}

	_, err := g.sheetsService.Spreadsheets.Values.Append(spreadsheetID, sheetName, &sheets.ValueRange{
		Values: data,
	}).ValueInputOption("USER_ENTERED").InsertDataOption("INSERT_ROWS").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("appending to sheet: %w", err)
	}
	return nil
}

func (g *GoogleClient) SearchSheets(ctx context.Context, query string) ([]SearchResult, error) {
	searchQuery := fmt.Sprintf("mimeType contains 'spreadsheet' and name contains '%s'", escapeDriveQuery(query))
	return g.listDriveFiles(ctx, searchQuery, 100)
}

func (g *GoogleClient) ListSheets(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	searchQuery := "mimeType contains 'spreadsheet' and trashed = false"
	if query != "" {
		searchQuery = fmt.Sprintf("%s and name contains '%s'", searchQuery, escapeDriveQuery(query))
	}
	return g.listDriveFiles(ctx, searchQuery, limit)
}

func (g *GoogleClient) DeleteSheet(ctx context.Context, spreadsheetID string) error {
	file := &drive.File{Trashed: true}
	_, err := g.driveService.Files.Update(spreadsheetID, file).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting sheet: %w", err)
	}
	return nil
}

type SearchResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Modified string `json:"modified"`
	URL      string `json:"url"`
}
