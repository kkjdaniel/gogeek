//go:build contract

package contract

import (
	"reflect"
	"testing"

	"github.com/beevik/etree"
	"github.com/stretchr/testify/require"
)

// Optional fields are often missing from the first element, so the coverage
// check has to look at the repeated ones too.
func TestCheckElement_InspectsRepeatedElements(t *testing.T) {
	type item struct {
		ID int `xml:"id,attr"`
	}
	type model struct {
		Items  []item `xml:"item"`
		Nested []item `xml:"list>item"`
	}

	doc := etree.NewDocument()
	require.NoError(t, doc.ReadFromString(`<root>
		<item id="1"/><item id="2" extra="x"/>
		<list><item id="3"/><item id="4" other="y"/></list>
	</root>`))

	var unmatched []string
	checkElement(doc.Root(), reflect.TypeOf(model{}), "root", &unmatched)
	require.Equal(t, []string{"root.item[@extra]", "root.list.item[@other]"}, unmatched)
}
