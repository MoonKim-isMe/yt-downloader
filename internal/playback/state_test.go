package playback

import (
	"math"
	"testing"
)

func TestDefaultAndValidate(t *testing.T) {
	s, err := Validate(Default())
	if err != nil || s.CurrentIndex != -1 || s.Volume != 70 || s.Queue == nil {
		t.Fatalf("기본 상태 검증 실패: %+v %v", s, err)
	}
	s.Queue = []Video{{ID: "dQw4w9WgXcQ", Title: "  테스트  "}}
	s.CurrentIndex = 0
	s.PositionSeconds = 12.5
	s, err = Validate(s)
	if err != nil || s.Queue[0].Title != "테스트" {
		t.Fatalf("유효한 재생 상태 검증 실패: %+v %v", s, err)
	}
}

func TestValidateRejectsInvalidState(t *testing.T) {
	cases := []struct {
		name string
		edit func(*State)
	}{
		{"invalid id", func(s *State) { s.Queue = []Video{{ID: "bad"}}; s.CurrentIndex = 0 }},
		{"invalid index", func(s *State) { s.Queue = []Video{{ID: "dQw4w9WgXcQ"}}; s.CurrentIndex = 4 }},
		{"invalid repeat", func(s *State) { s.RepeatMode = "forever" }},
		{"negative volume", func(s *State) { s.Volume = -1 }},
		{"not finite", func(s *State) { s.PositionSeconds = math.NaN() }},
		{"queue limit", func(s *State) { s.Queue = make([]Video, MaxQueueSize+1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := Default()
			tc.edit(&s)
			if _, err := Validate(s); err == nil {
				t.Fatal("잘못된 재생 상태를 수락했습니다")
			}
		})
	}
}

func TestDirectVideoValidation(t *testing.T) {
	s := Default()
	s.DirectVideo = &Video{ID: "dQw4w9WgXcQ", Title: "  Direct  "}
	s.PositionSeconds = 42
	s.SourcePlaylistID = 7
	got, err := Validate(s)
	if err != nil || got.DirectVideo == nil || got.DirectVideo.Title != "Direct" || got.PositionSeconds != 42 || got.CurrentIndex != -1 || got.SourcePlaylistID != 7 {
		t.Fatalf("direct playback: %+v %v", got, err)
	}
	s.Queue = []Video{{ID: "M7lc1UVf-VE"}}
	s.CurrentIndex = 0
	got, err = Validate(s)
	if err != nil || got.CurrentIndex != 0 || len(got.Queue) != 1 || got.PositionSeconds != 42 {
		t.Fatalf("queue retained: %+v %v", got, err)
	}
	s.DirectVideo = &Video{ID: "invalid"}
	if _, err = Validate(s); err == nil { t.Fatal("invalid direct video accepted") }
}
