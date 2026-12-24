package thing

// Items is the root element returned by the thing endpoint, wrapping the list of requested items.
type Items struct {
	Items []Item `xml:"item"`
}

// Item is a single thing (board game, expansion, accessory, etc.) returned by the thing endpoint.
type Item struct {
	Type          string        `xml:"type,attr"`
	ID            int           `xml:"id,attr"`
	Name          []Name        `xml:"name"`
	Description   string        `xml:"description"`
	YearPublished IntValue      `xml:"yearpublished"`
	MinPlayers    IntValue      `xml:"minplayers"`
	MaxPlayers    IntValue      `xml:"maxplayers"`
	PlayingTime   IntValue      `xml:"playingtime"`
	MinPlayTime   IntValue      `xml:"minplaytime"`
	MaxPlayTime   IntValue      `xml:"maxplaytime"`
	MinAge        IntValue      `xml:"minage"`
	Thumbnail     string        `xml:"thumbnail"`
	Image         string        `xml:"image"`
	Links         []Link        `xml:"link"`
	Statistics    *Statistics   `xml:"statistics>ratings"`
	Videos        *Videos       `xml:"videos"`
	Versions      []Version     `xml:"versions>item"`
	Comments      *Comments     `xml:"comments"`
	Marketplace   []Listing     `xml:"marketplacelistings>listing"`
	Polls         []Poll        `xml:"poll"`
	PollSummaries []PollSummary `xml:"poll-summary"`
}

// Name is a primary or alternate name of an item.
type Name struct {
	Type      string `xml:"type,attr"`
	SortIndex int    `xml:"sortindex,attr"`
	Value     string `xml:"value,attr"`
}

// IntValue holds an integer XML value attribute.
type IntValue struct {
	Value int `xml:"value,attr"`
}

// FloatValue holds a floating-point XML value attribute.
type FloatValue struct {
	Value float64 `xml:"value,attr"`
}

// StringValue holds a string XML value attribute.
type StringValue struct {
	Value string `xml:"value,attr"`
}

// Link relates an item to another BGG entity, such as a category, mechanic, designer, or publisher.
// Inbound is true on links that point from the related entity to the item: on
// an expansion, the inbound boardgameexpansion links are the games it expands.
type Link struct {
	Type    string `xml:"type,attr"`
	ID      int    `xml:"id,attr"`
	Value   string `xml:"value,attr"`
	Inbound bool   `xml:"inbound,attr"`
}

// Statistics holds the community rating statistics for an item, such as average rating, rankings, and ownership counts.
type Statistics struct {
	UsersRated    IntValue   `xml:"usersrated"`
	Average       FloatValue `xml:"average"`
	BayesAverage  FloatValue `xml:"bayesaverage"`
	Ranks         []Rank     `xml:"ranks>rank"`
	StdDev        FloatValue `xml:"stddev"`
	Median        IntValue   `xml:"median"`
	Owned         IntValue   `xml:"owned"`
	Trading       IntValue   `xml:"trading"`
	Wanting       IntValue   `xml:"wanting"`
	Wishing       IntValue   `xml:"wishing"`
	NumComments   IntValue   `xml:"numcomments"`
	NumWeights    IntValue   `xml:"numweights"`
	AverageWeight FloatValue `xml:"averageweight"`
}

// Rank is an item's position in a BGG ranking list, such as the overall board game rank or a family rank.
type Rank struct {
	Type         string `xml:"type,attr"`
	ID           int    `xml:"id,attr"`
	Name         string `xml:"name,attr"`
	Friendly     string `xml:"friendlyname,attr"`
	Value        string `xml:"value,attr"`
	BayesAverage string `xml:"bayesaverage,attr"`
}

// Videos holds the community-submitted videos for an item.
// It is only populated when the query is made WithVideos.
type Videos struct {
	// Total is the number of videos BGG holds for the item, which can be
	// far larger than the number of entries returned in Videos.
	Total  int     `xml:"total,attr"`
	Videos []Video `xml:"video"`
}

