package build

import (
	"testing"

	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/stretchr/testify/require"
)

func TestBuildPagination(t *testing.T) {
	testCases := []struct {
		name    string
		params  []query.Param
		want    query.Pagination
		wantErr error
	}{
		{
			name: "no pagination",
			want: query.Pagination{},
		},
		{
			name: "start only",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "10",
				},
			},
			want: query.Pagination{
				Start: intPtr(10),
			},
		},
		{
			name: "limit only",
			params: []query.Param{
				{
					Path:  []string{"pagination", "limit"},
					Value: "20",
				},
			},
			want: query.Pagination{
				Limit: intPtr(20),
			},
		},
		{
			name: "start and limit",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "10",
				},
				{
					Path:  []string{"pagination", "limit"},
					Value: "20",
				},
			},
			want: query.Pagination{
				Start: intPtr(10),
				Limit: intPtr(20),
			},
		},
		{
			name: "all fields together",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "0",
				},
				{
					Path:  []string{"pagination", "limit"},
					Value: "50",
				},
			},
			want: query.Pagination{
				Start: intPtr(0),
				Limit: intPtr(50),
			},
		},
		{
			name: "reject invalid key",
			params: []query.Param{
				{
					Path:  []string{"pagination", "page"},
					Value: "1",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject invalid integer",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "abc",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject withCount (parameter was removed)",
			params: []query.Param{
				{
					Path:  []string{"pagination", "withCount"},
					Value: "true",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject duplicate start",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "0",
				},
				{
					Path:  []string{"pagination", "start"},
					Value: "10",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject duplicate limit",
			params: []query.Param{
				{
					Path:  []string{"pagination", "limit"},
					Value: "10",
				},
				{
					Path:  []string{"pagination", "limit"},
					Value: "20",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject negative start",
			params: []query.Param{
				{
					Path:  []string{"pagination", "start"},
					Value: "-1",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
		{
			name: "reject negative limit",
			params: []query.Param{
				{
					Path:  []string{"pagination", "limit"},
					Value: "-100",
				},
			},
			wantErr: query.ErrInvalidPagination,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildPagination(tc.params)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
