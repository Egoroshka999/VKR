package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/StrelaDevelop/Backend/internal/model"
)

var ErrMarkingCodeRequired = errors.New("marking code is required")

const defaultCRPTCheckEndpoint = "https://mobile.api.crpt.ru/mobile/check"

var gs1AIRe = regexp.MustCompile(`\((\d{2,4})\)([^\(]*)`)

var variableLengthAIs = map[string]bool{
	"10":  true,
	"21":  true,
	"22":  true,
	"91":  true,
	"92":  true,
	"93":  true,
	"240": true,
	"241": true,
	"250": true,
	"251": true,
}

type MarkingService interface {
	Check(ctx context.Context, code string) (*model.MarkingCheckResult, error)
}

type markingService struct {
	endpoint string
	client   *http.Client
}

func NewMarkingService(endpoint string) MarkingService {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		endpoint = defaultCRPTCheckEndpoint
	}
	endpoint = normalizeCRPTEndpoint(endpoint)

	return &markingService{
		endpoint: endpoint,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *markingService) Check(ctx context.Context, code string) (*model.MarkingCheckResult, error) {
	inputCode := strings.TrimSpace(code)
	apiCode := normalizeGS1DataMatrix(inputCode)
	if apiCode == "" {
		return nil, ErrMarkingCodeRequired
	}

	codeType := detectCodeType(apiCode)
	log.Printf("marking check start endpoint=%s code_type=%s code_len=%d", s.endpoint, codeType, len(apiCode))

	response, err := s.callCRPT(ctx, apiCode, codeType)
	if err != nil {
		log.Printf("marking check failed: %v", err)
		return nil, err
	}

	log.Printf(
		"marking check response found=%t check_result=%t status=%s status_v2=%s outer_status=%s",
		response.CodeFounded,
		response.CheckResult,
		response.Status,
		response.StatusV2,
		response.OuterStatus,
	)

	return response.toResult(inputCode), nil
}

func normalizeCRPTEndpoint(value string) string {
	value = strings.TrimRight(value, "/")
	if strings.HasSuffix(value, "/mobile/check") {
		return value
	}
	return value + "/mobile/check"
}

func normalizeGS1DataMatrix(code string) string {
	value := strings.TrimSpace(code)
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if !strings.HasPrefix(value, "(") {
		return value
	}

	matches := gs1AIRe.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return value
	}

	var b strings.Builder
	for i, match := range matches {
		ai := match[1]
		aiValue := match[2]

		b.WriteString(ai)
		b.WriteString(aiValue)

		if variableLengthAIs[ai] && i < len(matches)-1 {
			b.WriteByte(0x1d)
		}
	}

	return b.String()
}

func detectCodeType(code string) string {
	if len(code) == 13 {
		allDigits := true
		for _, r := range code {
			if r < '0' || r > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return "ean13"
		}
	}

	if strings.HasPrefix(strings.ToLower(code), "http") {
		return "qr"
	}

	return "datamatrix"
}

type crptCheckResponse struct {
	ID           int64           `json:"id"`
	CodeFounded  bool            `json:"codeFounded"`
	CheckResult  bool            `json:"checkResult"`
	Code         string          `json:"code"`
	CheckDate    any             `json:"checkDate"`
	Category     string          `json:"category"`
	ProductName  string          `json:"productName"`
	ProducerName string          `json:"producerName"`
	Status       string          `json:"status"`
	ExpDate      string          `json:"expDate"`
	Batch        string          `json:"batch"`
	Warning      string          `json:"warning"`
	IsPerishable bool            `json:"isPerishable"`
	Expiration   int64           `json:"expiration"`
	CodeType     string          `json:"codeType"`
	CodeResolve  crptCodeResolve `json:"codeResolveData"`
	DrugsData    crptDrugsData   `json:"drugsData"`
	BioData      crptBioData     `json:"bioData"`
	CatalogData  []crptCatalog   `json:"catalogData"`
	StatusV2     string          `json:"statusV2"`
	OuterStatus  string          `json:"outerStatus"`
	Raw          json.RawMessage `json:"-"`
}

type crptCodeResolve struct {
	GTIN         string       `json:"gtin"`
	CIS          string       `json:"cis"`
	CodeCategory string       `json:"codeCategory"`
	Found        bool         `json:"found"`
	Known        bool         `json:"known"`
	IsBlocked    bool         `json:"isBlocked"`
	Message      string       `json:"message"`
	AIs          crptResolved `json:"ais"`
}

type crptResolved struct {
	GTIN   string `json:"gtin"`
	Serial string `json:"serial"`
}

