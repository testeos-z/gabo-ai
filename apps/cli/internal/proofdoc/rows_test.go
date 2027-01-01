package proofdoc

import "testing"

// I0048V11: the rows reader returns the rows of the ten-column table of a proof.md.
func TestI0048V11RowsReadsTheTenColumnTable(t *testing.T) {
	t.Parallel()
	doc := "# Proof 0001\n\n" + "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n" + "| V1 | S1.1 | command | terminal | — | Run. | ok | agent | close | — |\n"
	rows, ok := Rows([]byte(doc))
	if !ok || len(rows) != 1 || rows[0]["id"] != "V1" || rows[0]["who"] != "agent" || rows[0]["when"] != "close" {
		t.Fatalf("Rows = %v, %v; want one row V1 by agent at close", rows, ok)
	}
	if _, ok := Rows([]byte("| id | requirement |\n|---|---|\n| V1 | S1.1 |\n")); ok {
		t.Fatal("a table without the ten columns is not a proof table")
	}
}
