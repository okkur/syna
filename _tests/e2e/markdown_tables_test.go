package e2e

import (
	"strings"
	"testing"
)

func TestMarkdownTablesStylingResponsiveAndMobileHiding(t *testing.T) {
	b := newBrowser(t)

	// Content fragment Markdown table, code example escaping, and responsive mobile hiding
	b.Visit("/fragments/content/")
	b.WaitCount("#content-table table.table.table-bordered", 1)

	var desktop struct {
		OverflowX    string  `json:"overflowX"`
		PadTop       float64 `json:"padTop"`
		Th3Display   string  `json:"th3Display"`
		Th4Display   string  `json:"th4Display"`
		Td3Display   string  `json:"td3Display"`
		Td4Display   string  `json:"td4Display"`
		CodeText     string  `json:"codeText"`
		CodeBtnCount int     `json:"codeBtnCount"`
	}
	b.Eval(`(() => {
		const wrap = document.querySelector('#content-table .table-responsive');
		const table = wrap.querySelector('table.table.table-bordered');
		const th1 = table.querySelector('thead th:nth-child(1)');
		const th3 = table.querySelector('thead th:nth-child(3)');
		const th4 = table.querySelector('thead th:nth-child(4)');
		const td3 = table.querySelector('tbody tr:first-child td:nth-child(3)');
		const td4 = table.querySelector('tbody tr:first-child td:nth-child(4)');
		const codeEl = document.querySelector('#code-content-table details code');
		return {
			overflowX: getComputedStyle(wrap).overflowX,
			padTop: parseFloat(getComputedStyle(th1).paddingTop),
			th3Display: getComputedStyle(th3).display,
			th4Display: getComputedStyle(th4).display,
			td3Display: getComputedStyle(td3).display,
			td4Display: getComputedStyle(td4).display,
			codeText: codeEl ? codeEl.textContent : '',
			codeBtnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
		};
	})()`, &desktop)
	if desktop.OverflowX != "auto" || desktop.PadTop <= 0 ||
		desktop.Th3Display != "table-cell" || desktop.Th4Display != "table-cell" ||
		desktop.Td3Display != "table-cell" || desktop.Td4Display != "table-cell" ||
		!strings.Contains(desktop.CodeText, "{{< button") || desktop.CodeBtnCount != 0 {
		t.Fatalf("unexpected desktop markdown table state: %+v", desktop)
	}

	b.SetViewport(375, 812)
	var mobile struct {
		Th1 string `json:"th1"`
		Th2 string `json:"th2"`
		Th3 string `json:"th3"`
		Th4 string `json:"th4"`
		Td1 string `json:"td1"`
		Td3 string `json:"td3"`
		Td4 string `json:"td4"`
	}
	b.Eval(`(() => {
		const table = document.querySelector('#content-table table');
		return {
			th1: getComputedStyle(table.querySelector('thead th:nth-child(1)')).display,
			th2: getComputedStyle(table.querySelector('thead th:nth-child(2)')).display,
			th3: getComputedStyle(table.querySelector('thead th:nth-child(3)')).display,
			th4: getComputedStyle(table.querySelector('thead th:nth-child(4)')).display,
			td1: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(1)')).display,
			td3: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(3)')).display,
			td4: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(4)')).display,
		};
	})()`, &mobile)
	if mobile.Th1 != "table-cell" || mobile.Th2 != "table-cell" || mobile.Td1 != "table-cell" ||
		mobile.Th3 != "none" || mobile.Th4 != "none" || mobile.Td3 != "none" || mobile.Td4 != "none" {
		t.Fatalf("unexpected mobile markdown table state: %+v", mobile)
	}

	// Item fragment Markdown table
	b.SetViewport(1280, 900)
	b.Visit("/fragments/item/")
	b.WaitCount("#item_image-table-left .table-responsive > table.table.table-bordered", 1)
	var itemCode struct {
		Text     string `json:"text"`
		BtnCount int    `json:"btnCount"`
	}
	b.Eval(`(() => {
		const codeEl = document.querySelector('#code-item_image-table-left details code');
		return {
			text: codeEl ? codeEl.textContent : '',
			btnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
		};
	})()`, &itemCode)
	if !strings.Contains(itemCode.Text, "{{< button") || itemCode.BtnCount != 0 {
		t.Fatalf("unexpected item code example: %+v", itemCode)
	}

	// Dark background contrast on content and item Markdown tables
	b.Visit("/dev/colors/dev-content/")
	b.WaitCSS("#content-table-dark table", "color", "rgb(255, 255, 255)")

	b.Visit("/dev/colors/dev-item/")
	b.WaitCSS("#item_image-table-left-dark table", "color", "rgb(255, 255, 255)")

	// Deprecated table fragment still renders with warning notice and mobile column hiding
	b.Visit("/fragments/table/")
	b.WaitCount("#table table.table.table-bordered", 1)
	b.WaitTextContains(".alert.alert-warning", "Deprecated")

	b.SetViewport(375, 812)
	var tblMob struct {
		HiddenCount int  `json:"hiddenCount"`
		AllHidden   bool `json:"allHidden"`
		VisibleOK   bool `json:"visibleOK"`
	}
	b.Eval(`(() => {
		const hidden = Array.from(document.querySelectorAll('#table th.hide-on-mobile, #table td.hide-on-mobile'));
		const visible = Array.from(document.querySelectorAll('#table th:not(.hide-on-mobile), #table td:not(.hide-on-mobile)'));
		return {
			hiddenCount: hidden.length,
			allHidden: hidden.every(el => getComputedStyle(el).display === 'none'),
			visibleOK: visible.length > 0 && visible.every(el => getComputedStyle(el).display === 'table-cell'),
		};
	})()`, &tblMob)
	if tblMob.HiddenCount == 0 || !tblMob.AllHidden || !tblMob.VisibleOK {
		t.Fatalf("unexpected #table mobile hiding state: %+v", tblMob)
	}

	b.SetViewport(1280, 900)
	b.Visit("/fragments/content/")
	var imgState struct {
		MaxWidth  string  `json:"maxWidth"`
		ImgWidth  float64 `json:"imgWidth"`
		BodyWidth float64 `json:"bodyWidth"`
	}
	b.Eval(`(() => {
		const body = document.querySelector('article .content');
		const img = document.createElement('img');
		img.style.width = '5000px';
		body.appendChild(img);
		const res = {
			maxWidth: getComputedStyle(img).maxWidth,
			imgWidth: img.getBoundingClientRect().width,
			bodyWidth: body.getBoundingClientRect().width,
		};
		img.remove();
		return res;
	})()`, &imgState)
	if imgState.MaxWidth != "100%" || imgState.ImgWidth <= 0 || imgState.ImgWidth > imgState.BodyWidth+0.5 {
		t.Fatalf("article .content img max-width/containment check failed: %+v", imgState)
	}
}
