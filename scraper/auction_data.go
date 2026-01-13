package scraper

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var AuctionList = []struct {
	County string
	Type   string
}{
	{"alachua", "foreclose"},
	{"alachua", "taxdeed"},
	{"baker", "taxdeed"},
	{"bay", "foreclose"},
	{"bay", "taxdeed"},
	{"brevard", "taxdeed"},
	{"broward", "foreclose"},
	{"calhoun", "foreclose"},
	{"charlotte", "foreclose"},
	{"citrus", "foreclose"},
	{"citrus", "taxdeed"},
	{"clay", "foreclose"},
	{"clay", "taxdeed"},
	{"duval", "foreclose"},
	{"duval", "taxdeed"},
	{"escambia", "foreclose"},
	{"escambia", "taxdeed"},
	{"flagler", "foreclose"},
	{"flagler", "taxdeed"},
	{"gilchrist", "foreclose"},
	{"gilchrist", "taxdeed"},
	{"gulf", "foreclose"},
	{"gulf", "taxdeed"},
	{"hendry", "taxdeed"},
	{"hernando", "taxdeed"},
	{"highlands", "taxdeed"},
	{"hillsborough", "foreclose"},
	{"hillsborough", "taxdeed"},
	{"indian-river", "foreclose"},
	{"indian-river", "taxdeed"},
	{"jackson", "foreclose"},
	{"jackson", "taxdeed"},
	{"lake", "taxdeed"},
	{"lee", "foreclose"},
	{"lee", "taxdeed"},
	{"leon", "foreclose"},
	{"leon", "taxdeed"},
	{"manatee", "foreclose"},
	{"marion", "foreclose"},
	{"marion", "taxdeed"},
	{"martin", "foreclose"},
	{"martin", "taxdeed"},
	{"miami-dade", "foreclose"},
	{"monroe", "taxdeed"},
	{"nassau", "foreclose"},
	{"nassau", "taxdeed"},
	{"okeechobee", "foreclose"},
	{"orange", "foreclose"},
	{"orange", "taxdeed"},
	{"osceola", "taxdeed"},
	{"palmbeach", "taxdeed"},
	{"pasco", "foreclose"},
	{"pasco", "taxdeed"},
	{"pinellas", "foreclose"},
	{"pinellas", "taxdeed"},
	{"polk", "foreclose"},
	{"polk", "taxdeed"},
	{"putnam", "foreclose"},
	{"putnam", "taxdeed"},
	{"saintjohns", "foreclose"},
	{"santarosa", "foreclose"},
	{"santarosa", "taxdeed"},
	{"sarasota", "foreclose"},
	{"sarasota", "taxdeed"},
	{"seminole", "foreclose"},
	{"seminole", "taxdeed"},
	{"stlucie", "foreclose"},
	{"suwannee", "taxdeed"},
	{"volusia", "foreclose"},
	{"volusia", "taxdeed"},
	{"walton", "foreclose"},
	{"washington", "foreclose"},
	{"washington", "taxdeed"},
}

var tokenReplacer = strings.NewReplacer(
	"@A", `<div class="`,
	"@B", `</div>`,
	"@C", `class="`,
	"@D", `<div>`,
	"@E", `AUCTION`,
	"@F", `</td><td`,
	"@G", `</td></tr>`,
	"@H", `<tr><td `,
	"@I", `table`,
	"@J", `p_back="NextCheck=`,
	"@K", `style="Display:none"`,
	"@L", `/index.cfm?zaction=auction&zmethod=details&AID=`,
	"&lt;", "<",
	"&gt;", ">",
)

func ExtractJSONFromDoc(doc *goquery.Document) (*RawResponse, error) {
	// goquery.Text() automatically decodes the outer HTML entities (like &#34; -> ")
	jsonBody := doc.Find("body").Text()

	var data RawResponse
	if err := json.Unmarshal([]byte(jsonBody), &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal internal JSON: %w", err)
	}

	return &data, nil
}

func DeobfuscateHTML(obfuscatedStr string) string {
	return tokenReplacer.Replace(obfuscatedStr)
}

