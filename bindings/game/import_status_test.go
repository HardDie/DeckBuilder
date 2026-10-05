package game

import (
	"testing"

	"github.com/stretchr/testify/assert"

	servicesGame "github.com/HardDie/DeckBuilder/internal/services/game"
)

func TestImportStatusDTO(t *testing.T) {
	tests := []struct {
		name string
		in   servicesGame.ImportStatus
		want float32
	}{
		{name: "idle", in: servicesGame.ImportStatus{}, want: 0},
		{name: "checking archive", in: servicesGame.ImportStatus{Active: true}, want: 0},
		{name: "by bytes, not files", in: servicesGame.ImportStatus{Active: true, Files: 1, FilesTotal: 4, Bytes: 75, BytesTotal: 100}, want: 75},
		{name: "done", in: servicesGame.ImportStatus{Active: true, Files: 4, FilesTotal: 4, Bytes: 100, BytesTotal: 100}, want: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := importStatusDTO(tt.in)
			assert.Equal(t, tt.want, got.Percent)
			assert.Equal(t, tt.in.Active, got.Active)
			assert.Equal(t, tt.in.Files, got.Files)
			assert.Equal(t, tt.in.BytesTotal, got.BytesTotal)
		})
	}
}