type crptDrugsData struct {
	ProdDescLabel         string              `json:"prodDescLabel"`
	PackingName           string              `json:"packingName"`
	Batch                 string              `json:"batch"`
	Status                string              `json:"status"`
	LastOperationDate     int64               `json:"lastOperationDate"`
	UtilizationOpDate     int64               `json:"utilizationOpDate"`
	EmissionOperationDate int64               `json:"emissionOperationDate"`
	GTIN                  string              `json:"gtin"`
	SGTIN                 string              `json:"sgtin"`
	ProductProperty       crptProductProperty `json:"productProperty"`
	ReleaseDate           int64               `json:"releaseDate"`
	FOIV                  crptFOIV            `json:"foiv"`
	ExpireDate            int64               `json:"expireDate"`
	ExpirationDate        string              `json:"expirationDate"`
	IsPerishable          bool                `json:"isPerishable"`
	Expiration            int64               `json:"expiration"`
	VidalData             crptVidalData       `json:"vidalData"`
	ATH                   []crptATH           `json:"ath"`
	FTG                   string              `json:"ftg"`
	IsRecept              bool                `json:"isRecept"`
}

type crptProductProperty struct {
	ImporterName      string `json:"importerName"`
	Structure         string `json:"structure"`
	ProductType       string `json:"productType"`
	UnitVolumeWeight  string `json:"unitVolumeWeight"`
	ApplicationArea   string `json:"applicationArea"`
	RecommendForUse   string `json:"recommendForUse"`
	StorageConditions string `json:"storageConditions"`
	ReleaseForm       string `json:"releaseForm"`
	QuantityInPack    any    `json:"quantityInPack"`
}

type crptFOIV struct {
	ProdFormNormName string `json:"prodFormNormName"`
	ProdDNormName    string `json:"prodDNormName"`
	ProdPack1Name    string `json:"prodPack1Name"`
	ProdPack12       string `json:"prodPack12"`
	ProdPack1Size    string `json:"prodPack1Size"`
	ProdNormName     string `json:"prodNormName"`
	GLFName          string `json:"glfName"`
	GLFCountry       string `json:"glfCountry"`
	RegHolder        string `json:"regHolder"`
	RegNumber        string `json:"regNumber"`
}

type crptVidalData struct {
	PhKinetics string `json:"phKinetics"`
	Indication string `json:"indication"`
}

type crptATH struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type crptBioData struct {
	ProductName      string              `json:"productName"`
	ProducerName     string              `json:"producerName"`
	Name             string              `json:"name"`
	Brand            string              `json:"brand"`
	Status           string              `json:"status"`
	Country          string              `json:"country"`
	ProductProperty  crptProductProperty `json:"productProperty"`
	ProducedDate     int64               `json:"producedDate"`
	ExpireDate       int64               `json:"expireDate"`
	ExpirationDate   string              `json:"expirationDate"`
	IsPerishable     bool                `json:"isPerishable"`
	ManufacturerName string              `json:"manufacturerName"`
}

type crptCatalog struct {
	GoodName     string            `json:"good_name"`
	ProducerName string            `json:"producer_name"`
	Categories   []crptCatalogCat  `json:"categories"`
	GoodAttrs    []crptCatalogAttr `json:"good_attrs"`
}

type crptCatalogCat struct {
	Name string `json:"cat_name"`
}

type crptCatalogAttr struct {
	Name  string `json:"attr_name"`
	Value string `json:"attr_value"`
}

func (s *markingService) callCRPT(ctx context.Context, code string, codeType string) (*crptCheckResponse, error) {
	u, err := url.Parse(s.endpoint)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("code", code)
	q.Set("codeType", codeType)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("user-agent", "Platform: iOS 17.2; AppVersion: 4.47.0; Device: iPhone 14 Pro;")
	req.Header.Set("client", "iOS 17.2; AppVersion: 4.47.0; Device: iPhone 14 Pro;")

	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("crpt returned status=%d body=%q", res.StatusCode, string(limitBytes(body, 512)))
	}

	if !json.Valid(body) {
		return nil, fmt.Errorf("crpt returned invalid json: %q", string(limitBytes(body, 512)))
	}

	var response crptCheckResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	response.Raw = body

	return &response, nil
}

func limitBytes(value []byte, limit int) []byte {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}

