package macro

import "testing"

// Trois dimensions varient : l'indice aplati se décompose dans l'ordre de « id ».
func TestDecodeTaxRevenue(t *testing.T) {
	raw := []byte(`{"id":["freq","unit","sector","na_item","geo","time"],"size":[1,1,2,2,1,2],
	"value":{"0":10,"1":11,"2":20,"3":21,"4":30,"7":41,"99":1},
	"dimension":{"freq":{"category":{"index":{"A":0}}},"unit":{"category":{"index":{"MIO_EUR":0}}},
	"sector":{"category":{"index":{"S1311":0,"S1314":1}}},
	"na_item":{"category":{"index":{"D211":0,"D61":1},"label":{"D211":"TVA","D61":"Cotisations"}}},
	"geo":{"category":{"index":{"FR":0}}},"time":{"category":{"index":{"2017":0,"2025":1}}}}}`)
	items, values, rejected, err := decodeTaxRevenue(raw)
	if err != nil {
		t.Fatal(err)
	}
	if items["D211"] != "TVA" || len(items) != 2 || rejected != 1 || len(values) != 6 {
		t.Fatalf("postes %v, %d valeurs, %d rejets", items, len(values), rejected)
	}
	got := map[taxValue]bool{}
	for _, v := range values {
		got[v] = true
	}
	for _, want := range []taxValue{
		{"D211", "S1311", 2017, 10}, {"D211", "S1311", 2025, 11},
		{"D61", "S1311", 2017, 20}, {"D61", "S1311", 2025, 21},
		{"D211", "S1314", 2017, 30}, {"D61", "S1314", 2025, 41},
	} {
		if !got[want] {
			t.Errorf("valeur absente : %+v", want)
		}
	}
}
