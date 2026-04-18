package commit

import "testing"

func TestMessageBuild(t *testing.T) {
	tests := []struct {
		name string
		msg  Message
		want string
	}{
		{
			name: "simple feat",
			msg:  Message{Type: "feat", Subject: "add login button"},
			want: "feat: add login button",
		},
		{
			name: "fix with scope",
			msg:  Message{Type: "fix", Scope: "auth", Subject: "handle empty token"},
			want: "fix(auth): handle empty token",
		},
		{
			name: "breaking change",
			msg:  Message{Type: "feat", Scope: "api", Breaking: true, Subject: "rename /users to /accounts"},
			want: "feat(api)!: rename /users to /accounts",
		},
		{
			name: "with body",
			msg: Message{
				Type:    "fix",
				Subject: "prevent race condition",
				Body:    "Two goroutines were writing to the same map.",
			},
			want: "fix: prevent race condition\n\nTwo goroutines were writing to the same map.",
		},
		{
			name: "full message with footer",
			msg: Message{
				Type:    "feat",
				Scope:   "db",
				Subject: "add migration tool",
				Body:    "Supports up and down migrations.",
				Footer:  "Closes #123",
			},
			want: "feat(db): add migration tool\n\nSupports up and down migrations.\n\nCloses #123",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.msg.Build()
			if got != tc.want {
				t.Errorf("Build() =\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}

func TestMessageValidate(t *testing.T) {
	tests := []struct {
		name    string
		msg     Message
		wantErr bool
	}{
		{"valid", Message{Type: "feat", Subject: "add thing"}, false},
		{"missing type", Message{Subject: "add thing"}, true},
		{"unknown type", Message{Type: "whatever", Subject: "add thing"}, true},
		{"missing subject", Message{Type: "feat"}, true},
		{"subject with period", Message{Type: "feat", Subject: "add thing."}, true},
		{"header too long", Message{Type: "feat", Subject: "this subject is way too long and will definitely exceed the seventy-two character limit"}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.msg.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