func (r *crptCheckResponse) toResult(inputCode string) *model.MarkingCheckResult {
	saleAllowed := r.isSaleAllowed()
	productName := firstNonEmpty(
		r.ProductName,
		r.DrugsData.ProdDescLabel,
		r.BioData.ProductName,
		r.BioData.Name,
		firstCatalogName(r.CatalogData),
		"Товар не найден",
	)

	manufacturer := firstNonEmpty(
		r.DrugsData.FOIV.RegHolder,
		r.ProducerName,
		r.BioData.ProducerName,
		r.BioData.ManufacturerName,
		firstCatalogProducer(r.CatalogData),
		"Не указан",
	)

	country := firstNonEmpty(
		r.DrugsData.FOIV.GLFCountry,
		countryTitle(r.BioData.Country),
	)
	if country == "" {
		country = "Не указана"
	}

	category := categoryTitle(firstNonEmpty(
		r.Category,
		r.CodeResolve.CodeCategory,
		firstCatalogCategory(r.CatalogData),
	))

	expiryDate := firstNonEmpty(r.ExpDate, r.DrugsData.ExpirationDate, r.BioData.ExpirationDate)
	expiryTitle, expiryText := expiryPresentation(expiryDate, firstNonZero(r.DrugsData.ExpireDate, r.BioData.ExpireDate))

	indications := r.indications()
	if len(indications) == 0 {
		indications = []string{"Подробные показания к применению не переданы сервисом маркировки."}
	}

	internationalName := firstNonEmpty(
		r.DrugsData.FOIV.ProdNormName,
		r.BioData.ProductProperty.ProductType,
		attrValue(r.CatalogData, "Полное наименование товара"),
		"Не указано",
	)

	description := firstNonEmpty(
		joinNonEmpty(", ", r.DrugsData.FOIV.ProdFormNormName, r.DrugsData.FOIV.ProdDNormName),
		joinNonEmpty(", ", r.BioData.ProductProperty.ReleaseForm, r.BioData.ProductProperty.UnitVolumeWeight),
		r.BioData.ProductProperty.ProductType,
		"Не указано",
	)

	packageInfo := firstNonEmpty(
		drugPackageInfo(r.DrugsData.FOIV),
		bioPackageInfo(r.BioData.ProductProperty),
		r.DrugsData.PackingName,
		"Не указано",
	)

	statusTitle, statusMessage, checks := r.statusPresentation(saleAllowed)

	return &model.MarkingCheckResult{
		Code:              inputCode,
		ProductName:       productName,
		SaleAllowed:       saleAllowed,
		Status:            firstNonEmpty(r.StatusV2, r.Status, r.OuterStatus, "unknown"),
		StatusTitle:       statusTitle,
		StatusMessage:     statusMessage,
		Checks:            checks,
		Country:           country,
		Manufacturer:      manufacturer,
		Category:          category,
		ExpiryTitle:       expiryTitle,
		ExpiryDate:        expiryText,
		Indications:       indications,
		InternationalName: internationalName,
		Description:       description,
		PackageInfo:       packageInfo,
		Details:           r.details(),
	}
}

func (r *crptCheckResponse) isSaleAllowed() bool {
	if r.CheckResult {
		return true
	}
	if !r.CodeFounded {
		return false
	}

	status := strings.ToLower(firstNonEmpty(r.StatusV2, r.Status, r.OuterStatus))
	return status == "ok" || status == "introduced"
}

func (r *crptCheckResponse) statusPresentation(saleAllowed bool) (string, string, []string) {
	if saleAllowed {
		return "Проверенный товар", "", []string{
			"Найден в системе маркировки",
			"Есть разрешительная документация",
		}
	}

	if !r.CodeFounded {
		message := "Код не найден в системе маркировки. Проверьте качество сканирования или попробуйте считать код еще раз."
		if r.CodeResolve.Message != "" {
			message = stripHTML(r.CodeResolve.Message)
		}
		return "Код не найден", message, nil
	}

	return "Продажа запрещена",
		"Мы не можем гарантировать качество и безопасность. Если вы нашли такой товар в аптеке - сообщите о нарушении.",
		nil
}

func (r *crptCheckResponse) indications() []string {
	if text := firstNonEmpty(r.DrugsData.VidalData.PhKinetics, r.DrugsData.VidalData.Indication); text != "" {
		return splitIndications(stripHTML(text))
	}

	items := []string{}
	if value := strings.TrimSpace(r.BioData.ProductProperty.ApplicationArea); value != "" {
		items = append(items, value)
	}
	if value := strings.TrimSpace(r.BioData.ProductProperty.RecommendForUse); value != "" {
		items = append(items, value)
	}
	if value := attrValue(r.CatalogData, "Рекомендации по употреблению / применению"); value != "" {
		items = append(items, value)
	}
	return items
}

func (r *crptCheckResponse) details() []model.Detail {
	details := make([]model.Detail, 0, 8)

	addDetail := func(label string, value string) {
		value = strings.TrimSpace(value)
		if value == "" || strings.EqualFold(value, "<nil>") {
			return
		}
		details = append(details, model.Detail{Label: label, Value: value})
	}

	addDetail("Партия", firstNonEmpty(r.Batch, r.DrugsData.Batch))
	addDetail("Импортер", r.DrugsData.ProductProperty.ImporterName)
	addDetail("Регистрационный номер", r.DrugsData.FOIV.RegNumber)
	addDetail("Производственная площадка", r.DrugsData.FOIV.GLFName)
	addDetail("Фармакотерапевтическая группа", r.DrugsData.FTG)
	if strings.EqualFold(r.Category, "drugs") {
		addDetail("Рецептурный отпуск", boolTitle(r.DrugsData.IsRecept))
	}
	addDetail("Условия хранения", r.BioData.ProductProperty.StorageConditions)
	addDetail("Состав", r.BioData.ProductProperty.Structure)

	return details
}

