package family

import (
	"encoding/xml"
	"html"
)

// Family is the response from the BGG family endpoint, containing the
// requested family items.
type Family struct {
	Items []Item `xml:"item"`
}

// Item is a single BGG family, including its name, description, and links to
// the things (e.g. board games) that belong to it.
type Item struct {
	Type      string `xml:"type,attr"`
	ID        int    `xml:"id,attr"`
	Thumbnail string `xml:"thumbnail"`
	Image     string `xml:"image"`
	// Name is the family's primary name.
	Name Name `xml:"name"`
	// AlternateNames holds any other names BGG lists for the family.
	AlternateNames []Name `xml:"-"`
	Description    string `xml:"description"`
	Links          []Link `xml:"link"`
}

// UnmarshalXML decodes a family, separating its primary name from any
// alternates. BGG sends them all as name elements, and decoding those into a
// single field would keep whichever came last.
func (i *Item) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	type Fields Item // has no UnmarshalXML, so decoding does not recurse

	// Names takes precedence over the name element of the embedded Fields.
	var decoded struct {
		Fields
		Names []Name `xml:"name"`
	}
	if err := d.DecodeElement(&decoded, &start); err != nil {
		return err
	}
	*i = Item(decoded.Fields)
	// BGG escapes descriptions twice, so entities survive the XML decoding.
	i.Description = html.UnescapeString(i.Description)

	primary := 0
	for n, name := range decoded.Names {
		if name.Type == "primary" {
			primary = n
			break
		}
	}
	for n, name := range decoded.Names {
		if n == primary {
			i.Name = name
		} else {
			i.AlternateNames = append(i.AlternateNames, name)
		}
	}
	return nil
}

// Name is a family's name, held in an XML value attribute.
type Name struct {
	Type      string `xml:"type,attr"`
	SortIndex int    `xml:"sortindex,attr"`
	Value     string `xml:"value,attr"`
}

// Link is a reference from a family to a related BGG item, such as a board
// game within the family.
type Link struct {
	Type    string `xml:"type,attr"`
	ID      int    `xml:"id,attr"`
	Value   string `xml:"value,attr"`
	Inbound bool   `xml:"inbound,attr,omitempty"`
}