func ParseAuctionItems(cleanHTML string, area, county, dayId string) ([]AuctionItem, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(cleanHTML))
	if err != nil {
		return nil, err
	}

	var items []AuctionItem

	doc.Find("div[class*='AUCTION_DETAILS'] table").Each(func(i int, table *goquery.Selection) {
		item := AuctionItem{}
		item.DayId = dayId
		item.County = county

		if area == "W" {
			item.Status = "waiting"
		} else {
			item.Status = "canceled"
		}

		table.Find("tr").Each(func(j int, row *goquery.Selection) {
			label := strings.TrimSpace(row.Find("td[scope='row']").Text())

			valCell := row.Find("td:nth-child(2)")
			valText := strings.TrimSpace(valCell.Text())
			valLink := valCell.Find("a").AttrOr("href", "")

			switch {
			case strings.Contains(label, "Auction Type"):
				item.AuctionType = valText
			case strings.Contains(label, "Case #"):
				item.CaseNumber = valText
				item.CaseLink = valLink
			case strings.Contains(label, "Certificate #"):
				item.Certificate = valText
			// Handle both "Final Judgment" and "Opening Bid"
			case strings.Contains(label, "Final Judgment Amount") ||
				strings.Contains(label, "Opening Bid"):
				item.Amount = valText
			case strings.Contains(label, "Parcel ID"):
				item.ParcelID = valText
				item.ParcelLink = valLink // This captures the URL
			case strings.Contains(label, "Property Address"):
				item.Address = valText
			// Handle "Plaintiff Max Bid" and "Assessed Value"
			case strings.Contains(label, "Plaintiff Max Bid") ||
				strings.Contains(label, "Assessed Value") ||
				strings.Contains(label, "Acessed Value"):
				item.PlaintiffBid = valText
			}
		})

		if item.CaseNumber != "" {
			items = append(items, item)
		}
	})

	return items, nil
}

func getCountyFromBaseUrl(url string) string {
	prefix := "https://"
	no_prefix := strings.TrimPrefix(url, prefix)
	split := strings.Split(no_prefix, ".")
	return split[0]
}

func fetchAuctionProperties(baseURL string, c *http.Client, dayId string) *[]AuctionItem {
	allProps := []AuctionItem{}
	areas := []string{"W", "C"}

	for _, area := range areas {
		areaSeen := make(map[string]bool)

		page := 1

		for {
			stopAreaLoop := func() bool {
				t := time.Now().UnixMilli()
				targetURL := fmt.Sprintf(baseURL+"index.cfm?zaction=AUCTION&Zmethod=UPDATE&FNC=LOAD&AREA=%s&PageDir=0&doR=0&tx=%v&bypassPage=%v&test=1", area, t, page)

				req, err := http.NewRequest("GET", targetURL, nil)
				if err != nil {
					return false
				}
				req.Header.Add("User-Agent", getMockHeader())
				resp, err := c.Do(req)
				if err != nil {
					return false
				}
				defer resp.Body.Close()

				doc, err := goquery.NewDocumentFromReader(resp.Body)
				if err != nil {
					return false
				}

				raw, err := ExtractJSONFromDoc(doc)
				if err != nil {
					return false
				}

				clean := DeobfuscateHTML(raw.RetHTML)
				countyName := getCountyFromBaseUrl(baseURL)

				items, err := ParseAuctionItems(clean, area, countyName, dayId)
				if err != nil {
					return false
				}

				if len(items) == 0 {
					// empty page means that are no items in tbe area
					return true
				}

				for _, item := range items {
					var uniqueKey string
					if item.CaseNumber != "" {
						uniqueKey = item.CaseNumber
					} else {
						uniqueKey = item.ParcelID
					}

					// If we see a key that we have already seen IN THIS AREA,
					// the server is looping back pages, signaling that theres no new data.
					if areaSeen[uniqueKey] {
						return true
					}

					// Malformed data check
					if item.Address == item.CaseNumber && item.CaseNumber == item.Amount {
						continue
					}

					areaSeen[uniqueKey] = true

					allProps = append(allProps, item)
				}
				return false
			}()

			if stopAreaLoop {
				break
			}
			page++
		}
	}

	return &allProps
}

func SetupScrapeClient() *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{
		Jar: jar,
	}

	return client
}

func LoadAuctionWebsite(url string, ctx *http.Client, date CalendarAuction) *[]AuctionItem {
	cal_url := fmt.Sprintf(url+"index.cfm?zaction=AUCTION&Zmethod=PREVIEW&AUCTIONDATE=%v", date.DayID)

	req, err := http.NewRequest("GET", cal_url, nil)
	if err != nil {
		log.Println(err)
	}

	req.Header.Add("User-Agent", getMockHeader())

	resp, err := ctx.Do(req)
	if err != nil {
		log.Println(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println(resp.StatusCode, resp.Status)
		return nil
	}

	return fetchAuctionProperties(url, ctx, date.DayID)
}