func stripHTML(value string) string {
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", " ")
	replacements := []struct {
		old string
		new string
	}{
		{"<UL>", ""}, {"</UL>", ""},
		{"<ul>", ""}, {"</ul>", ""},
		{"<LI>", "\n- "}, {"</LI>", ""},
		{"<li>", "\n- "}, {"</li>", ""},
	}
	for _, replacement := range replacements {
		value = strings.ReplaceAll(value, replacement.old, replacement.new)
	}

	tagRe := regexp.MustCompile(`<[^>]+>`)
	value = tagRe.ReplaceAllString(value, "")
	value = html.UnescapeString(value)
	return strings.TrimSpace(value)
}

func splitIndications(value string) []string {
	lines := strings.Split(value, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "-")
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	if len(result) > 0 {
		return result
	}
	return []string{value}
}

func expiryPresentation(isoValue string, millis int64) (string, string) {
	date, ok := parseCRPTDate(isoValue, millis)
	if !ok {
		return "Срок годности не указан", "Дата не передана сервисом маркировки"
	}

	now := time.Now()
	title := "Годен менее года"
	if date.Before(now) {
		title = "Срок годности истек"
	} else if date.After(now.AddDate(1, 0, 0)) {
		title = "Годен ещё больше года"
	}

	return title, "До " + formatRussianDate(date)
}

func parseCRPTDate(isoValue string, millis int64) (time.Time, bool) {
	isoValue = strings.TrimSpace(isoValue)
	if isoValue != "" {
		layouts := []string{
			time.RFC3339,
			"2006-01-02T15:04:05.000Z",
			"2006-01-02T15:04:05Z",
			"2006-01-02",
		}
		for _, layout := range layouts {
			if parsed, err := time.Parse(layout, isoValue); err == nil {
				return parsed, true
			}
		}
	}

	if millis > 0 {
		return time.UnixMilli(millis), true
	}

	return time.Time{}, false
}

func formatRussianDate(date time.Time) string {
	months := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
	return fmt.Sprintf("%d %s %d", date.Day(), months[int(date.Month())-1], date.Year())
}

func formatMillisDate(value int64) string {
	if value <= 0 {
		return ""
	}
	return formatRussianDate(time.UnixMilli(value))
}

func athValue(items []crptATH) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		value := joinNonEmpty(" ", item.Code, item.Name)
		if value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, ", ")
}

func boolTitle(value bool) string {
	if value {
		return "да"
	}
	return "нет"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && strings.EqualFold(value, "<nil>") == false {
			return value
		}
	}
	return ""
}

func firstNonZero(values ...int64) int64 {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func joinNonEmpty(separator string, values ...string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, separator)
}

func drugPackageInfo(foiv crptFOIV) string {
	if foiv.ProdPack1Name == "" {
		return ""
	}
	if foiv.ProdPack12 != "" && foiv.ProdPack1Size != "" {
		return fmt.Sprintf("%s - %s шт по %s", foiv.ProdPack1Name, foiv.ProdPack12, foiv.ProdPack1Size)
	}
	return foiv.ProdPack1Name
}

func bioPackageInfo(property crptProductProperty) string {
	quantity := fmt.Sprint(property.QuantityInPack)
	if quantity == "" || quantity == "<nil>" || quantity == "0" {
		return ""
	}
	return "В упаковке " + quantity + " шт"
}

func firstCatalogName(items []crptCatalog) string {
	for _, item := range items {
		if item.GoodName != "" {
			return item.GoodName
		}
	}
	return ""
}

func firstCatalogProducer(items []crptCatalog) string {
	for _, item := range items {
		if item.ProducerName != "" {
			return item.ProducerName
		}
	}
	return ""
}

func firstCatalogCategory(items []crptCatalog) string {
	for _, item := range items {
		for _, category := range item.Categories {
			if category.Name != "" {
				return category.Name
			}
		}
	}
	return ""
}

func attrValue(items []crptCatalog, attrName string) string {
	for _, item := range items {
		for _, attr := range item.GoodAttrs {
			if strings.EqualFold(strings.TrimSpace(attr.Name), attrName) {
				return strings.TrimSpace(attr.Value)
			}
		}
	}
	return ""
}

func categoryTitle(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "drugs":
		return "Лекарства"
	case "bio":
		return "БАД"
	case "":
		return "Не указана"
	default:
		return value
	}
}

func countryTitle(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "RU":
		return "Россия"
	case "NL":
		return "Нидерланды"
	case "":
		return ""
	default:
		return value
	}
}
