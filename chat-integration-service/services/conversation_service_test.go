package services

import "testing"

func TestMessageParser_ParseCommand(t *testing.T) {
	mp := NewMessageParser()
	cases := []struct {
		in, cmd, content string
	}{
		{"START", "START", ""},
		{"start", "START", ""},
		{"HI", "START", ""},
		{"HELLO", "START", ""},
		{"TRACK abc-123", "TRACK", "abc-123"},
		{"CHECKOUT", "CHECKOUT", ""},
		{"hello world", "TEXT", "hello world"},
		{"", "TEXT", ""},
	}
	for _, c := range cases {
		got, content := mp.ParseCommand(c.in)
		if got != c.cmd || content != c.content {
			t.Errorf("ParseCommand(%q) = (%s, %s); want (%s, %s)", c.in, got, content, c.cmd, c.content)
		}
	}
}

func TestMessageParser_ParseQuantity(t *testing.T) {
	mp := NewMessageParser()
	cases := []struct {
		in   string
		want int
	}{
		{"2", 2},
		{" 12 ", 12},
		{"two pieces", 0}, // no digits → 0
		{"abc", 0},
		{"", 0},
	}
	for _, c := range cases {
		got, err := mp.ParseQuantity(c.in)
		if err != nil {
			t.Errorf("ParseQuantity(%q) unexpected error: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("ParseQuantity(%q) = %d; want %d", c.in, got, c.want)
		}
	}
}

func TestMessageParser_ParsePhone(t *testing.T) {
	mp := NewMessageParser()
	cases := []struct {
		in   string
		want string
	}{
		{"0712345678", "+254712345678"},
		{"+254712345678", "+254712345678"},
	}
	for _, c := range cases {
		got, _ := mp.ParsePhone(c.in)
		if got != c.want {
			t.Errorf("ParsePhone(%q) = %q; want %q", c.in, got, c.want)
		}
	}
	if got, _ := mp.ParsePhone("not-a-phone"); got != "" {
		t.Errorf("ParsePhone(bad) expected empty, got %q", got)
	}
}

func TestMessageParser_Confirmation(t *testing.T) {
	mp := NewMessageParser()
	for _, yes := range []string{"yes", "y", "OK", "  confirm  "} {
		if !mp.IsConfirmation(yes) {
			t.Errorf("expected confirmation for %q", yes)
		}
	}
	for _, no := range []string{"no", "n", "cancel"} {
		if !mp.IsCancellation(no) {
			t.Errorf("expected cancellation for %q", no)
		}
	}
}

func TestMessageParser_Start(t *testing.T) {
	mp := NewMessageParser()
	for _, s := range []string{"start", "begin", "hi", "hello", "hey", "order"} {
		if !mp.IsStartCommand(s) {
			t.Errorf("expected start command for %q", s)
		}
	}
}
