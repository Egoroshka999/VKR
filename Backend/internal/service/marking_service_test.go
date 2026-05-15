package service

import (
	"encoding/json"
	"testing"
)

func TestNormalizeGS1DataMatrix(t *testing.T) {
	input := `(01)05000158106123(21)D0HAXKCEAGCYX(91)EE10(92)4X9j3m6/fHiYDaBdHfDxq6HLpMEomyEzdx5doRPLnsc=`
	want := "010500015810612321D0HAXKCEAGCYX\x1d91EE10\x1d924X9j3m6/fHiYDaBdHfDxq6HLpMEomyEzdx5doRPLnsc="

	got := normalizeGS1DataMatrix(input)
	if got != want {
		t.Fatalf("normalizeGS1DataMatrix() = %q, want %q", got, want)
	}
}

func TestCRPTWrongStatusMapsToForbiddenCard(t *testing.T) {
	response := parseTestCRPTResponse(t, `{
		"checkDate": 1778222331000,
		"codeFounded": true,
		"checkResult": false,
		"category": "drugs",
		"productName": "Нурофен Экспресс",
		"producerName": "Reckitt Benckiser Healthcare International Limited",
		"status": "wrong",
		"statusV2": "wrong",
		"outerStatus": "out_of_circulation",
		"expDate": "2027-11-01T00:00:00.000Z",
		"batch": "TE287",
		"warning": "ok",
		"codeResolveData": {
			"gtin": "05000158106123",
			"cis": "D0HAXKCEAGCYX",
			"ais": {"serial": "D0HAXKCEAGCYX"}
		},
		"drugsData": {
			"prodDescLabel": "Нурофен Экспресс",
			"batch": "TE287",
			"status": "out_of_circulation",
			"gtin": "05000158106123",
			"sgtin": "05000158106123D0HAXKCEAGCYX",
			"expirationDate": "2027-11-01T00:00:00.000Z",
			"foiv": {
				"prodFormNormName": "КАПСУЛЫ",
				"prodDNormName": "200 мг",
				"prodPack1Name": "БЛИСТЕР",
				"prodPack12": "2",
				"prodPack1Size": "8",
				"prodNormName": "ИБУПРОФЕН",
				"glfCountry": "НИДЕРЛАНДЫ",
				"regHolder": "РЕКИТТ БЕНКИЗЕР ХЕЛСКЭР ИНТЕРНЕШНЛ ЛТД."
			},
			"vidalData": {
				"phKinetics": "<UL><LI>головная боль;</LI><LI>мигрень;</LI></UL>"
			}
		}
	}`)

	result := response.toResult("input")
	if result.SaleAllowed {
		t.Fatal("expected sale forbidden result")
	}
	if result.StatusTitle != "Продажа запрещена" {
		t.Fatalf("StatusTitle = %q", result.StatusTitle)
	}
	if result.Country != "НИДЕРЛАНДЫ" {
		t.Fatalf("Country = %q", result.Country)
	}
	if result.PackageInfo != "БЛИСТЕР - 2 шт по 8" {
		t.Fatalf("PackageInfo = %q", result.PackageInfo)
	}
	if len(result.Indications) != 2 {
		t.Fatalf("Indications len = %d", len(result.Indications))
	}
}

func TestCRPTOKStatusMapsToVerifiedCard(t *testing.T) {
	response := parseTestCRPTResponse(t, `{
		"codeFounded": true,
		"checkResult": true,
		"category": "bio",
		"productName": "Биологически активная добавка",
		"status": "ok",
		"statusV2": "ok",
		"outerStatus": "INTRODUCED",
		"codeResolveData": {
			"gtin": "04610017501900",
			"cis": "5042453630861",
			"ais": {"serial": "5042453630861"}
		},
		"bioData": {
			"productName": "Биологически активная добавка",
			"producerName": "ООО НПО \"ФАРМВИЛАР\"",
			"status": "INTRODUCED",
			"country": "RU",
			"expirationDate": "2027-02-28T00:00:00Z",
			"productProperty": {
				"productType": "БИОЛОГИЧЕСКИ АКТИВНАЯ ДОБАВКА",
				"releaseForm": "таблетки для рассасывания",
				"unitVolumeWeight": "600 мг",
				"applicationArea": "Источник ментола.",
				"recommendForUse": "Взрослым рассасывать по 1 таблетке.",
				"quantityInPack": 20
			}
		}
	}`)

	result := response.toResult("input")
	if !result.SaleAllowed {
		t.Fatal("expected verified result")
	}
	if result.StatusTitle != "Проверенный товар" {
		t.Fatalf("StatusTitle = %q", result.StatusTitle)
	}
	if result.Country != "Россия" {
		t.Fatalf("Country = %q", result.Country)
	}
	if len(result.Checks) != 2 {
		t.Fatalf("Checks len = %d", len(result.Checks))
	}
	if result.PackageInfo != "В упаковке 20 шт" {
		t.Fatalf("PackageInfo = %q", result.PackageInfo)
	}
}

func parseTestCRPTResponse(t *testing.T, raw string) *crptCheckResponse {
	t.Helper()

	var response crptCheckResponse
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		t.Fatal(err)
	}
	return &response
}
