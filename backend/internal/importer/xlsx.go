package importer

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

type Workbook struct {
	Sheets map[string][][]string
}

// ReadXLSX 使用纯 Go 标准库读取 .xlsx 文件中的全部工作表。
func ReadXLSX(filePath string) (*Workbook, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("open xlsx %s: %w", filePath, err)
	}
	defer zr.Close()

	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[f.Name] = f
	}

	sharedStrings, err := readSharedStrings(files)
	if err != nil {
		return nil, err
	}

	rels, err := readWorkbookRels(files)
	if err != nil {
		return nil, err
	}

	sheetMeta, err := readWorkbookSheets(files)
	if err != nil {
		return nil, err
	}

	wb := &Workbook{Sheets: make(map[string][][]string, len(sheetMeta))}
	for _, sm := range sheetMeta {
		target, ok := rels[sm.RelID]
		if !ok {
			continue
		}
		target = strings.TrimPrefix(target, "/")
		if !strings.HasPrefix(target, "xl/") {
			target = path.Clean("xl/" + target)
		}
		f, ok := files[target]
		if !ok {
			continue
		}
		rows, err := readWorksheet(f, sharedStrings)
		if err != nil {
			return nil, fmt.Errorf("read sheet %s: %w", sm.Name, err)
		}
		wb.Sheets[sm.Name] = rows
	}

	return wb, nil
}

// SheetRecords 将指定工作表按表头行转为 []map[string]string。
func (w *Workbook) SheetRecords(sheetName string) ([]map[string]string, error) {
	rows, ok := w.Sheets[sheetName]
	if !ok {
		return nil, fmt.Errorf("sheet %q not found", sheetName)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	headers := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		headers[i] = strings.TrimSpace(h)
	}
	records := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		nonEmpty := false
		rec := make(map[string]string, len(headers))
		for i, h := range headers {
			if h == "" {
				continue
			}
			var val string
			if i < len(row) {
				val = strings.TrimSpace(row[i])
			}
			if val != "" {
				nonEmpty = true
			}
			rec[h] = val
		}
		if nonEmpty {
			records = append(records, rec)
		}
	}
	return records, nil
}

func readSharedStrings(files map[string]*zip.File) ([]string, error) {
	f, ok := files["xl/sharedStrings.xml"]
	if !ok {
		return nil, nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	type sstXML struct {
		SI []struct {
			T string `xml:"t"`
			R []struct {
				T string `xml:"t"`
			} `xml:"r"`
		} `xml:"si"`
	}
	var sst sstXML
	if err := xml.NewDecoder(rc).Decode(&sst); err != nil {
		return nil, fmt.Errorf("decode sharedStrings: %w", err)
	}

	res := make([]string, len(sst.SI))
	for i, si := range sst.SI {
		if len(si.R) > 0 {
			var b strings.Builder
			for _, run := range si.R {
				b.WriteString(run.T)
			}
			res[i] = b.String()
		} else {
			res[i] = si.T
		}
	}
	return res, nil
}

func readWorkbookRels(files map[string]*zip.File) (map[string]string, error) {
	f, ok := files["xl/_rels/workbook.xml.rels"]
	if !ok {
		return nil, fmt.Errorf("xl/_rels/workbook.xml.rels not found")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	type relsXML struct {
		Rels []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	var rels relsXML
	if err := xml.NewDecoder(rc).Decode(&rels); err != nil {
		return nil, err
	}
	res := make(map[string]string, len(rels.Rels))
	for _, r := range rels.Rels {
		res[r.ID] = r.Target
	}
	return res, nil
}

type sheetMetaItem struct {
	Name  string
	RelID string
}

func readWorkbookSheets(files map[string]*zip.File) ([]sheetMetaItem, error) {
	f, ok := files["xl/workbook.xml"]
	if !ok {
		return nil, fmt.Errorf("xl/workbook.xml not found")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	type wbXML struct {
		Sheets []struct {
			Name  string `xml:"name,attr"`
			RelID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	var wb wbXML
	if err := xml.NewDecoder(rc).Decode(&wb); err != nil {
		return nil, err
	}
	res := make([]sheetMetaItem, len(wb.Sheets))
	for i, s := range wb.Sheets {
		res[i] = sheetMetaItem{Name: s.Name, RelID: s.RelID}
	}
	return res, nil
}

func readWorksheet(f *zip.File, sharedStrings []string) ([][]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}

	type cellXML struct {
		Ref string `xml:"r,attr"`
		T   string `xml:"t,attr"`
		V   string `xml:"v"`
		IS  *struct {
			T string `xml:"t"`
			R []struct {
				T string `xml:"t"`
			} `xml:"r"`
		} `xml:"is"`
	}
	type rowXML struct {
		Cells []cellXML `xml:"c"`
	}
	type wsXML struct {
		Rows []rowXML `xml:"sheetData>row"`
	}

	var ws wsXML
	if err := xml.Unmarshal(data, &ws); err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(ws.Rows))
	for _, r := range ws.Rows {
		if len(r.Cells) == 0 {
			continue
		}
		maxCol := -1
		indexed := make(map[int]string, len(r.Cells))
		for idx, c := range r.Cells {
			col := cellRefToColIndex(c.Ref)
			if col < 0 {
				col = idx
			}
			if col > maxCol {
				maxCol = col
			}
			val := c.V
			switch c.T {
			case "s":
				if si, err := strconv.Atoi(strings.TrimSpace(c.V)); err == nil && si >= 0 && si < len(sharedStrings) {
					val = sharedStrings[si]
				}
			case "b":
				if c.V == "1" {
					val = "true"
				} else {
					val = "false"
				}
			case "inlineStr":
				if c.IS != nil {
					if len(c.IS.R) > 0 {
						var b strings.Builder
						for _, run := range c.IS.R {
							b.WriteString(run.T)
						}
						val = b.String()
					} else {
						val = c.IS.T
					}
				}
			}
			indexed[col] = val
		}
		row := make([]string, maxCol+1)
		for col, val := range indexed {
			row[col] = val
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func cellRefToColIndex(ref string) int {
	if ref == "" {
		return -1
	}
	col := 0
	found := false
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch >= 'A' && ch <= 'Z' {
			col = col*26 + int(ch-'A'+1)
			found = true
		} else if ch >= 'a' && ch <= 'z' {
			col = col*26 + int(ch-'a'+1)
			found = true
		} else {
			break
		}
	}
	if !found {
		return -1
	}
	return col - 1
}
