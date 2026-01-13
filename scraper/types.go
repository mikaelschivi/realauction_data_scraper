package scraper

type CalendarAuction struct {
	County string
	DayID  string
	Type   string
	Time   string
}

type RawResponse struct {
	RetHTML string `json:"retHTML"`
	RList   string `json:"rlist"`
}

type AuctionItem struct {
	County       string
	AuctionType  string // "foreclose" or "TAXDEED"
	Status       string
	DayId        string
	CaseNumber   string
	CaseLink     string // href for case number liuk
	Certificate  string // id for tax deed props
	Amount       string // "Final Judgment Amount" OR "Opening Bid"
	ParcelID     string
	ParcelLink   string // extracted href for the Parcel
	Address      string
	PlaintiffBid string // "Plaintiff Max Bid" OR "Assessed Value"
}
