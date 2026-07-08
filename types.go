package main

type CreateDocumentInput struct {
	Title string `json:"title" jsonschema:"title of the new document"`
}

type ReadDocumentInput struct {
	DocumentID string `json:"document_id" jsonschema:"the Google Doc document ID"`
}

type WriteDocumentInput struct {
	DocumentID string `json:"document_id" jsonschema:"the Google Doc document ID"`
	Content    string `json:"content" jsonschema:"the full text content to write to the document"`
}

type AppendDocumentInput struct {
	DocumentID string `json:"document_id" jsonschema:"the Google Doc document ID"`
	Content    string `json:"content" jsonschema:"the text content to append to the document"`
}

type SearchDocumentsInput struct {
	Query string `json:"query" jsonschema:"the search query to find documents"`
}

type ListDocumentsInput struct {
	Query *string `json:"query,omitempty" jsonschema:"optional search query to filter documents"`
	Limit *int    `json:"limit,omitempty" jsonschema:"maximum number of documents to return, default 10"`
}

type DeleteDocumentInput struct {
	DocumentID string `json:"document_id" jsonschema:"the Google Doc document ID to delete (move to trash)"`
}

type CreateSheetInput struct {
	Title string `json:"title" jsonschema:"title of the new spreadsheet"`
}

type ReadSheetInput struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"the Google Sheet spreadsheet ID"`
	SheetName     string `json:"sheet_name,omitempty" jsonschema:"optional sheet/tab name to read, defaults to Sheet1"`
}

type WriteSheetInput struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"the Google Sheet spreadsheet ID"`
	Content       string `json:"content" jsonschema:"the sheet content (tab-separated values, rows separated by newlines)"`
	SheetName     string `json:"sheet_name,omitempty" jsonschema:"optional sheet/tab name to write to, defaults to Sheet1"`
}

type ListSheetsInput struct {
	Query *string `json:"query,omitempty" jsonschema:"optional search query to filter sheets"`
	Limit *int    `json:"limit,omitempty" jsonschema:"maximum number of sheets to return, default 10"`
}

type SearchSheetsInput struct {
	Query string `json:"query" jsonschema:"the search query to find spreadsheets by name"`
}

type AppendSheetInput struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"the Google Sheet spreadsheet ID"`
	Content       string `json:"content" jsonschema:"the content to append (tab-separated values, rows separated by newlines)"`
	SheetName     string `json:"sheet_name,omitempty" jsonschema:"optional sheet/tab name to append to, defaults to Sheet1"`
}

type DeleteSheetInput struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"the Google Sheet spreadsheet ID to delete (move to trash)"`
}
