package style

import "testing"

func TestFlexDirectionIsRow(t *testing.T) {
	cases := []struct {
		d    FlexDirection
		want bool
	}{
		{Row, true},
		{RowReverse, true},
		{Column, false},
		{ColumnReverse, false},
	}
	for _, tc := range cases {
		if tc.d.IsRow() != tc.want {
			t.Errorf("%v.IsRow() = %v, want %v", tc.d, tc.d.IsRow(), tc.want)
		}
	}
}

func TestFlexDirectionIsReverse(t *testing.T) {
	cases := []struct {
		d    FlexDirection
		want bool
	}{
		{Row, false},
		{RowReverse, true},
		{Column, false},
		{ColumnReverse, true},
	}
	for _, tc := range cases {
		if tc.d.IsReverse() != tc.want {
			t.Errorf("%v.IsReverse() = %v, want %v", tc.d, tc.d.IsReverse(), tc.want)
		}
	}
}