// Video is a single community-submitted video linked to an item.
type Video struct {
	ID       int    `xml:"id,attr"`
	Title    string `xml:"title,attr"`
	Category string `xml:"category,attr"`
	Language string `xml:"language,attr"`
	Link     string `xml:"link,attr"`
	Username string `xml:"username,attr"`
	UserID   int    `xml:"userid,attr"`
	PostDate string `xml:"postdate,attr"`
}

// Version is a published edition of an item, such as an individual printing
// or localisation. It is only populated when the query is made WithVersions.
type Version struct {
	Type          string        `xml:"type,attr"`
	ID            int           `xml:"id,attr"`
	Thumbnail     string        `xml:"thumbnail"`
	Image         string        `xml:"image"`
	Name          []Name        `xml:"name"`
	CanonicalName StringValue   `xml:"canonicalname"`
	YearPublished IntValue      `xml:"yearpublished"`
	ProductCode   StringValue   `xml:"productcode"`
	Width         FloatValue    `xml:"width"`
	Length        FloatValue    `xml:"length"`
	Depth         FloatValue    `xml:"depth"`
	Weight        FloatValue    `xml:"weight"`
	Links         []VersionLink `xml:"link"`
}

// VersionLink relates a version to another BGG entity, such as its base item,
// publisher, artist, or language. Inbound is true on links that point from
// the related entity to the version, such as the base item link.
type VersionLink struct {
	Type    string `xml:"type,attr"`
	ID      int    `xml:"id,attr"`
	Value   string `xml:"value,attr"`
	Inbound bool   `xml:"inbound,attr"`
}

// Comments holds one page of user comments or ratings for an item. It is only
// populated when the query is made WithComments or WithRatingComments.
type Comments struct {
	Page int `xml:"page,attr"`
	// Total is the number of comments BGG holds for the item across all
	// pages, not the number of entries in Comments.
	Total    int       `xml:"totalitems,attr"`
	Comments []Comment `xml:"comment"`
}

// Comment is a single user comment or rating on an item. Rating is "N/A" when
// the commenter has not rated the item; Value is empty when a rating carries
// no comment.
type Comment struct {
	Username string `xml:"username,attr"`
	Rating   string `xml:"rating,attr"`
	Value    string `xml:"value,attr"`
}

// Listing is a single copy of an item for sale in the BGG marketplace. It is
// only populated when the query is made WithMarketplace.
type Listing struct {
	ListDate  StringValue `xml:"listdate"`
	Price     Price       `xml:"price"`
	Condition StringValue `xml:"condition"`
	Notes     StringValue `xml:"notes"`
	Link      ListingLink `xml:"link"`
}

// Price is the asking price of a marketplace listing.
type Price struct {
	Currency string  `xml:"currency,attr"`
	Value    float64 `xml:"value,attr"`
}

// ListingLink points to a marketplace listing's page on BGG.
type ListingLink struct {
	Href  string `xml:"href,attr"`
	Title string `xml:"title,attr"`
}

// Poll is a community poll for an item, such as suggested player counts, player age, or language dependence.
type Poll struct {
	Name       string       `xml:"name,attr"`
	Title      string       `xml:"title,attr"`
	TotalVotes int          `xml:"totalvotes,attr"`
	Results    []PollResult `xml:"results"`
}

// PollResult is a group of vote tallies for one poll option, such as a specific player count.
type PollResult struct {
	NumPlayers string `xml:"numplayers,attr,omitempty"`
	// Level is always empty, because BGG reports the level on each answer. Use
	// ResultValue.Level instead.
	Level  string        `xml:"level,attr,omitempty"`
	Values []ResultValue `xml:"result"`
}

// ResultValue is a single poll answer and the number of votes it received.
// Level is only set in the language dependence poll.
type ResultValue struct {
	Level    string `xml:"level,attr"`
	Value    string `xml:"value,attr"`
	NumVotes int    `xml:"numvotes,attr"`
}

// PollSummary is BGG's summarised result of a community poll, such as the best player count.
type PollSummary struct {
	Name    string        `xml:"name,attr"`
	Title   string        `xml:"title,attr"`
	Results []SummaryItem `xml:"result"`
}

// SummaryItem is a single named result within a poll summary, such as "bestwith".
type SummaryItem struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}
