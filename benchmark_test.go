package jsonpartial

import (
	"encoding/json"
	"testing"
)

// --- benchmark types ---

type benchUserStd struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Score    float64  `json:"score"`
	Tags     []string `json:"tags"`
}

type benchUserPartial struct {
	ID       int64    `json:"id,marshalonly"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password,unmarshalonly"`
	Score    float64  `json:"score"`
	Tags     []string `json:"tags"`
}

// trimmed output struct — no Password field
type benchUserOut struct {
	ID    int64    `json:"id"`
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Score float64  `json:"score"`
	Tags  []string `json:"tags"`
}

// trimmed input struct — no ID field
type benchUserIn struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Score    float64  `json:"score"`
	Tags     []string `json:"tags"`
}

type benchUserCustom struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Score    float64  `json:"score"`
	Tags     []string `json:"tags"`
}

func (u benchUserCustom) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"id":    u.ID,
		"name":  u.Name,
		"email": u.Email,
		"score": u.Score,
		"tags":  u.Tags,
	})
}

func (u *benchUserCustom) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for key, val := range raw {
		switch key {
		case "id": // skip — marshalonly
		case "name":
			var v string
			if err := json.Unmarshal(val, &v); err != nil {
				return err
			}
			u.Name = v
		case "email":
			var v string
			if err := json.Unmarshal(val, &v); err != nil {
				return err
			}
			u.Email = v
		case "password":
			var v string
			if err := json.Unmarshal(val, &v); err != nil {
				return err
			}
			u.Password = v
		case "score":
			var v float64
			if err := json.Unmarshal(val, &v); err != nil {
				return err
			}
			u.Score = v
		case "tags":
			var v []string
			if err := json.Unmarshal(val, &v); err != nil {
				return err
			}
			u.Tags = v
		}
	}
	return nil
}

// --- marshal benchmarks ---

func BenchmarkStdMarshal(b *testing.B) {
	u := benchUserStd{
		ID: 42, Name: "alice", Email: "a@b.com",
		Password: "secret", Score: 3.14, Tags: []string{"go", "json"},
	}
	b.ResetTimer()
	for range b.N {
		_, err := json.Marshal(u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPartialMarshal(b *testing.B) {
	u := benchUserPartial{
		ID: 42, Name: "alice", Email: "a@b.com",
		Password: "secret", Score: 3.14, Tags: []string{"go", "json"},
	}
	b.ResetTimer()
	for range b.N {
		_, err := Marshal(u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTrimmedMarshal(b *testing.B) {
	u := benchUserOut{
		ID: 42, Name: "alice", Email: "a@b.com",
		Score: 3.14, Tags: []string{"go", "json"},
	}
	b.ResetTimer()
	for range b.N {
		_, err := json.Marshal(u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCustomMarshal(b *testing.B) {
	u := benchUserCustom{
		ID: 42, Name: "alice", Email: "a@b.com",
		Password: "secret", Score: 3.14, Tags: []string{"go", "json"},
	}
	b.ResetTimer()
	for range b.N {
		_, err := json.Marshal(u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// --- unmarshal benchmarks ---

func BenchmarkStdUnmarshal(b *testing.B) {
	data := []byte(`{"id":42,"name":"alice","email":"a@b.com","password":"secret","score":3.14,"tags":["go","json"]}`)
	var u benchUserStd
	b.ResetTimer()
	for range b.N {
		if err := json.Unmarshal(data, &u); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPartialUnmarshal(b *testing.B) {
	data := []byte(`{"id":42,"name":"alice","email":"a@b.com","password":"secret","score":3.14,"tags":["go","json"]}`)
	var u benchUserPartial
	b.ResetTimer()
	for range b.N {
		if err := Unmarshal(data, &u); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTrimmedUnmarshal(b *testing.B) {
	data := []byte(`{"id":42,"name":"alice","email":"a@b.com","password":"secret","score":3.14,"tags":["go","json"]}`)
	var u benchUserIn
	b.ResetTimer()
	for range b.N {
		if err := json.Unmarshal(data, &u); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCustomUnmarshal(b *testing.B) {
	data := []byte(`{"id":42,"name":"alice","email":"a@b.com","password":"secret","score":3.14,"tags":["go","json"]}`)
	var u benchUserCustom
	b.ResetTimer()
	for range b.N {
		if err := json.Unmarshal(data, &u); err != nil {
			b.Fatal(err)
		}
	}
}
